# 08 — Memory Architecture

Memory makes Cosmic feel continuous: it remembers user preferences, project
facts, and conversation context to improve future responses.

## Four memory scopes

| Scope | Lifetime | Example | Storage |
|-------|----------|---------|---------|
| **Conversation** | within one chat | "the file we're editing is `auth.go`" | message window + summary in `chats` |
| **Project / Workspace** | per workspace | "this repo uses Fiber + pgx" | `memories(scope=project)` + Qdrant |
| **User** | across all chats | "prefers concise answers, TypeScript" | `memories(scope=user)` + Qdrant |
| **Long-term** | durable, distilled | "shipped v2 launch in Q3, prefers dark UI" | `memories(scope=long_term)` + Qdrant |

## Write path — extraction

```
message.created (event)
        │
        ▼
 conversation buffer grows  ──► when window > threshold:
        │                       summarize older turns → rolling summary
        ▼
 memory extractor (LLM, async)
        │  "extract durable facts/preferences worth remembering"
        ▼
 candidate memories ──► dedupe (semantic) ──► importance score
        │
        ├─► Postgres `memories` (content, scope, importance)
        └─► Qdrant (embedding, payload: {workspace_id, scope, memory_id})
```

Deduplication: embed candidate, search existing memories; if cosine > τ, merge /
update `last_used_at` + importance instead of inserting a duplicate.

## Read path — recall (prompt assembly)

```
new user message
   │
   ▼
build retrieval query (message + recent turns)
   │
   ├─ conversation: last N turns + rolling summary
   ├─ user memory:    Qdrant top-k where scope=user
   ├─ project memory: Qdrant top-k where scope=project, workspace filter
   └─ long-term:      Qdrant top-k where scope=long_term
   ▼
rank + budget (token-aware) ──► inject into system prompt as
   "Relevant context about the user/project:"  (bounded, cited internally)
   ▼
mark recalled memories last_used_at = now  (decay/forgetting signal)
```

## Forgetting / hygiene

- **Decay**: importance decays over time unless reinforced by recall.
- **Eviction**: low-importance, long-unused memories pruned by a periodic job.
- **User control**: memories are listable/editable/deletable in Settings; a
  global "pause memory" toggle and per-chat "don't remember" flag are respected.
- **Privacy**: memories are workspace-scoped, encrypted at rest, never used to
  train provider models (BYO keys, no data sharing).

## Why both Postgres and Qdrant?

Postgres is the authoritative, queryable, ACID record (list, edit, audit).
Qdrant provides fast semantic recall. They are linked by `embedding_point_id`,
kept consistent by the indexer (write Postgres → upsert Qdrant; deletes cascade).
