# 10 — Deployment & Infrastructure Architecture

## Environments

| Env | Purpose | Infra |
|-----|---------|-------|
| **development** | local dev | `deploy/docker-compose.yml` (all deps in containers) |
| **staging** | pre-prod, mirrors prod | Kubernetes namespace `cosmic-staging` |
| **production** | live | Kubernetes namespace `cosmic-prod`, HA data stores |

Config is 12-factor: everything via env vars / sealed secrets. No secrets in
images or git.

## Containerization

Every service ships a multi-stage Docker image:

- **backend** — `golang:1.26` builder → `gcr.io/distroless/static` (~15 MB, no shell).
- **ai-service** — `python:3.12-slim` (CUDA base image for GPU nodes).
- **frontend** — `flutter build web` → served by `nginx:alpine`.

## Local: docker-compose

`deploy/docker-compose.yml` brings up Postgres, Redis, Qdrant, MinIO,
Prometheus, Grafana (and optionally the app services). One command:
`docker compose up -d`.

## Kubernetes (staging/prod)

```
                 ┌────────────── Ingress (NGINX / cloud LB + TLS) ─────────────┐
                 │  cosmic.app → frontend     api.cosmic.app → backend          │
                 └───────┬───────────────────────────┬──────────────────────────┘
                         ▼                            ▼
                ┌────────────────┐          ┌────────────────────┐
                │ frontend Deploy│          │ backend Deploy + HPA│  (3..N replicas)
                │ (nginx, static)│          │ (Go, distroless)    │
                └────────────────┘          └─────────┬───────────┘
                                                       │ gRPC
                                            ┌──────────▼───────────┐
                                            │ ai-service Deploy+HPA │ (GPU node pool)
                                            │ (FastAPI/LangGraph)   │
                                            └──────────┬───────────┘
   Stateful (managed or StatefulSets):                 │
   ┌───────────┐ ┌────────┐ ┌────────┐ ┌────────┐      │
   │ Postgres  │ │ Redis  │ │ Qdrant │ │ MinIO  │◄─────┘
   │ (primary+ │ │ (HA)   │ │ (HA)   │ │ (dist) │
   │  replica) │ └────────┘ └────────┘ └────────┘
   └───────────┘
   Observability: Prometheus + Grafana + Alertmanager + Loki (logs) + Tempo (traces)
```

- **HPA** on backend (CPU + RPS) and ai-service (GPU util / queue depth).
- **PodDisruptionBudgets**, **readiness/liveness probes**, rolling updates.
- **NetworkPolicies**: only the gateway may reach data stores; ai-service
  reachable only from the gateway.
- **Secrets** via Sealed Secrets / External Secrets Operator (e.g. from Vault).
- Manifests in [`deploy/k8s/`](../deploy/k8s) (Kustomize base + overlays per env).

## CI/CD (GitHub Actions)

```
push / PR
  ├─ lint + unit tests (Go: go test/vet/golangci, Py: ruff/pytest, Flutter: analyze/test)
  ├─ build images (buildx, cache) → push to registry on main/tags
  ├─ trivy image + dependency scan (fail on HIGH/CRITICAL)
  ├─ deploy → staging (kustomize) on merge to main
  └─ deploy → prod on semver tag (manual approval gate)
```

Pipelines in [`.github/workflows/`](../.github/workflows). DB migrations run as a
pre-deploy Kubernetes Job (`migrate-up`) with automatic rollback on failure.

## Observability

- **Prometheus** scrapes `/metrics` from every service.
- **Grafana** dashboards: API latency (p50/p95/p99), AI response time per
  provider/model, token usage, error rate, cost.
- **Alertmanager** rules: high error rate, latency SLO breach, cost spike,
  provider circuit-breaker open, queue backlog.
- **Tracing** via OpenTelemetry → Tempo; **logs** via Loki. Trace IDs flow from
  Flutter → Go → Python.

## Backups & DR

Postgres PITR (WAL archiving) + nightly snapshots; Qdrant + MinIO periodic
snapshots to object storage in a second region. Documented RPO ≤ 15 min,
RTO ≤ 1 h. Restores rehearsed quarterly.
