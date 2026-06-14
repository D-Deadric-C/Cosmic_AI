# 14 — Study Guide: What to Learn (and How to Study Cosmic)

This guide turns the Cosmic codebase into a curriculum. It maps every technology
to *where it lives in the repo*, *why it's used*, and *what to learn* — plus a
week-by-week plan.

## How to read the codebase (suggested order)

1. `README.md` → the big picture.
2. `docs/01-system-architecture.md` → how the pieces fit.
3. `backend/internal/domain/` → the core entities (no dependencies — start here).
4. `backend/internal/ai/` → the unified provider interface + router (the heart).
5. `backend/internal/usecase/` → how a chat request is orchestrated.
6. `backend/internal/transport/http/` → how HTTP/SSE reaches the usecases.
7. `backend/cmd/api/main.go` → how everything is wired together (composition root).
8. `ai-service/app/` → embeddings, chunking, RAG fusion, LangGraph agents.
9. `frontend/lib/` → theme → router → features.
10. `deploy/` → how it ships.

> Golden rule: **follow one request end-to-end.** Trace "send a chat message"
> from the Flutter composer → SSE client → Go handler → usecase → router →
> provider → back as streamed tokens. If you understand that single path, you
> understand 70% of the system.

---

## The skill tree

### 1. Go (backend language)
- **Learn:** syntax, structs/interfaces, goroutines & channels, `context.Context`,
  error handling, slices/maps, JSON, the standard `net/http`.
- **In Cosmic:** the entire `backend/`. Streaming uses goroutines + channels
  (`internal/usecase/chat_usecase.go` `pump()`), interfaces enable clean
  architecture (`domain/*.go`).
- **Why:** Go's concurrency model is ideal for thousands of simultaneous
  streaming connections with tiny memory overhead.
- **Resources:** *A Tour of Go*, *The Go Programming Language* (Donovan &
  Kernighan), Go by Example.

### 2. Clean Architecture & design patterns
- **Learn:** dependency inversion, the repository pattern, dependency injection,
  ports & adapters (hexagonal), SOLID.
- **In Cosmic:** `docs/03-backend-structure.md`; the `domain → usecase →
  repository/transport` layering; DI in `cmd/api/main.go`.
- **Why:** keeps business logic testable and independent of frameworks/DBs.
- **Resources:** *Clean Architecture* (Robert C. Martin); the "Standard Go
  Project Layout"; *Domain-Driven Design Distilled*.

### 3. Fiber & web/API fundamentals
- **Learn:** HTTP methods/status codes, REST design, middleware, **SSE**,
  **WebSockets**, JWT, CORS, rate limiting.
- **In Cosmic:** `internal/transport/http/` (server, middleware, handlers);
  SSE in `handler/chat_handler.go`; `docs/05-api-design.md`.
- **Why:** the gateway is the contract between every client and the system.
- **Resources:** Fiber docs, MDN HTTP docs, "Server-Sent Events" on MDN.

### 4. Databases — PostgreSQL
- **Learn:** SQL, schema design, indexes, foreign keys, transactions, JSONB,
  full-text search (`tsvector`), enums, triggers, connection pooling, and
  **Row-Level Security**.
- **In Cosmic:** `backend/migrations/0001_init.up.sql`; `docs/02-database-schema.md`;
  pooling in `internal/platform/db/postgres.go`; queries in
  `internal/repository/postgres/`.
- **Why:** Postgres is the source of truth; FTS powers lexical search.
- **Resources:** *PostgreSQL: Up and Running*, use.the.index.luke.com (indexes),
  the official PostgreSQL tutorial.

### 5. Redis (cache / rate limiting / pub-sub)
- **Learn:** key/value model, TTLs, atomic ops (`INCR`), pub/sub, streams.
- **In Cosmic:** `internal/platform/cache/redis.go`; the limiter in
  `middleware/ratelimit.go`.
- **Why:** shared state across stateless gateway replicas; fast counters.
- **Resources:** redis.io docs, "Redis in Action".

### 6. AI / LLM engineering (the core domain)
- **Learn:** how chat completion APIs work, tokens & context windows, streaming,
  temperature, function/tool calling, embeddings, prompt design, cost modelling.
- **In Cosmic:** `internal/ai/` (provider interface, providers, `catalog.go`),
  the **router** (`ai/router/router.go`), `docs/06-ai-routing.md`.
- **Why:** the unified provider + intelligent routing is Cosmic's differentiator.
- **Resources:** OpenAI/Anthropic API docs, "Prompt Engineering Guide"
  (promptingguide.ai), Andrej Karpathy's "Intro to LLMs" talk.

### 7. RAG, embeddings & vector search
- **Learn:** embeddings, cosine similarity, chunking strategies, ANN search,
  hybrid search, **Reciprocal Rank Fusion**, re-ranking (cross-encoders).
- **In Cosmic:** `ai-service/app/core/` (embeddings, chunking),
  `app/routers/rag.py` (RRF), `docs/09-knowledge-base.md`.
- **Why:** lets the AI answer from the user's own documents with citations.
- **Resources:** Qdrant docs, Pinecone's "Learn" series, "The Illustrated Word2Vec".

### 8. Python AI stack (FastAPI + LangGraph)
- **Learn:** Python typing, async/await, FastAPI (Pydantic models, dependency
  injection), and **LangGraph** (state graphs, nodes, edges, tools, checkpoints).
- **In Cosmic:** `ai-service/app/` (FastAPI app), `app/agents/base.py`
  (LangGraph graph), `docs/07-agent-architecture.md`.
- **Why:** agents need multi-step reasoning, tool calls, and memory — LangGraph's
  sweet spot.
- **Resources:** FastAPI docs, LangGraph docs/tutorials, "AI Agents" by DeepLearning.AI.

### 9. AI agents & tool calling
- **Learn:** the plan→act→reflect loop, tool schemas, sandboxed execution,
  guardrails (max steps, budgets), memory access.
- **In Cosmic:** `docs/07-agent-architecture.md`, `ai-service/app/agents/`.
- **Why:** agents turn chat into autonomous task completion.

### 10. Memory systems
- **Learn:** short vs long-term memory, summarization, semantic dedupe,
  decay/forgetting, recall + prompt assembly.
- **In Cosmic:** `docs/08-memory-architecture.md`; `memories` table.
- **Why:** makes the assistant feel continuous and personalized.

### 11. Flutter & Dart (frontend)
- **Learn:** Dart, widgets (stateless/stateful), layout, Material 3, async,
  **Riverpod** (state mgmt), **GoRouter** (routing), **Freezed** (models),
  **Dio** (HTTP), responsive design.
- **In Cosmic:** `frontend/lib/` — theme (`core/theme`), router (`core/router`),
  streaming chat (`features/chat`), `docs/04-flutter-structure.md`,
  `docs/11-design-system.md`.
- **Why:** one codebase → web + Android + iOS.
- **Resources:** Flutter docs + codelabs, Riverpod docs, "Flutter Apprentice".

### 12. Security engineering
- **Learn:** authn vs authz, JWT, OAuth, **RBAC**, symmetric encryption
  (**AES-256-GCM**), key management, rate limiting, audit logging, prompt
  injection, the OWASP Top 10.
- **In Cosmic:** `internal/security/` (vault, jwt, rbac), `docs/12-security.md`.
- **Why:** users store API keys and private documents — security is non-negotiable.
- **Resources:** OWASP Top 10, *Web Application Security* (Hoffman), jwt.io.

### 13. DevOps, containers & Kubernetes
- **Learn:** Docker (multi-stage builds, distroless), docker-compose,
  Kubernetes (Deployments, Services, Ingress, HPA, ConfigMaps/Secrets),
  **Kustomize**, CI/CD (GitHub Actions), the 12-factor app.
- **In Cosmic:** `*/Dockerfile`, `deploy/docker-compose.yml`, `deploy/k8s/`,
  `.github/workflows/`, `docs/10-deployment-infra.md`.
- **Why:** ship reliably across dev/staging/prod and scale horizontally.
- **Resources:** "Docker Get Started", *Kubernetes Up & Running*, 12factor.net.

### 14. Observability
- **Learn:** metrics vs logs vs traces, Prometheus (PromQL), Grafana dashboards,
  alerting, SLIs/SLOs, OpenTelemetry.
- **In Cosmic:** `deploy/monitoring/`, `docs/10-deployment-infra.md`.
- **Why:** you can't operate what you can't see (latency, cost, errors).
- **Resources:** Prometheus docs, *Observability Engineering* (Majors et al.).

### 15. Event-driven architecture
- **Learn:** message queues/streams, pub/sub, idempotency, eventual consistency.
- **In Cosmic:** `docs/01` (event bus), the async indexer/memory-extractor design.
- **Why:** keeps the request path fast; heavy work becomes retryable + scalable.

---

## Prerequisite map (learn in this order)

```
Programming basics
   ├─► Go ───────────► Clean Architecture ─► Fiber/APIs ─► Backend mastery
   ├─► SQL/Postgres ─► Redis ─────────────► Data layer
   ├─► HTTP/REST ────► JWT/Auth ──────────► Security
   ├─► Python ───────► FastAPI ───────────► LangGraph ─► Agents
   ├─► LLM basics ───► Embeddings/RAG ────► Vector search/Qdrant
   ├─► Dart ─────────► Flutter ───────────► Riverpod/GoRouter ─► Frontend
   └─► Docker ───────► Kubernetes ────────► CI/CD ─► Observability ─► DevOps
```

---

## A 6-week study plan

| Week | Focus | Build to prove it |
|------|-------|-------------------|
| **1** | Go fundamentals + clean architecture | Read `domain/` + `usecase/`; write a unit test for the router (`router_test.go` is a model). |
| **2** | Postgres + Redis + repositories | Run `0001_init.up.sql`; write a new query in `repository/postgres/`. |
| **3** | APIs, JWT, SSE, security | Trace a request through `transport/http/`; add a new endpoint; understand `security/vault.go`. |
| **4** | LLM + AI routing | Read `ai/` end to end; add a provider to `catalog.go`; tweak router weights. |
| **5** | Python: FastAPI + RAG + LangGraph agents | Run the AI service; modify the chunker; add a tool to an agent. |
| **6** | Flutter + DevOps | Run the web app; add a screen; read the K8s manifests + CI workflows. |

## Capstone exercises (deepen mastery)
1. **End-to-end feature:** implement document upload → chunk → embed → Qdrant →
   hybrid search → chat-with-docs (the next vertical slice).
2. **New provider:** add a provider implementing `ai.Provider` and register it.
3. **New agent:** add a LangGraph agent with a real tool (e.g. web search).
4. **Observability:** add a Prometheus counter for tokens and a Grafana panel.
5. **Security:** implement Postgres Row-Level Security with per-request
   `app.workspace_id` and verify cross-tenant isolation.

## Mental models to internalize
- **Dependencies point inward** (clean architecture).
- **Stream, don't block** (SSE/goroutines for AI latency).
- **Bring-your-own-key + encrypt at rest** (trust & privacy).
- **Hybrid beats single** (lexical ⊕ semantic ⊕ rerank).
- **Make heavy work async** (events, not request-path).
- **Measure everything** (tokens, cost, latency, errors).
