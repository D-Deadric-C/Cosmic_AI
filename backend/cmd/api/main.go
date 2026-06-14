// Command api is the Cosmic Go API gateway (Fiber).
//
// It is the composition root: it loads config, wires every dependency
// (clean-architecture style), and starts the HTTP server with graceful shutdown.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/cosmic/backend/internal/ai/router"
	"github.com/cosmic/backend/internal/config"
	"github.com/cosmic/backend/internal/platform/cache"
	"github.com/cosmic/backend/internal/platform/db"
	"github.com/cosmic/backend/internal/platform/logger"
	"github.com/cosmic/backend/internal/repository/postgres"
	"github.com/cosmic/backend/internal/security"
	httptransport "github.com/cosmic/backend/internal/transport/http"
	"github.com/cosmic/backend/internal/transport/http/handler"
	"github.com/cosmic/backend/internal/usecase"
	"github.com/redis/go-redis/v9"
)

func main() {
	cfg := config.Load()
	log := logger.New(cfg.Env, cfg.LogLevel)
	log.Info("starting cosmic api", "env", cfg.Env, "port", cfg.HTTPPort)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// ── Platform adapters ────────────────────────────────────
	pool, err := db.New(ctx, cfg.Postgres.DSN())
	if err != nil {
		log.Error("postgres connect failed", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	var rdb *redis.Client
	if c, err := cache.New(ctx, cfg.Redis.Addr, cfg.Redis.Password); err != nil {
		log.Warn("redis unavailable, rate limiting disabled", "err", err)
	} else {
		rdb = c
		defer rdb.Close()
	}

	vault, err := security.NewVault(cfg.MasterEncryptionKey)
	if err != nil {
		log.Error("vault init failed (set MASTER_ENCRYPTION_KEY to a base64 32-byte key)", "err", err)
		os.Exit(1)
	}
	verifier := security.NewJWTVerifier(cfg.Supabase.JWTSecret)

	// ── Repositories ─────────────────────────────────────────
	userRepo := postgres.NewUserRepo(pool)
	providerRepo := postgres.NewProviderRepo(pool)
	chatRepo := postgres.NewChatRepo(pool)

	// ── Usecases ─────────────────────────────────────────────
	providerUC := usecase.NewProviderUsecase(providerRepo, vault)
	chatUC := usecase.NewChatUsecase(chatRepo, providerUC, providerRepo, router.New())

	// ── HTTP server ──────────────────────────────────────────
	app := httptransport.New(httptransport.Deps{
		Verifier:  verifier,
		Users:     userRepo,
		Redis:     rdb,
		Health:    handler.NewHealthHandler(pool, rdb),
		Auth:      handler.NewAuthHandler(userRepo),
		Providers: handler.NewProviderHandler(providerUC),
		Chat:      handler.NewChatHandler(chatUC, chatRepo),
		Models:    handler.NewModelsHandler(),
	})

	// Start + graceful shutdown.
	go func() {
		if err := app.Listen(":" + cfg.HTTPPort); err != nil {
			log.Error("server stopped", "err", err)
			cancel()
		}
	}()
	log.Info("cosmic api listening", "addr", ":"+cfg.HTTPPort)

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	select {
	case <-stop:
	case <-ctx.Done():
	}

	log.Info("shutting down")
	shutdownCtx, shCancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer shCancel()
	_ = app.ShutdownWithContext(shutdownCtx)
}
