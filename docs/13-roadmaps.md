# 13 — Feature & Development Roadmaps

## Feature roadmap (product)

### Phase 0 — Foundation (this repo)
- Monorepo, architecture, schema, infra, CI skeleton.
- Go gateway with clean architecture, AI provider fabric + router.
- Flutter shell (theme, router, auth, chat scaffold).

### Phase 1 — MVP: Unified Chat (weeks 1–6)
- Supabase auth (email/Google/GitHub) end-to-end.
- BYO provider keys: add/test/enable/disable, encrypted vault.
- Streaming chat (SSE), markdown + syntax highlighting, model switching.
- Chat history, folders, regenerate, prompt templates.
- Auto + manual routing across OpenAI/Claude/Gemini/DeepSeek/Grok/OpenRouter/Ollama.
- Usage metering + basic dashboard.

### Phase 2 — Knowledge & Documents (weeks 7–12)
- Document upload (PDF/DOCX/TXT/MD) → MinIO → async index.
- Chunking + embeddings + Qdrant; hybrid search + re-ranking.
- Chat-with-docs (RAG) with citations.
- Document tools: summarize, rewrite, grammar, cite, highlights.
- Collections + workspaces.

### Phase 3 — Memory & Agents (weeks 13–20)
- Memory system (user/project/conversation/long-term), extraction + recall.
- LangGraph agents: Coding, Research, Document, Data, Presentation.
- Agent run timeline UI; tool calling; sandboxed execution.

### Phase 4 — Code Studio & Voice (weeks 21–28)
- Monaco-based Code Studio: multi-file, AI edit/refactor/debug/explain,
  project explorer, terminal, code search, cross-file AI edits.
- Voice: STT input, TTS responses.
- Local AI: Ollama auto-detect, Cloud/Local/Hybrid modes, CUDA.

### Phase 5 — Enterprise & Scale (weeks 29+)
- Orgs/teams, SSO/SAML, granular RBAC, audit export.
- Cost budgets/quotas, billing, admin console.
- Realtime duplex voice, collaboration, mobile parity polish.
- SOC 2 readiness, regional residency.

## Development roadmap (engineering execution)

| Sprint | Backend (Go) | AI (Python) | Frontend (Flutter) | Infra |
|--------|--------------|-------------|--------------------|-------|
| 1 | config, DI, health, JWT mw, error envelope | service skeleton, gRPC stubs | shell, theme, router, login | compose, migrations runner |
| 2 | providers CRUD + vault + test | embeddings endpoint | providers UI, BYO keys | CI lint/test |
| 3 | chat + SSE + router | — | chat workspace + streaming | metrics + Grafana |
| 4 | usage metering, folders, templates | — | history, folders, dashboard | k8s base + staging |
| 5 | documents upload + events | indexer (parse/chunk/embed) | upload + KB UI | GPU node pool |
| 6 | search API | hybrid search + rerank | search + chat-with-docs | alerting |
| 7 | memory API | extractor + recall | memory settings | backups/DR |
| 8 | agents API + WS | LangGraph agents + tools | agent timeline | autoscaling |
| 9 | code studio API + terminal WS | code tools | Monaco studio | sandbox runtime |
| 10 | voice endpoints, hardening | STT/TTS | voice UI, polish | prod cutover, SOC2 prep |

## Definition of done (every feature)

Tests (unit + integration) · OpenAPI updated · metrics + logs · RBAC + RLS ·
error states + empty states in UI · docs updated · dashboards/alerts where
relevant.
