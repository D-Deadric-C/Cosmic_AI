"""Cosmic AI service — FastAPI app exposing embeddings, RAG and agents.

The Go gateway is the single client; this service owns AI-native workloads
(embeddings, chunking, hybrid-search fusion, LangGraph agents).
"""
from fastapi import FastAPI
from prometheus_client import make_asgi_app

from app.core.config import get_settings
from app.routers import agents, embeddings, rag

settings = get_settings()

app = FastAPI(
    title="Cosmic AI Service",
    version="0.1.0",
    description="Embeddings, RAG and LangGraph agents for the Cosmic platform.",
)

app.include_router(embeddings.router)
app.include_router(rag.router)
app.include_router(agents.router)

# Prometheus metrics at /metrics
app.mount("/metrics", make_asgi_app())


@app.get("/health")
async def health() -> dict:
    return {"status": "ok", "env": settings.app_env}


if __name__ == "__main__":
    import uvicorn

    uvicorn.run("app.main:app", host="0.0.0.0", port=settings.port, reload=True)
