# Cosmic — The Unified AI Operating System

> Multiple AI providers, your own keys, knowledge bases, agents, code studio,
> document intelligence, and local CUDA models — in one platform. Web + Mobile.

Cosmic combines the strengths of ChatGPT, Claude, Gemini, Cursor, Perplexity and
local models behind a single, intelligent routing layer.

```
                ┌──────────────────────────────────────────────┐
                │              Flutter (Web + Mobile)            │
                │   Chat · Code Studio · Docs · KB · Agents      │
                └───────────────┬──────────────────────────────┘
                                │ REST / SSE / WebSocket
                ┌───────────────▼──────────────────────────────┐
                │            Go API Gateway (Fiber)              │
                │  Clean Arch · DI · Repos · Event Bus · RBAC    │
                └───┬───────────┬──────────┬──────────┬─────────┘
            gRPC    │           │          │          │
        ┌───────────▼──┐  ┌─────▼────┐ ┌───▼────┐ ┌───▼─────┐
        │ Python AI Svc│  │ Postgres │ │ Redis  │ │  MinIO  │
        │ LangGraph    │  │  + FTS   │ │ cache  │ │ objects │
        │ Agents/RAG   │  └──────────┘ └────────┘ └─────────┘
        └──────┬───────┘        │
               │          ┌─────▼─────┐
        ┌──────▼──────┐   │  Qdrant   │
        │ AI Providers│   │  vectors  │
        │ OpenAI·Claude   └───────────┘
        │ Gemini·Grok·DeepSeek·OpenRouter·Ollama │
        └────────────────────────────────────────┘
```

## Repository layout (monorepo)

| Path          | Description                                                        |
|---------------|--------------------------------------------------------------------|
| `docs/`       | Architecture, schema, API, AI routing, roadmaps (deliverables 1–14)|
| `backend/`    | Go + Fiber API gateway (clean architecture)                        |
| `ai-service/` | Python FastAPI + LangGraph agents & RAG workloads                  |
| `frontend/`   | Flutter app (web + Android + iOS)                                  |
| `deploy/`     | docker-compose, Kubernetes manifests, Prometheus/Grafana           |
| `.github/`    | CI/CD pipelines                                                     |

## Quick start (local dev)

```bash
# 1. Boot infrastructure (Postgres, Redis, Qdrant, MinIO, Prometheus, Grafana)
cd deploy && docker compose up -d

# 2. Run DB migrations
cd ../backend && make migrate-up

# 3. Run the Go API
make run            # http://localhost:8080

# 4. Run the Python AI service
cd ../ai-service && pip install -r requirements.txt && uvicorn app.main:app --reload --port 8090

# 5. Run the Flutter web app
cd ../frontend && flutter pub get && flutter run -d chrome
```

See [`docs/`](./docs) for the full system design.

## Documentation index

1. [System Architecture](docs/01-system-architecture.md)
2. [Database Schema](docs/02-database-schema.md)
3. [Backend Structure](docs/03-backend-structure.md)
4. [Flutter Structure](docs/04-flutter-structure.md)
5. [API Design](docs/05-api-design.md)
6. [AI Routing Design](docs/06-ai-routing.md)
7. [Agent Architecture](docs/07-agent-architecture.md)
8. [Memory Architecture](docs/08-memory-architecture.md)
9. [Knowledge Base Architecture](docs/09-knowledge-base.md)
10. [Deployment & Infrastructure](docs/10-deployment-infra.md)
11. [UI/UX Design System](docs/11-design-system.md)
12. [Security](docs/12-security.md)
13. [Roadmaps](docs/13-roadmaps.md)

## License

Proprietary — © Cosmic. All rights reserved.
