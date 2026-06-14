// Package config loads typed configuration from the environment (12-factor).
package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Env      string
	HTTPPort string
	LogLevel string

	Postgres Postgres
	Redis    Redis
	Qdrant   Qdrant
	S3       S3
	Supabase Supabase

	MasterEncryptionKey string // base64 32-byte key for AES-256-GCM
	AIServiceURL        string

	RequestTimeout time.Duration
}

type Postgres struct {
	Host, Port, User, Password, DB, SSLMode string
}

func (p Postgres) DSN() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
		p.User, p.Password, p.Host, p.Port, p.DB, p.SSLMode)
}

type Redis struct {
	Addr, Password string
}

type Qdrant struct {
	URL, APIKey string
}

type S3 struct {
	Endpoint, AccessKey, SecretKey, Bucket string
	UseSSL                                 bool
}

type Supabase struct {
	URL, JWTSecret, AnonKey string
}

// Load reads configuration from environment variables with sane defaults.
func Load() Config {
	return Config{
		Env:      env("APP_ENV", "development"),
		HTTPPort: env("HTTP_PORT", "8080"),
		LogLevel: env("LOG_LEVEL", "info"),
		Postgres: Postgres{
			Host:     env("POSTGRES_HOST", "localhost"),
			Port:     env("POSTGRES_PORT", "5432"),
			User:     env("POSTGRES_USER", "cosmic"),
			Password: env("POSTGRES_PASSWORD", "cosmic"),
			DB:       env("POSTGRES_DB", "cosmic"),
			SSLMode:  env("POSTGRES_SSLMODE", "disable"),
		},
		Redis: Redis{
			Addr:     env("REDIS_ADDR", "localhost:6379"),
			Password: env("REDIS_PASSWORD", ""),
		},
		Qdrant: Qdrant{
			URL:    env("QDRANT_URL", "http://localhost:6333"),
			APIKey: env("QDRANT_API_KEY", ""),
		},
		S3: S3{
			Endpoint:  env("S3_ENDPOINT", "localhost:9000"),
			AccessKey: env("S3_ACCESS_KEY", "minioadmin"),
			SecretKey: env("S3_SECRET_KEY", "minioadmin"),
			Bucket:    env("S3_BUCKET", "cosmic"),
			UseSSL:    envBool("S3_USE_SSL", false),
		},
		Supabase: Supabase{
			URL:       env("SUPABASE_URL", ""),
			JWTSecret: env("SUPABASE_JWT_SECRET", "dev-insecure-jwt-secret"),
			AnonKey:   env("SUPABASE_ANON_KEY", ""),
		},
		MasterEncryptionKey: env("MASTER_ENCRYPTION_KEY", ""),
		AIServiceURL:        env("AI_SERVICE_URL", "http://localhost:8090"),
		RequestTimeout:      120 * time.Second,
	}
}

func (c Config) IsProd() bool { return c.Env == "production" }

func env(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return def
}

func envBool(key string, def bool) bool {
	if v, ok := os.LookupEnv(key); ok {
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}
	return def
}
