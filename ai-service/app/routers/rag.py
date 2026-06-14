"""Hybrid-search / RAG endpoints.

Combines lexical (provided by the Go gateway via Postgres FTS) with semantic
search over Qdrant, fused via Reciprocal Rank Fusion. The re-ranking step is a
hook where a cross-encoder can be plugged in.
"""
from fastapi import APIRouter, Depends
from pydantic import BaseModel

from app.core.config import Settings, get_settings
from app.core.embeddings import Embedder

router = APIRouter(prefix="/v1", tags=["rag"])


class Hit(BaseModel):
    chunk_id: str
    score: float
    rank: int


class FuseRequest(BaseModel):
    lexical: list[str]  # chunk_ids ordered by lexical rank
    semantic: list[str]  # chunk_ids ordered by semantic rank
    k: int = 60


@router.post("/search/fuse")
async def fuse(req: FuseRequest) -> dict:
    """Reciprocal Rank Fusion of two ranked lists."""
    scores: dict[str, float] = {}
    for ranked in (req.lexical, req.semantic):
        for rank, cid in enumerate(ranked):
            scores[cid] = scores.get(cid, 0.0) + 1.0 / (req.k + rank + 1)
    fused = sorted(scores.items(), key=lambda kv: kv[1], reverse=True)
    return {
        "results": [
            Hit(chunk_id=cid, score=score, rank=i).model_dump()
            for i, (cid, score) in enumerate(fused)
        ]
    }


class QueryEmbedRequest(BaseModel):
    query: str


@router.post("/search/embed-query")
async def embed_query(req: QueryEmbedRequest, settings: Settings = Depends(get_settings)) -> dict:
    vectors = await Embedder(settings).embed([req.query])
    return {"vector": vectors[0] if vectors else []}
