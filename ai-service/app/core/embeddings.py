"""Embedding generation with a provider-agnostic interface.

Supports a local Ollama embedder (offline-first) and OpenAI. The same interface
is used by the indexer and by RAG query embedding.
"""
from __future__ import annotations

import httpx

from app.core.config import Settings


class Embedder:
    def __init__(self, settings: Settings) -> None:
        self._s = settings

    async def embed(self, texts: list[str]) -> list[list[float]]:
        if not texts:
            return []
        if self._s.embedding_provider == "openai":
            return await self._embed_openai(texts)
        return await self._embed_ollama(texts)

    async def _embed_ollama(self, texts: list[str]) -> list[list[float]]:
        out: list[list[float]] = []
        async with httpx.AsyncClient(timeout=120) as client:
            for text in texts:
                resp = await client.post(
                    f"{self._s.ollama_host}/api/embeddings",
                    json={"model": self._s.embedding_model, "prompt": text},
                )
                resp.raise_for_status()
                out.append(resp.json()["embedding"])
        return out

    async def _embed_openai(self, texts: list[str]) -> list[list[float]]:
        async with httpx.AsyncClient(timeout=120) as client:
            resp = await client.post(
                "https://api.openai.com/v1/embeddings",
                headers={"Authorization": f"Bearer {self._s.openai_api_key}"},
                json={"model": self._s.embedding_model, "input": texts},
            )
            resp.raise_for_status()
            data = resp.json()["data"]
            return [item["embedding"] for item in data]
