// Package http wires the Fiber server, route table and middleware chain.
package http

import (
	"time"

	"github.com/cosmic/backend/internal/domain"
	"github.com/cosmic/backend/internal/security"
	"github.com/cosmic/backend/internal/transport/http/handler"
	"github.com/cosmic/backend/internal/transport/http/middleware"
	"github.com/gofiber/fiber/v2"
	fibercors "github.com/gofiber/fiber/v2/middleware/cors"
	fiberlogger "github.com/gofiber/fiber/v2/middleware/logger"
	fiberrecover "github.com/gofiber/fiber/v2/middleware/recover"
	fiberrequestid "github.com/gofiber/fiber/v2/middleware/requestid"
	"github.com/redis/go-redis/v9"
)

// Deps bundles everything the HTTP layer needs (injected at composition root).
type Deps struct {
	Verifier *security.JWTVerifier
	Users    domain.UserRepository
	Redis    *redis.Client

	Health    *handler.HealthHandler
	Auth      *handler.AuthHandler
	Providers *handler.ProviderHandler
	Chat      *handler.ChatHandler
	Models    *handler.ModelsHandler
}

// New builds the Fiber app with the full route table.
func New(d Deps) *fiber.App {
	app := fiber.New(fiber.Config{
		AppName:               "Cosmic API",
		ErrorHandler:          handler.ErrorHandler,
		DisableStartupMessage: true,
		ReadTimeout:           60 * time.Second,
		WriteTimeout:          0, // streaming endpoints
		BodyLimit:             50 * 1024 * 1024,
	})

	app.Use(fiberrequestid.New())
	app.Use(fiberrecover.New())
	app.Use(fiberlogger.New(fiberlogger.Config{
		Format: "${time} ${status} ${latency} ${method} ${path} ${locals:requestid}\n",
	}))
	app.Use(fibercors.New(fibercors.Config{
		AllowOrigins:     "*", // tighten to the web origin in production
		AllowHeaders:     "Authorization,Content-Type,X-Workspace-Id,Idempotency-Key",
		AllowMethods:     "GET,POST,PATCH,PUT,DELETE,OPTIONS",
		ExposeHeaders:    "X-RateLimit-Limit,X-RateLimit-Remaining,Retry-After",
	}))

	// ── Public ───────────────────────────────────────────────
	app.Get("/health", d.Health.Live)
	app.Get("/ready", d.Health.Ready)

	v1 := app.Group("/v1")
	v1.Get("/models", d.Models.List)

	// ── Authenticated ────────────────────────────────────────
	auth := v1.Group("", middleware.Auth(d.Verifier, d.Users))
	auth.Get("/auth/me", d.Auth.Me)

	// ── Workspace-scoped (RBAC) ──────────────────────────────
	ws := auth.Group("", middleware.Workspace(d.Users))

	providers := ws.Group("/providers")
	providers.Get("/", middleware.Require("providers:read"), d.Providers.List)
	providers.Post("/", middleware.Require("providers:write"), d.Providers.Add)
	providers.Patch("/:id", middleware.Require("providers:write"), d.Providers.Patch)
	providers.Delete("/:id", middleware.Require("providers:write"), d.Providers.Delete)
	providers.Post("/:id/test", middleware.Require("providers:write"), d.Providers.Test)

	chats := ws.Group("/chats")
	chats.Get("/", middleware.Require("chat:read"), d.Chat.List)
	chats.Post("/", middleware.Require("chat:write"), d.Chat.Create)
	chats.Get("/:id", middleware.Require("chat:read"), d.Chat.Get)
	chats.Delete("/:id", middleware.Require("chat:write"), d.Chat.Delete)
	chats.Post("/:id/messages",
		middleware.RateLimit(d.Redis, "chat", 120, time.Minute),
		middleware.Require("chat:write"),
		d.Chat.SendMessage)

	return app
}
