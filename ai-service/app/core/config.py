"""Typed settings for the Cosmic AI service (12-factor)."""
from functools import lru_cache

from pydantic_settings import BaseSettings, SettingsConfigDict


class Settings(BaseSettings):
    model_config = SettingsConfigDict(env_file=".env", extra="ignore")

    app_env: str = "development"
    port: int = 8090

    qdrant_url: str = "http://localhost:6333"
    qdrant_api_key: str = ""

    # Embeddings: provider-selectable. Default to a local/Ollama embedder so the
    # platform works offline; can be swapped for OpenAI text-embedding-3-*.
    embedding_provider: str = "ollama"  # ollama | openai
    embedding_model: str = "nomic-embed-text"
    embedding_dim: int = 768
    ollama_host: str = "http://localhost:11434"
    openai_api_key: str = ""

    # Chunking
    chunk_size_tokens: int = 600
    chunk_overlap_tokens: int = 80


@lru_cache
def get_settings() -> Settings:
    return Settings()
