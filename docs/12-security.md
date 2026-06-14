# 12 — Security Architecture

Defense in depth across identity, data, transport, and operations.

## Authentication (Supabase)

- Supabase owns credentials, OAuth (Google, GitHub), email, password reset,
  email verification, and session/refresh tokens. **Cosmic never stores
  passwords.**
- Clients obtain a Supabase JWT; the Go gateway **verifies** it on every request
  (HS256 with `SUPABASE_JWT_SECRET`, checks `exp`, `aud`, `iss`).
- `/v1/auth/sync` upserts a local `users` row from verified claims.

## Authorization (RBAC)

- Roles per workspace: `owner > admin > member > viewer`.
- Middleware resolves `(user, workspace)` membership → role; handlers declare a
  required permission (e.g. `providers:write`, `chat:read`). A central policy map
  grants permissions per role.
- **Postgres Row-Level Security** is the backstop: even a logic bug can't leak
  across tenants because policies filter by `app.workspace_id`.

## Secret / API-key storage (BYO keys)

- User provider keys are encrypted with **AES-256-GCM** before they ever touch
  the DB (`security/vault.go`). Master key from `MASTER_ENCRYPTION_KEY`
  (KMS/Vault-managed in prod; rotate via envelope encryption + key versioning).
- Per-key random 12-byte nonce; ciphertext + nonce stored in `bytea` columns.
- Keys are **decrypted only in memory** at call time and never logged or returned
  to clients (only a masked suffix is shown).

## Transport & network

- TLS everywhere (Ingress termination + internal mTLS option).
- NetworkPolicies: only the gateway reaches data stores; ai-service only from
  gateway; `/metrics` not publicly exposed.
- Strict CORS allow-list; security headers (HSTS, X-Content-Type-Options,
  Referrer-Policy, CSP for the web app).

## Rate limiting & abuse

- Redis-backed sliding-window limiter keyed by `(workspace, user, route-class)`.
- Separate buckets for expensive AI routes vs cheap CRUD.
- Per-workspace cost budgets (router enforces) prevent runaway spend.
- Upload size/type validation; documents scanned; MinIO bucket is private
  (presigned URLs only).

## Audit logging

- Append-only `audit_logs` (no UPDATE/DELETE grant) records security-relevant
  actions: auth, key add/rotate/delete, role changes, deletes, exports.
- Includes actor, IP, user-agent, target, metadata, timestamp. Shipped to SIEM.

## Input safety & AI-specific

- Validation on every DTO (size, type, enum).
- Prompt-injection mitigations for RAG/agents: untrusted document content is
  clearly delimited and the model is instructed not to follow instructions found
  in sources; tools are allow-listed; agent code execution is sandboxed with no
  network by default.
- PII handling: workspace-scoped, encrypted at rest; BYO keys mean prompts go to
  the user's own provider account (no cross-customer mixing, no training reuse).

## Operational security

- Distroless images, non-root, read-only root FS, dropped capabilities.
- Dependency + image scanning (Trivy) in CI; Dependabot updates.
- Least-privilege service accounts; secrets via Sealed/External Secrets.
- Structured logs scrub secrets/tokens; correlation via trace IDs.

## Compliance posture (roadmap)

Designed toward SOC 2 / GDPR: data export + delete endpoints, DPA-friendly BYO
model, regional data residency via per-region deployments, audit trail, RBAC.
