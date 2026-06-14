# 02 — Database Schema

PostgreSQL is the source of truth. Qdrant stores vectors (referenced by
`chunk_id`). Redis is ephemeral. MinIO stores blobs (referenced by `object_key`).

The authoritative DDL lives in [`backend/migrations/`](../backend/migrations).
This document is the conceptual overview.

## Entity-relationship overview

```
organizations ──< workspaces ──< workspace_members >── users
                       │
       ┌───────────────┼────────────────┬───────────────┬─────────────┐
       │               │                │               │             │
   providers      collections        chats          documents      memories
  (BYO keys)          │                │               │
                  documents        messages        doc_chunks ──(vector)──► Qdrant
                                       │
                                  message_usage
                                       │
                                  agent_runs ──< agent_steps
```

## Core tables

### `users`
Mirror of Supabase `auth.users` (we never store passwords — Supabase owns auth).
| column | type | notes |
|--------|------|-------|
| id | uuid PK | = Supabase user id |
| email | citext unique | |
| display_name | text | |
| avatar_url | text | |
| created_at / updated_at | timestamptz | |

### `organizations` / `workspaces` / `workspace_members`
Multi-tenant hierarchy. `workspace_members.role ∈ {owner, admin, member, viewer}`
drives RBAC.

### `providers` — Bring-Your-Own-Key vault
| column | type | notes |
|--------|------|-------|
| id | uuid PK | |
| workspace_id | uuid FK | |
| kind | provider_kind enum | openai, anthropic, gemini, grok, deepseek, openrouter, ollama |
| label | text | user-facing name |
| api_key_ciphertext | bytea | AES-256-GCM encrypted |
| api_key_nonce | bytea | per-key nonce |
| base_url | text | optional override (Ollama, self-host) |
| enabled | bool | |
| status | text | unknown / healthy / error |
| last_tested_at | timestamptz | |
| created_at | timestamptz | |

> **Keys are never returned to the client in plaintext.** Only metadata + a
> masked suffix (`sk-...AB12`) is exposed.

### `chats` / `messages`
| chats | |
|-------|--|
| id, workspace_id, user_id, title, folder_id, model_hint, pinned, created_at |

| messages | |
|----------|--|
| id, chat_id, role (system/user/assistant/tool), content (text), content_json (parts, attachments, tool calls), provider_kind, model, parent_id (for regenerate trees), created_at |

`messages.content_tsv tsvector` (generated) powers full-text search.

### `message_usage`
Per-message metering: `prompt_tokens`, `completion_tokens`, `total_tokens`,
`cost_usd`, `latency_ms`, `provider_kind`, `model`. Feeds the dashboard +
Prometheus.

### `chat_folders`
Hierarchical folders for organizing chats.

### `collections` / `documents` / `document_chunks`
Knowledge base.
| documents | |
|-----------|--|
| id, workspace_id, collection_id, filename, mime_type, object_key (MinIO), size_bytes, status (uploaded/parsing/chunking/embedding/ready/failed), page_count, created_at |

| document_chunks | |
|-----------------|--|
| id, document_id, workspace_id, ordinal, content, token_count, page, heading_path, content_tsv (FTS), qdrant_point_id, created_at |

Hybrid search = Postgres FTS over `content_tsv` ⊕ vector search in Qdrant, fused
with Reciprocal Rank Fusion then re-ranked.

### `memories`
| column | type | notes |
|--------|------|-------|
| id, workspace_id, user_id, scope (user/project/conversation/long_term), chat_id (nullable), content, importance (smallint), embedding_point_id, source_message_id, created_at, last_used_at |

### `agents` / `agent_runs` / `agent_steps`
| agent_runs | id, workspace_id, agent_type, status (queued/running/succeeded/failed), input, output, error, started_at, finished_at |
| agent_steps | id, run_id, idx, kind (plan/tool_call/tool_result/reasoning/final), payload jsonb, tokens, created_at |

### `prompt_templates`
Reusable prompts: id, workspace_id, name, body, variables jsonb, shared.

### `audit_logs`
Append-only: id, workspace_id, actor_id, action, target_type, target_id,
ip, user_agent, metadata jsonb, created_at. **No UPDATE/DELETE grant.**

### `usage_daily` (materialized rollup)
workspace_id, day, provider_kind, model, tokens, cost_usd, request_count.

## Conventions

- All PKs are `uuid` (`gen_random_uuid()` via `pgcrypto`).
- `created_at timestamptz default now()`, `updated_at` maintained by trigger.
- Soft delete via `deleted_at timestamptz` where retention matters.
- Row-Level Security enabled on every tenant table; policies filter by
  `current_setting('app.workspace_id')`.
- Indexes: FK columns, `(workspace_id, created_at desc)` for list endpoints,
  GIN on `*_tsv` and `jsonb` columns.

## Extensions

```sql
create extension if not exists "pgcrypto";   -- gen_random_uuid, crypt
create extension if not exists "citext";      -- case-insensitive email
create extension if not exists "pg_trgm";     -- trigram fuzzy search
-- (pgvector optional: Qdrant is the primary vector store)
```
