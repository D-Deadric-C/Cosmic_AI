from fastapi import APIRouter, Depends
from pydantic import BaseModel

from app.core.chunking import chunk_text
from app.core.config import Settings, get_settings
from app.core.embeddings import Embedder

router = APIRouter(prefix="/v1", tags=["embeddings"])


class EmbedRequest(BaseModel):
    texts: list[str]


class EmbedResponse(BaseModel):
    vectors: list[list[float]]
    dim: int


@router.post("/embeddings", response_model=EmbedResponse)
async def embed(req: EmbedRequest, settings: Settings = Depends(get_settings)) -> EmbedResponse:
    vectors = await Embedder(settings).embed(req.texts)
    dim = len(vectors[0]) if vectors else settings.embedding_dim
    return EmbedResponse(vectors=vectors, dim=dim)


class ChunkRequest(BaseModel):
    text: str
    page: int | None = None
    heading_path: str | None = None


@router.post("/chunk")
async def chunk(req: ChunkRequest, settings: Settings = Depends(get_settings)) -> dict:
    chunks = chunk_text(
        req.text,
        size_tokens=settings.chunk_size_tokens,
        overlap_tokens=settings.chunk_overlap_tokens,
        page=req.page,
        heading_path=req.heading_path,
    )
    return {"chunks": [c.__dict__ for c in chunks], "count": len(chunks)}
