# 01 — System Architecture

## 1. Design goals

| Goal | How Cosmic achieves it |
|------|------------------------|
| **Scalable** | Stateless Go gateway behind a load balancer; horizontal pod autoscaling; Redis for shared state; async event bus. |
| **Secure** | Supabase JWT, RBAC, AES-256-GCM key vault, rate limiting, audit log, TLS everywhere. |
| **Modular** | Clean architecture + repository pattern + DI; each feature is an isolated service module. |
| **Enterprise-ready** | Multi-tenant workspaces, usage metering, observability, IaC, multi-environment. |
| **Provider-agnostic** | Unified AI routing layer abstracts every provider behind one interface. |

## 2. Logical components

```
┌────────────────────────────────────────────────────────────────────┐
│                         CLIENT TIER                                   │
│  Flutter Web (CanvasKit)        Flutter Mobile (Android / iOS)        │
│  Riverpod · GoRouter · Dio · SSE/WebSocket client                    │
└───────────────────────────────┬────────────────────────────────────┘
                                 │  HTTPS (REST + SSE + WS)
┌───────────────────────────────▼────────────────────────────────────┐
│                        EDGE / API GATEWAY  (Go + Fiber)              │
│  AuthN(JWT) · RBAC · RateLimit · Validation · Tracing · Audit        │
│  ── HTTP handlers ── usecases ── repositories ── platform adapters   │
│                                                                      │
│  Modules: auth · chat · providers · keys · knowledge · documents     │
│           memory · agents · search · usage · admin                   │
└───┬─────────────┬──────────────┬───────────────┬──────────┬─────────┘
    │ gRPC        │ SQL          │ TCP           │ HTTP      │ event bus
┌───▼────────┐ ┌──▼─────────┐ ┌──▼───────┐ ┌─────▼──────┐ ┌─▼────────────┐
│ Python AI  │ │ PostgreSQL │ │  Redis   │ │  Qdrant    │ │ NATS / Redis │
│ Service    │ │ (+ FTS)    │ │ cache/   │ │  vectors   │ │ Streams      │
│ FastAPI +  │ │            │ │ pubsub/  │ │            │ │ (events)     │
│ LangGraph  │ │            │ │ ratelimit│ │            │ │              │
└─────┬──────┘ └────────────┘ └──────────┘ └────────────┘ └──────────────┘
      │
┌─────▼──────────────────────────────────────────────────────────────┐
│                     AI PROVIDER FABRIC                                │
│ OpenAI · Anthropic · Gemini · Grok · DeepSeek · OpenRouter · Ollama  │
└─────────────────────────────────────────────────────────────────────┘
```

## 3. Why a Go gateway + Python AI sidecar split?

- **Go (Fiber)** handles all stateful, latency-sensitive, concurrent I/O: auth,
  routing, streaming fan-out, persistence, rate limiting, websockets. Go's
  goroutine model is ideal for thousands of concurrent SSE/WS streams.
- **Python service** owns the AI-native workloads where the ecosystem is
  strongest: LangGraph agents, embeddings, chunking, re-ranking, RAG pipelines,
  document parsing. It is invoked over gRPC/HTTP and is independently scalable.
- The split lets each scale on its own resource profile (Go = CPU/conn-bound,
  Python = GPU/embedding-bound).

## 4. Request lifecycle — a streaming chat message

```
Flutter ──POST /v1/chats/:id/messages──► Fiber handler
   │                                         │
   │                                  validate + RBAC + rate limit
   │                                         │
   │                                  ChatUsecase.SendMessage()
   │                                         │
   │                       ┌─────────────────┼──────────────────┐
   │                  load memory       resolve route        load KB context
   │                  (Postgres/        (AIRouter picks       (Qdrant hybrid
   │                   Qdrant)           provider+model)       search via AI svc)
   │                       └─────────────────┼──────────────────┘
   │                                  build prompt + tools
   │                                         │
   │                              Provider.StreamChat()  ◄── BYO key (decrypted)
   │                                         │ tokens
   │◄───── SSE: data: {delta} ──────────────┤ (fan-out + persist incrementally)
   │◄───── SSE: data: {usage} ──────────────┤ record usage + cost → metrics
   │◄───── SSE: [DONE] ─────────────────────┘ emit event → memory extraction
```

## 5. Event-driven design

Domain events (`message.created`, `document.uploaded`, `kb.indexed`,
`usage.recorded`, `memory.extracted`) are published to a bus (Redis Streams in
dev, NATS JetStream in prod). Consumers:

- **Indexer** → chunk + embed uploaded documents into Qdrant.
- **Memory extractor** → distill long-term memories from conversations.
- **Usage aggregator** → roll up tokens/costs for the dashboard.
- **Audit writer** → append immutable audit records.

This keeps the request path fast and makes heavy work async + retryable.

## 6. Multi-tenancy model

`organization → workspace → user`. Every row carries `workspace_id`; Postgres
Row-Level Security policies enforce isolation. Qdrant collections are namespaced
by `workspace_id` payload filter. MinIO objects are prefixed `wks/{workspace_id}/`.

## 7. Deployment topology

See [10-deployment-infra.md](10-deployment-infra.md). In production each box maps
to a Kubernetes Deployment with HPA; data stores are managed/stateful sets.
