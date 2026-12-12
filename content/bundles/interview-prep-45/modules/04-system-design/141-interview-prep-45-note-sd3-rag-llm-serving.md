---
kind: lesson
stable_key: interview-prep-45/note-sd3-rag-llm-serving
course: interview-prep-45
section: system-design
section_title: Case Studies
section_position: 4
section_group: System Design
title: 'Notes: Design a Production RAG System and LLM Serving'
position: 141
estimated_minutes: 30
source:
  - knowledge/System Design/Rough/roadmap-mental-models.md
  - knowledge/System Design/Rough/roadmap-implementation.md
---

AI-backed features now show up in backend design rounds: "design a support chatbot over our documents" or "how would you serve an LLM to our users". None of the existing case studies cover them. This note designs a retrieval-augmented generation (RAG) system end to end and then covers the serving-side numbers (KV cache, batching, quantisation) an interviewer may push on. It builds on the hybrid search and re-ranking section of "Notes: Mental Models the Foundations Leave Out" and the queue and caching foundations; read that section first if BM25 and reciprocal rank fusion are new.

## Requirements

Prompt: a customer-support chatbot that answers questions from a company's 10 million help-centre and internal documents.

**Functional**
- Answer a question in natural language, grounded in the documents, with citations.
- Stream the answer as it is generated.
- Keep answers current: document edits and deletions show up within minutes.
- A user only ever sees content they are allowed to see (per-tenant and per-role access).

**Non-functional**
- Time to first token (TTFT) p99 under 2 seconds.
- Answers must be faithful to the sources; "I don't know" beats a confident wrong answer.
- Cost per answer tracked and bounded.

## Estimates

```text
Documents            : 10M, ~5 chunks each of ~500 tokens  -> ~50M chunks
Embedding size       : 768 dims x 4 bytes (float32) = ~3 KB per chunk
Raw vectors          : 50M x 3 KB ≈ 150 GB  (+ HNSW graph overhead, often 1.5-2x)
With product quantisation to ~96 bytes/vector : ≈ 5 GB  (fits in RAM on one node)
Traffic              : 1M questions/day ≈ 12 QPS avg, ~50 QPS peak
Tokens per answer    : ~3,000 prompt (question + 6-8 chunks) + ~300 output

TTFT latency budget (p99 < 2 s):
  embed query              ~20 ms
  hybrid retrieval         ~50 ms
  cross-encoder re-rank    ~150 ms  (top 50 candidates)
  LLM prefill to 1st token ~500-1000 ms
  network + gateway        ~100 ms
```

The QPS is small; the design is shaped by latency per step, retrieval quality, freshness and access control, not by raw throughput.

## API

```text
POST /v1/chat
  { "conversation_id": "...", "message": "How do I rotate my API key?" }
  -> text/event-stream (SSE):
     event: token    data: {"text": "To rotate"}
     ...
     event: citations data: [{"doc_id": "kb-381", "title": "...", "chunk": 4}]
     event: done     data: {"usage": {"prompt_tokens": 3120, "output_tokens": 288}}

POST /v1/feedback  { "message_id": "...", "helpful": false, "reason": "wrong" }
```

SSE fits because the stream is one-way, server to client, and works over ordinary HTTP through proxies and load balancers.

## Data model

| Store | Contents | Notes |
|---|---|---|
| Document store (Postgres / object storage) | doc id, tenant id, ACL, version, raw text | Source of truth |
| Chunk table | chunk id, doc id, doc version, text, position, parent section id | Lets you rebuild the vector index and show citations |
| Vector index | chunk id → embedding, plus filterable metadata (tenant id, ACL groups, doc version) | HNSW or IVF-PQ |
| Lexical index | inverted index over chunk text (BM25) | Exact terms: error codes, product names |
| Conversation store | messages, retrieved chunk ids, model, token usage, feedback | Debugging, evaluation, cost |

## High-level design

```text
INGESTION (async)
 Doc change event ─► Queue ─► Parser ─► Chunker ─► Embedder ─► Vector index
   (CDC / webhook)                           └──────────────► BM25 index
                                                             (both tagged with
                                                              tenant, ACL, version)

QUERY (sync, streaming)
 Client ─► API ─► Auth (tenant, groups)
               ─► Query rewrite (use chat history to make the question standalone)
               ─► Hybrid retrieval: BM25 top 50 + vector top 50, ACL filter applied
               ─► RRF merge ─► cross-encoder re-rank ─► top 6-8 chunks
               ─► Prompt builder (system prompt + chunks + question)
               ─► LLM gateway ─► model ─► SSE tokens back to client
               ─► Log: chunks used, tokens, latency, feedback
```

## Deep dives

### 1. Chunking

Chunk quality decides retrieval quality more than the choice of vector database.

| Strategy | How | Good for | Weakness |
|---|---|---|---|
| Fixed size with overlap | e.g. 500 tokens, 50-token overlap | Simple, predictable | Splits mid-sentence or mid-table |
| Recursive | Split on headings, then paragraphs, then sentences until under the limit | Structured docs (help centres, markdown) | Needs clean structure |
| Semantic | Split where embedding similarity between adjacent sentences drops | Long unstructured text | Slower ingestion, variable sizes |
| Parent-child | Retrieve small chunks for precision, send their larger parent section to the LLM | Answers that need surrounding context | More storage, more prompt tokens |

Prepend the document title and section heading to each chunk before embedding. A chunk that says only "Click Rotate, then confirm" is unfindable without its heading "Rotating API keys".

### 2. Vector indexes: picking an ANN algorithm

Exact nearest-neighbour search compares the query with all 50M vectors, which is too slow. Approximate nearest neighbour (ANN) indexes trade a little recall for speed.

| Index | Idea | Strength | Cost |
|---|---|---|---|
| HNSW | Layered graph; greedy walk from coarse to fine layers | High recall, low latency, supports inserts | Memory heavy (vectors + graph in RAM) |
| IVF | Cluster vectors; search only the `nprobe` nearest clusters | Less memory, fast build | Recall drops if `nprobe` is small; needs retraining as data drifts |
| IVF-PQ | IVF plus product quantisation (compress each vector to tens of bytes) | Fits billions of vectors in memory | Lower accuracy; usually re-rank with full vectors |

At 50M chunks, HNSW on one large node or a small sharded cluster is a sound default; move to IVF-PQ when memory cost dominates. `pgvector` is reasonable up to a few million vectors when you want one database.

### 3. Access control is a retrieval problem

The most common serious bug in RAG systems: retrieving top-k across all tenants and filtering afterwards. That either leaks another tenant's text into the prompt or returns zero results after filtering.

- Store tenant id and ACL groups as metadata on every chunk, and apply them as a **pre-filter inside the index query**, not after it.
- For large tenants, a separate index or partition per tenant makes isolation structural.
- Never rely on the prompt ("don't reveal other customers' data"); the model cannot leak text it was never given.

### 4. Freshness, updates and deletes

- A document edit produces a change event; the ingestion worker re-chunks, re-embeds and upserts with the new version, then deletes chunks of the old version.
- Deletes must propagate to both indexes and any answer cache, which is also a compliance requirement (right to erasure).
- Changing the embedding model invalidates every vector, since vectors from two models are not comparable. Build a new index in the background and switch with an alias, as with search reindexing.

### 5. The LLM gateway

A thin internal service between the application and model providers:

- **Routing and tiering:** a small, cheap model for query rewriting and classification; the large model only for the final answer.
- **Fallback:** on provider errors or timeouts, retry once, then fail over to another model or region.
- **Rate limits and budgets** per tenant (tokens per minute, spend per month).
- **Caching:** provider-side prompt (prefix) caching for the long, unchanging system prompt cuts cost and prefill latency; an exact-match response cache for repeated FAQ questions, keyed by tenant + normalised question + document versions.
- **Observability:** tokens, cost, TTFT, total latency, and error rate per model and per tenant.

### 6. Guardrails and evaluation

- **Input:** detect and mask PII before logging; treat retrieved document text as data, since a document can contain instructions that try to hijack the model (indirect prompt injection).
- **Output:** require citations; if retrieval confidence is low (top re-rank score under a threshold), answer "I couldn't find this in the documentation" instead of guessing.
- **Offline evaluation:** a golden set of questions with known answers and source documents, scored on retrieval recall (was the right chunk in the top k?), **faithfulness** (is every claim supported by the retrieved text?) and **answer relevance**. Run it on every change to chunking, embeddings, prompts or models.
- **Online:** thumbs up/down, escalation-to-human rate, and sampled human review.

## Serving your own model: the numbers that matter

If the interviewer asks you to host an open model instead of calling a provider API, these are the facts that drive the design.

**Two phases with different bottlenecks.** *Prefill* processes the whole prompt in parallel and is compute-bound; it determines TTFT. *Decode* produces one token at a time and is memory-bandwidth-bound; it determines tokens per second after the first.

**Model weights.** Memory ≈ parameters × bytes per parameter.

```text
70B params x 2 bytes (FP16/BF16) = 140 GB  -> at least 2 x 80 GB GPUs (tensor parallel)
70B params x 1 byte  (INT8)      =  70 GB  -> fits one 80 GB GPU, little room for cache
70B params x 0.5 byte (INT4)     =  35 GB  -> one GPU, room for KV cache; some quality loss
```

**KV cache.** For each token in each active sequence the model keeps attention keys and values:

```python
def kv_cache_bytes_per_token(layers: int, kv_heads: int, head_dim: int,
                             bytes_per_value: int = 2) -> int:
    # x2 because both a key and a value are stored per layer
    return 2 * layers * kv_heads * head_dim * bytes_per_value

# A 70B-class model with grouped-query attention: 80 layers, 8 KV heads, head_dim 128
per_token = kv_cache_bytes_per_token(80, 8, 128)   # 327,680 bytes ≈ 320 KB
per_4k_sequence = per_token * 4096                  # ≈ 1.3 GB per concurrent request
```

So GPU memory left after the weights, not compute, caps how many requests run at once. That is why long contexts are expensive.

**Batching.** Static batching waits for every request in a batch to finish, so short answers sit idle behind long ones. **Continuous batching** (as in vLLM or TGI) adds new requests to the running batch at every decode step, which raises throughput several-fold. **PagedAttention** stores the KV cache in fixed-size blocks like virtual-memory pages, eliminating the fragmentation of reserving a maximum-length buffer per request.

**Autoscaling.** Scale on queue depth or KV-cache utilisation, not CPU. GPU nodes take minutes to start and load weights, so keep warm capacity for peaks.

```knowledge-check
{ "questions": [
    { "id": "ip45-note-sd3-rag-q1", "type": "mcq",
      "prompt": "A multi-tenant RAG system retrieves the top 10 chunks across all tenants, then removes chunks the user may not see. What is wrong?",
      "options": [
        {"id":"a","text":"Nothing, post-filtering is the standard approach"},
        {"id":"b","text":"It can return zero usable chunks after filtering, and any bug in the filter leaks another tenant's text into the prompt; filter inside the index query instead"},
        {"id":"c","text":"Filtering makes embeddings inaccurate"},
        {"id":"d","text":"It only matters for BM25, not vector search"}
      ], "correct": "b",
      "explanation": "Access control belongs in retrieval as a metadata pre-filter, or as separate per-tenant indexes. The model cannot leak text it was never given." },
    { "id": "ip45-note-sd3-rag-q2", "type": "mcq",
      "prompt": "The team switches to a new embedding model. What must happen to the existing vector index?",
      "options": [
        {"id":"a","text":"Nothing; vectors from different models are compatible"},
        {"id":"b","text":"Only new documents need the new model"},
        {"id":"c","text":"Re-embed every chunk into a new index and switch over atomically, because vectors from different models live in different spaces"},
        {"id":"d","text":"Normalise the old vectors to unit length"}
      ], "correct": "c",
      "explanation": "Similarity between a query embedded by model B and documents embedded by model A is meaningless. Rebuild in the background, then flip an alias." },
    { "id": "ip45-note-sd3-rag-q3", "type": "mcq",
      "prompt": "A self-hosted LLM has plenty of GPU compute left but cannot accept more concurrent requests. What is the most likely limit?",
      "options": [
        {"id":"a","text":"Disk throughput"},
        {"id":"b","text":"GPU memory for the KV cache, which grows with every token of every active sequence"},
        {"id":"c","text":"The number of CPU cores"},
        {"id":"d","text":"The tokenizer vocabulary size"}
      ], "correct": "b",
      "explanation": "After the weights are loaded, the remaining GPU memory holds KV cache. At hundreds of KB per token, a few long sequences fill it." },
    { "id": "ip45-note-sd3-rag-q4", "type": "mcq",
      "prompt": "Which phase of LLM inference mostly determines time to first token?",
      "options": [
        {"id":"a","text":"Prefill, processing the whole prompt"},
        {"id":"b","text":"Decode, generating output tokens one by one"},
        {"id":"c","text":"Detokenisation"},
        {"id":"d","text":"Loading the model weights per request"}
      ], "correct": "a",
      "explanation": "The first token can only appear after the full prompt has been processed. Long prompts and no prefix caching mean slow TTFT." }
] }
```

## Trade-offs and follow-up questions

| Decision | Choice | Alternative | Why |
|---|---|---|---|
| Grounding | RAG | Fine-tuning on the docs | RAG updates in minutes, cites sources, respects ACLs; fine-tuning teaches style and format, not fresh facts |
| Retrieval | Hybrid + re-rank | Vector only | Exact identifiers and error codes need lexical match |
| Transport | SSE streaming | Wait for full answer | Perceived latency is TTFT, not total time |
| Hosting | Provider API first | Self-hosted model | Self-hosting pays off only at high, steady volume or strict data-residency needs |
| Index | HNSW | IVF-PQ | Best recall at this size; revisit when memory cost dominates |

**Likely follow-ups**
- *"Answers are confidently wrong. How do you debug?"* Check retrieval first using the logged chunk ids: was the right chunk retrieved? If not, fix chunking, query rewriting or hybrid weights. If it was, fix the prompt or require citations and an abstain threshold.
- *"Costs doubled. What do you do?"* Per-tenant token dashboards, cache the static system prompt, route easy questions to a smaller model, cut the number of chunks sent, cap output length.
- *"How do you handle a 200-page PDF that changes daily?"* Chunk-level diffing: hash each chunk and re-embed only the chunks whose hash changed.
- *"When would you fine-tune?"* For a consistent output format, tone, or domain vocabulary the base model handles poorly, usually together with RAG, not instead of it.
