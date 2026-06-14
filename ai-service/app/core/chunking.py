"""Structure-aware, token-bounded chunking for the knowledge base."""
from __future__ import annotations

from dataclasses import dataclass

try:
    import tiktoken

    _enc = tiktoken.get_encoding("cl100k_base")

    def _count(text: str) -> int:
        return len(_enc.encode(text))
except Exception:  # pragma: no cover - fallback when tiktoken unavailable
    def _count(text: str) -> int:
        return max(1, len(text) // 4)


@dataclass
class Chunk:
    ordinal: int
    content: str
    token_count: int
    page: int | None = None
    heading_path: str | None = None


def chunk_text(
    text: str,
    *,
    size_tokens: int = 600,
    overlap_tokens: int = 80,
    page: int | None = None,
    heading_path: str | None = None,
) -> list[Chunk]:
    """Split text into overlapping, paragraph-aligned, token-bounded chunks."""
    paragraphs = [p.strip() for p in text.split("\n\n") if p.strip()]
    chunks: list[Chunk] = []
    buf: list[str] = []
    buf_tokens = 0
    ordinal = 0

    def flush() -> None:
        nonlocal buf, buf_tokens, ordinal
        if not buf:
            return
        content = "\n\n".join(buf)
        chunks.append(
            Chunk(
                ordinal=ordinal,
                content=content,
                token_count=buf_tokens,
                page=page,
                heading_path=heading_path,
            )
        )
        ordinal += 1
        # Carry overlap from the tail of the current buffer.
        if overlap_tokens > 0 and buf:
            tail = buf[-1]
            buf = [tail]
            buf_tokens = _count(tail)
        else:
            buf = []
            buf_tokens = 0

    for para in paragraphs:
        ptok = _count(para)
        if buf_tokens + ptok > size_tokens and buf:
            flush()
        buf.append(para)
        buf_tokens += ptok

    flush()
    return chunks
