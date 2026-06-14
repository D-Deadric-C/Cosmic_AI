# 03 — Backend Folder Structure (Go + Fiber, Clean Architecture)

```
backend/
├── cmd/
│   └── api/
│       └── main.go               # composition root: wire deps, start Fiber
├── internal/
│   ├── config/                   # env loading + typed config
│   ├── domain/                   # ENTITIES + repository interfaces (no deps)
│   │   ├── user.go
│   │   ├── chat.go
│   │   ├── provider.go
│   │   ├── knowledge.go
│   │   ├── memory.go
│   │   ├── agent.go
│   │   └── errors.go
│   ├── usecase/                  # APPLICATION business rules (orchestration)
│   │   ├── chat_usecase.go
│   │   ├── provider_usecase.go
│   │   └── ...
│   ├── repository/               # INTERFACE ADAPTERS → data stores
│   │   └── postgres/
│   ├── ai/                       # AI ROUTING + PROVIDER FABRIC
│   │   ├── types.go              # ChatRequest/Chunk/Message, Provider iface
│   │   ├── provider/             # one file per provider
│   │   │   ├── openai.go
│   │   │   ├── anthropic.go
│   │   │   ├── ollama.go
│   │   │   └── ...
│   │   ├── registry.go           # build live providers from BYO keys
│   │   └── router/
│   │       └── router.go         # intelligent + manual routing
│   ├── transport/
│   │   └── http/
│   │       ├── server.go         # Fiber app + route table
│   │       ├── handler/          # thin HTTP handlers → usecases
│   │       └── middleware/       # auth, rbac, ratelimit, recover, requestid
│   ├── platform/                 # FRAMEWORKS & DRIVERS (outermost ring)
│   │   ├── logger/               # structured zap/slog logger
│   │   ├── db/                   # pgx pool
│   │   ├── cache/                # redis client
│   │   ├── storage/              # MinIO/S3 client
│   │   ├── vector/              # Qdrant client
│   │   └── events/               # event bus (redis streams)
│   └── security/                 # crypto vault, jwt verify, rbac rules
├── migrations/                   # *.up.sql / *.down.sql
├── go.mod
├── Makefile
└── Dockerfile
```

## Dependency rule (Clean Architecture)

```
transport ─▶ usecase ─▶ domain ◀─ repository ◀─ platform
                 ▲                                  │
                 └──────────── ai/router ◀──────────┘
```

Dependencies point **inward**. `domain` imports nothing from the project.
`usecase` depends only on `domain` interfaces. Outer layers (HTTP, Postgres,
Redis, providers) implement those interfaces and are injected at the composition
root (`cmd/api/main.go`). This makes the core testable with mocks and lets us
swap any driver (e.g. Qdrant → pgvector) without touching business logic.

## Dependency injection

No magic container — explicit constructor wiring in `main.go`. Each usecase
receives its repository/port interfaces. This keeps the graph obvious and
compile-time safe.

## Error handling

`domain/errors.go` defines sentinel errors (`ErrNotFound`, `ErrForbidden`,
`ErrConflict`, `ErrUnauthorized`, `ErrValidation`). A single Fiber error handler
maps them to HTTP status codes + a consistent JSON envelope.
