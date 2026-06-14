# 05 — API Design

Base URL: `/v1`. All responses use a consistent envelope:

```jsonc
// success
{ "data": { ... }, "meta": { "request_id": "..." } }
// error
{ "error": { "code": "not_found", "message": "chat not found" },
  "meta": { "request_id": "..." } }
```

Auth: `Authorization: Bearer <supabase_jwt>` on every endpoint except `/health`
and `/v1/auth/*` callbacks. Tenant context via `X-Workspace-Id` header.

## Conventions

- REST + JSON for CRUD. **SSE** for token streaming. **WebSocket** for
  bidirectional realtime (agent runs, collaborative code studio, voice).
- Cursor pagination: `?limit=50&cursor=<opaque>`. Lists return `meta.next_cursor`.
- Idempotency: mutations accept `Idempotency-Key` header.
- Rate limits surfaced via `X-RateLimit-*` headers; `429` with `Retry-After`.

## Endpoint catalogue

### Health & meta
```
GET    /health                       liveness
GET    /ready                        readiness (db/redis/qdrant checks)
GET    /metrics                      Prometheus (internal network only)
GET    /v1/models                    catalogue of routable models + capabilities
```

### Auth (Supabase-backed)
```
POST   /v1/auth/sync                 upsert local user from verified JWT
GET    /v1/auth/me                   current user + memberships
POST   /v1/auth/logout               revoke session (client-side + audit)
```
> Email/Google/GitHub/password-reset are handled by Supabase SDK on the client;
> the gateway only verifies JWTs and syncs profile data.

### Providers (Bring Your Own Key)
```
GET    /v1/providers                 list configured providers (masked keys)
POST   /v1/providers                 add provider { kind, label, api_key, base_url }
PATCH  /v1/providers/:id             enable/disable, relabel, rotate key
DELETE /v1/providers/:id             remove
POST   /v1/providers/:id/test        live connectivity + auth test
GET    /v1/providers/:id/usage       tokens/cost over a period
```

### Chat
```
GET    /v1/chats                     list (folders, pinned, search ?q=)
POST   /v1/chats                     create
GET    /v1/chats/:id                 chat + messages
PATCH  /v1/chats/:id                 rename, move folder, pin
DELETE /v1/chats/:id
POST   /v1/chats/:id/messages        send message  ──► SSE stream of deltas
POST   /v1/chats/:id/messages/:mid/regenerate   ──► SSE
GET    /v1/chats/folders             folder tree
POST   /v1/chats/folders
```
**Send message request:**
```jsonc
{
  "content": "Refactor this function for readability",
  "attachments": ["object_key_1"],
  "routing": { "mode": "auto" },            // or {"mode":"manual","provider":"anthropic","model":"claude-..."}
  "use_knowledge": ["collection_id"],        // optional RAG grounding
  "use_memory": true
}
```
**SSE stream events:**
```
event: meta   data: {"provider":"anthropic","model":"claude-3-7-sonnet","route_reason":"coding"}
event: delta  data: {"text":"Here"}
event: delta  data: {"text":"'s the"}
event: tool   data: {"name":"kb_search","args":{...}}
event: usage  data: {"prompt_tokens":812,"completion_tokens":143,"cost_usd":0.0041,"latency_ms":1322}
event: done   data: {"message_id":"..."}
```

### Knowledge base
```
GET    /v1/collections
POST   /v1/collections               { name, description }
POST   /v1/documents                 multipart upload → MinIO → async index
GET    /v1/documents/:id             status + metadata
DELETE /v1/documents/:id
POST   /v1/search                    hybrid search { query, scope, collection_id, top_k }
POST   /v1/documents/:id/chat        chat grounded on a single document (SSE)
```

### Documents workspace
```
POST   /v1/documents/:id/summarize
POST   /v1/documents/:id/rewrite     { style }
POST   /v1/documents/:id/grammar
POST   /v1/documents/:id/cite        { format: apa|mla|ieee }
POST   /v1/documents/:id/highlights
```

### Memory
```
GET    /v1/memories                  ?scope=user|project|conversation|long_term
POST   /v1/memories                  manual add
DELETE /v1/memories/:id
POST   /v1/memories/search           semantic recall
```

### Agents
```
GET    /v1/agents                    available agent types + descriptions
POST   /v1/agents/runs               start run { agent_type, input, context } → run_id
GET    /v1/agents/runs/:id           status + steps
WS     /v1/agents/runs/:id/stream    live step events
POST   /v1/agents/runs/:id/cancel
```

### Code studio
```
GET    /v1/code/projects/:id/tree
GET    /v1/code/projects/:id/file?path=...
PUT    /v1/code/projects/:id/file    save
POST   /v1/code/projects/:id/ai/edit { instruction, paths[] } → diff proposals (SSE)
WS     /v1/code/projects/:id/terminal
POST   /v1/code/search               { query, project_id }
```

### Dashboard / usage
```
GET    /v1/usage/summary             tokens, cost, requests by model/provider
GET    /v1/usage/timeseries          ?from&to&granularity
GET    /v1/dashboard/activity        recent activity feed
```

### Voice
```
POST   /v1/voice/transcribe          audio → text (STT)
POST   /v1/voice/speak               text → audio (TTS)
WS     /v1/voice/stream              future realtime duplex
```

## OpenAPI

A full OpenAPI 3.1 spec is generated from handler annotations and served at
`/v1/openapi.json` (and rendered docs at `/v1/docs`). Keep the spec in CI to
catch breaking changes.
