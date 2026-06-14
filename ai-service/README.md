# Cosmic AI Service

Python FastAPI microservice for AI-native workloads: embeddings, chunking,
hybrid-search fusion (RRF), and LangGraph agents. The Go gateway is its only
client.

## Run

```bash
pip install -r requirements.txt
uvicorn app.main:app --reload --port 8090
```

## Endpoints

| Method | Path                       | Purpose                              |
|--------|----------------------------|--------------------------------------|
| GET    | `/health`                  | liveness                             |
| GET    | `/metrics`                 | Prometheus metrics                   |
| POST   | `/v1/embeddings`           | batch embeddings                     |
| POST   | `/v1/chunk`                | structure-aware chunking             |
| POST   | `/v1/search/embed-query`   | embed a query for vector search      |
| POST   | `/v1/search/fuse`          | reciprocal rank fusion of two lists  |
| GET    | `/v1/agents`               | list agent types                     |
| POST   | `/v1/agents/runs`          | run a LangGraph agent                |

## Layout

```
app/
├── main.py            # FastAPI app
├── core/              # config, embeddings, chunking
├── routers/           # embeddings, rag, agents
└── agents/            # LangGraph generic graph + agent registry
```

See [`docs/07-agent-architecture.md`](../docs/07-agent-architecture.md) and
[`docs/09-knowledge-base.md`](../docs/09-knowledge-base.md).
