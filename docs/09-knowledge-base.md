# 09 — Knowledge Base & RAG Architecture

Turn user documents into a searchable, citable knowledge base powering
chat-with-docs, research, and agents.

## Ingestion pipeline

```
Upload (PDF/DOCX/TXT/MD)
   │  multipart → Go gateway
   ▼
Store blob in MinIO  (key: wks/{workspace_id}/{document_id}/{filename})
   │  insert documents(status=uploaded) → emit document.uploaded
   ▼
Indexer (async, Python AI service)
   │
   ├─ 1. PARSE   → extract text + structure (headings, pages, tables)
   │              PDF: PyMuPDF · DOCX: python-docx · MD/TXT: native
   ├─ 2. CHUNK   → structure-aware, ~500–800 tokens, 10–15% overlap,
   │              preserve heading_path + page number per chunk
   ├─ 3. EMBED   → batch embeddings (provider-selectable: OpenAI / local)
   ├─ 4. UPSERT  → Qdrant points {id, vector, payload}
   │              payload: {workspace_id, document_id, chunk_id, page,
   │                        heading_path, collection_id}
   └─ 5. PERSIST → document_chunks rows (content + content_tsv for FTS)
   ▼
documents.status = ready  → emit kb.indexed
```

Status is streamed to the client so users see `parsing → chunking → embedding →
ready` progress.

## Hybrid search

```
query
  ├──────────────► A. LEXICAL: Postgres FTS
  │                   websearch_to_tsquery over document_chunks.content_tsv
  │                   (+ pg_trgm fuzzy for typos)  → ranked list A
  │
  └──────────────► B. SEMANTIC: embed(query) → Qdrant ANN
                      filter payload.workspace_id (+ collection_id)  → ranked list B
                          │
                          ▼
            C. FUSE: Reciprocal Rank Fusion (RRF)
                      score(d) = Σ 1/(k + rank_i(d))
                          │
                          ▼
            D. RE-RANK: cross-encoder re-ranker on top-N fused
                      (bge-reranker / Cohere rerank / local) → final top-k
                          │
                          ▼
            E. RETURN chunks + source doc + page + score (for citations)
```

Lexical catches exact terms/IDs/code; semantic catches paraphrase/meaning; RRF
needs no score calibration; the re-ranker fixes ordering precision. This beats
either method alone.

## RAG grounding (chat-with-docs)

```
user question (+ selected collections)
   ▼
hybrid search → top-k chunks (token-budgeted)
   ▼
prompt: system + "Use ONLY these sources; cite [n]." + chunks + question
   ▼
AI router → model streams answer with inline [n] citations
   ▼
response carries a sources[] array → UI renders clickable citations → page
```

Guardrails: if retrieval confidence is low, the model is instructed to say it
can't find it rather than hallucinate. Answers always expose their sources.

## Collections & workspaces

`collection` groups documents (e.g. "Legal", "Eng Docs"). Search scope can be a
single document, a collection, or the whole workspace. Qdrant payload filters +
Postgres `collection_id` enforce scope. RLS guarantees cross-tenant isolation.

## Re-indexing & versioning

Re-upload creates a new document version; old chunks are tombstoned then GC'd
from Qdrant after the new version reaches `ready` (zero-downtime swap).
