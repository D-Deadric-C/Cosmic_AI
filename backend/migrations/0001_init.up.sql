-- Cosmic — initial schema
-- Requires: PostgreSQL 14+

create extension if not exists "pgcrypto";
create extension if not exists "citext";
create extension if not exists "pg_trgm";

-- ─── Enums ──────────────────────────────────────────────────────────────
create type provider_kind as enum (
    'openai', 'anthropic', 'gemini', 'grok', 'deepseek', 'openrouter', 'ollama'
);
create type member_role     as enum ('owner', 'admin', 'member', 'viewer');
create type message_role    as enum ('system', 'user', 'assistant', 'tool');
create type document_status as enum ('uploaded','parsing','chunking','embedding','ready','failed');
create type memory_scope    as enum ('user', 'project', 'conversation', 'long_term');
create type run_status      as enum ('queued','running','succeeded','failed','cancelled');

-- ─── updated_at trigger helper ──────────────────────────────────────────
create or replace function set_updated_at() returns trigger as $$
begin new.updated_at = now(); return new; end;
$$ language plpgsql;

-- ─── Identity & tenancy ─────────────────────────────────────────────────
create table users (
    id           uuid primary key default gen_random_uuid(), -- = supabase auth uid
    email        citext unique not null,
    display_name text,
    avatar_url   text,
    created_at   timestamptz not null default now(),
    updated_at   timestamptz not null default now()
);
create trigger trg_users_updated before update on users
    for each row execute function set_updated_at();

create table organizations (
    id         uuid primary key default gen_random_uuid(),
    name       text not null,
    created_by uuid references users(id),
    created_at timestamptz not null default now()
);

create table workspaces (
    id              uuid primary key default gen_random_uuid(),
    organization_id uuid references organizations(id) on delete cascade,
    name            text not null,
    routing_policy  jsonb not null default '{}'::jsonb,
    created_at      timestamptz not null default now(),
    updated_at      timestamptz not null default now()
);
create trigger trg_workspaces_updated before update on workspaces
    for each row execute function set_updated_at();

create table workspace_members (
    workspace_id uuid not null references workspaces(id) on delete cascade,
    user_id      uuid not null references users(id) on delete cascade,
    role         member_role not null default 'member',
    created_at   timestamptz not null default now(),
    primary key (workspace_id, user_id)
);
create index idx_members_user on workspace_members(user_id);

-- ─── Providers (BYO encrypted keys) ─────────────────────────────────────
create table providers (
    id                 uuid primary key default gen_random_uuid(),
    workspace_id       uuid not null references workspaces(id) on delete cascade,
    kind               provider_kind not null,
    label              text not null,
    api_key_ciphertext bytea,           -- AES-256-GCM, null for keyless (ollama)
    api_key_nonce      bytea,
    api_key_masked     text,            -- e.g. 'sk-...AB12' (safe to show)
    base_url           text,
    enabled            boolean not null default true,
    status             text not null default 'unknown',
    last_tested_at     timestamptz,
    created_at         timestamptz not null default now(),
    updated_at         timestamptz not null default now()
);
create trigger trg_providers_updated before update on providers
    for each row execute function set_updated_at();
create index idx_providers_ws on providers(workspace_id);

-- ─── Chats & messages ───────────────────────────────────────────────────
create table chat_folders (
    id           uuid primary key default gen_random_uuid(),
    workspace_id uuid not null references workspaces(id) on delete cascade,
    parent_id    uuid references chat_folders(id) on delete cascade,
    name         text not null,
    created_at   timestamptz not null default now()
);
create index idx_folders_ws on chat_folders(workspace_id);

create table chats (
    id           uuid primary key default gen_random_uuid(),
    workspace_id uuid not null references workspaces(id) on delete cascade,
    user_id      uuid not null references users(id),
    folder_id    uuid references chat_folders(id) on delete set null,
    title        text not null default 'New chat',
    model_hint   text,
    pinned       boolean not null default false,
    summary      text,                     -- rolling conversation memory
    created_at   timestamptz not null default now(),
    updated_at   timestamptz not null default now(),
    deleted_at   timestamptz
);
create trigger trg_chats_updated before update on chats
    for each row execute function set_updated_at();
create index idx_chats_ws_created on chats(workspace_id, created_at desc);

create table messages (
    id            uuid primary key default gen_random_uuid(),
    chat_id       uuid not null references chats(id) on delete cascade,
    parent_id     uuid references messages(id) on delete set null, -- regenerate tree
    role          message_role not null,
    content       text not null default '',
    content_json  jsonb not null default '{}'::jsonb,  -- parts, attachments, tool calls
    provider_kind provider_kind,
    model         text,
    created_at    timestamptz not null default now()
);
create index idx_messages_chat on messages(chat_id, created_at);
alter table messages add column content_tsv tsvector
    generated always as (to_tsvector('english', coalesce(content,''))) stored;
create index idx_messages_tsv on messages using gin(content_tsv);

create table message_usage (
    id                uuid primary key default gen_random_uuid(),
    message_id        uuid not null references messages(id) on delete cascade,
    workspace_id      uuid not null references workspaces(id) on delete cascade,
    provider_kind     provider_kind not null,
    model             text not null,
    prompt_tokens     integer not null default 0,
    completion_tokens integer not null default 0,
    total_tokens      integer not null default 0,
    cost_usd          numeric(12,6) not null default 0,
    latency_ms        integer not null default 0,
    created_at        timestamptz not null default now()
);
create index idx_usage_ws_created on message_usage(workspace_id, created_at desc);

-- ─── Prompt templates ───────────────────────────────────────────────────
create table prompt_templates (
    id           uuid primary key default gen_random_uuid(),
    workspace_id uuid not null references workspaces(id) on delete cascade,
    name         text not null,
    body         text not null,
    variables    jsonb not null default '[]'::jsonb,
    shared       boolean not null default false,
    created_at   timestamptz not null default now()
);
create index idx_templates_ws on prompt_templates(workspace_id);

-- ─── Knowledge base ─────────────────────────────────────────────────────
create table collections (
    id           uuid primary key default gen_random_uuid(),
    workspace_id uuid not null references workspaces(id) on delete cascade,
    name         text not null,
    description  text,
    created_at   timestamptz not null default now()
);
create index idx_collections_ws on collections(workspace_id);

create table documents (
    id            uuid primary key default gen_random_uuid(),
    workspace_id  uuid not null references workspaces(id) on delete cascade,
    collection_id uuid references collections(id) on delete set null,
    filename      text not null,
    mime_type     text not null,
    object_key    text not null,           -- MinIO key
    size_bytes    bigint not null default 0,
    status        document_status not null default 'uploaded',
    page_count    integer,
    error         text,
    version       integer not null default 1,
    created_at    timestamptz not null default now(),
    updated_at    timestamptz not null default now()
);
create trigger trg_documents_updated before update on documents
    for each row execute function set_updated_at();
create index idx_documents_ws on documents(workspace_id, created_at desc);

create table document_chunks (
    id             uuid primary key default gen_random_uuid(),
    document_id    uuid not null references documents(id) on delete cascade,
    workspace_id   uuid not null references workspaces(id) on delete cascade,
    ordinal        integer not null,
    content        text not null,
    token_count    integer not null default 0,
    page           integer,
    heading_path   text,
    qdrant_point_id uuid,
    created_at     timestamptz not null default now()
);
create index idx_chunks_doc on document_chunks(document_id, ordinal);
alter table document_chunks add column content_tsv tsvector
    generated always as (to_tsvector('english', coalesce(content,''))) stored;
create index idx_chunks_tsv on document_chunks using gin(content_tsv);
create index idx_chunks_trgm on document_chunks using gin(content gin_trgm_ops);

-- ─── Memory ─────────────────────────────────────────────────────────────
create table memories (
    id                uuid primary key default gen_random_uuid(),
    workspace_id      uuid not null references workspaces(id) on delete cascade,
    user_id           uuid references users(id) on delete cascade,
    scope             memory_scope not null,
    chat_id           uuid references chats(id) on delete cascade,
    content           text not null,
    importance        smallint not null default 1,
    embedding_point_id uuid,
    source_message_id uuid references messages(id) on delete set null,
    created_at        timestamptz not null default now(),
    last_used_at      timestamptz
);
create index idx_memories_ws_scope on memories(workspace_id, scope);

-- ─── Agents ─────────────────────────────────────────────────────────────
create table agent_runs (
    id           uuid primary key default gen_random_uuid(),
    workspace_id uuid not null references workspaces(id) on delete cascade,
    user_id      uuid not null references users(id),
    agent_type   text not null,
    status       run_status not null default 'queued',
    input        jsonb not null default '{}'::jsonb,
    output       jsonb,
    error        text,
    started_at   timestamptz,
    finished_at  timestamptz,
    created_at   timestamptz not null default now()
);
create index idx_runs_ws on agent_runs(workspace_id, created_at desc);

create table agent_steps (
    id         uuid primary key default gen_random_uuid(),
    run_id     uuid not null references agent_runs(id) on delete cascade,
    idx        integer not null,
    kind       text not null,          -- plan|tool_call|tool_result|reasoning|final
    payload    jsonb not null default '{}'::jsonb,
    tokens     integer not null default 0,
    created_at timestamptz not null default now()
);
create index idx_steps_run on agent_steps(run_id, idx);

-- ─── Audit (append-only) ────────────────────────────────────────────────
create table audit_logs (
    id           uuid primary key default gen_random_uuid(),
    workspace_id uuid references workspaces(id) on delete set null,
    actor_id     uuid references users(id) on delete set null,
    action       text not null,
    target_type  text,
    target_id    text,
    ip           inet,
    user_agent   text,
    metadata     jsonb not null default '{}'::jsonb,
    created_at   timestamptz not null default now()
);
create index idx_audit_ws_created on audit_logs(workspace_id, created_at desc);

-- ─── Usage rollup ───────────────────────────────────────────────────────
create table usage_daily (
    workspace_id  uuid not null references workspaces(id) on delete cascade,
    day           date not null,
    provider_kind provider_kind not null,
    model         text not null,
    tokens        bigint not null default 0,
    cost_usd      numeric(14,6) not null default 0,
    request_count bigint not null default 0,
    primary key (workspace_id, day, provider_kind, model)
);
