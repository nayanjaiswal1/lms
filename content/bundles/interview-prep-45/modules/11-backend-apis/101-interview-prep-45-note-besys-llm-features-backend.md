---
kind: lesson
stable_key: interview-prep-45/note-besys-llm-features-backend
course: interview-prep-45
section: backend-apis
section_title: APIs, Security & Deployment
section_position: 11
section_group: Backend
title: 'Notes: Building LLM Features into a Python Backend'
position: 101
estimated_minutes: 30
source:
  - learning/interview-prep-60days/day33-ai-powered-features.md
---

"Notes: Design a Production RAG System and LLM Serving" (Case Studies) works at the architecture level: chunking, approximate nearest neighbour (ANN) indexes, access control, the LLM gateway and serving numbers. This note is the code-level companion for a FastAPI or Django backend. It covers choosing between a direct call, a background job and streaming; a correct server-sent events (SSE) endpoint; which provider errors to retry, and how to retry them; token budgets; response caching; structured output; the tool-calling loop; prompt versioning; and the pgvector queries behind a document Q&A feature. The examples use the OpenAI Python SDK (v1 and later). Other providers' SDKs follow the same shapes.

## Three ways to call a model

| Pattern | Flow | Use when |
|---|---|---|
| Direct call | Handler awaits the full completion, then responds | Short outputs on internal tools, or calls already inside a background job |
| Background job | Handler enqueues the job and returns `202` with a job ID. The client polls `GET /jobs/{id}` or receives a webhook | Long or batch work: summarise a 200-page PDF, classify 10,000 tickets |
| Streaming | Handler forwards tokens as they are generated, over SSE | Chat and any user-facing text the user reads as it appears |

Whichever you pick, **never make a blocking SDK call inside an async handler.** A synchronous `OpenAI()` call inside `async def` blocks the event loop for the 2 to 30 seconds the model takes, and every other request on that worker waits too. Use `AsyncOpenAI` with `await` in async code. In sync Django views, use the sync client, and remember that each in-flight call holds a whole worker for its full duration.

## A streaming endpoint that survives real traffic

```python
import json
from fastapi import FastAPI, Request
from fastapi.responses import StreamingResponse
from openai import AsyncOpenAI
from pydantic import BaseModel

app = FastAPI()
client = AsyncOpenAI(timeout=60, max_retries=0)    # retries are handled explicitly; see below

class ChatIn(BaseModel):
    message: str

@app.post("/api/chat")
async def chat(body: ChatIn, request: Request):
    async def events():
        stream = await client.chat.completions.create(
            model="gpt-4o-mini",
            messages=[{"role": "system", "content": SYSTEM_PROMPT},
                      {"role": "user", "content": body.message}],
            stream=True,
            stream_options={"include_usage": True},   # final chunk carries token counts
            max_tokens=800,
        )
        try:
            async for chunk in stream:
                if await request.is_disconnected():
                    break                              # stop paying for tokens nobody will read
                if chunk.usage:
                    record_usage(chunk.usage)          # last chunk: choices is empty
                if chunk.choices and chunk.choices[0].delta.content:
                    yield f"data: {json.dumps({'t': chunk.choices[0].delta.content})}\n\n"
            yield "event: done\ndata: {}\n\n"
        finally:
            await stream.close()                       # release the upstream HTTP connection

    return StreamingResponse(
        events(),
        media_type="text/event-stream",
        headers={"Cache-Control": "no-cache", "X-Accel-Buffering": "no"},
    )
```

What each detail prevents:

- **JSON-encode every token.** An SSE event ends at a blank line, and a field ends at a newline. A raw token that contains `\n` would break the framing and corrupt the text on the client.
- **`X-Accel-Buffering: no`** stops nginx from buffering the response. Without it, users see nothing for 20 seconds and then the whole answer at once. Check the same setting on any other proxy or CDN in front of the app.
- **Stop on disconnect.** Without the check, the server keeps streaming and paying for tokens after the user closes the tab.
- **`include_usage`** reports token counts at the end of the stream, which is needed for cost tracking. The last chunk has an empty `choices` list, so guard the index.
- **Browser side:** `EventSource` only supports `GET` and cannot send an `Authorization` header. For a `POST` with a JSON body, read the stream with `fetch()` and `response.body.getReader()`, and parse the `data:` lines yourself.

## Which errors to retry

| Error (SDK v1 class) | HTTP | Retry? | Action |
|---|---|---|---|
| `RateLimitError` | 429 | Usually | Back off with jitter. **But** a 429 with code `insufficient_quota` means billing ran out, and retrying cannot fix it, so alert instead |
| `APITimeoutError`, `APIConnectionError` | n/a | Yes | Back off. Keep the per-attempt timeout well under the request's overall budget |
| `InternalServerError` | 5xx | Yes, a few times | Then fall back to another model or region, or degrade gracefully |
| `BadRequestError` | 400 | No | Prompt too long, invalid parameters or rejected content. Fix the input |
| `AuthenticationError`, `PermissionDeniedError` | 401, 403 | No | Bad key or no access. Page someone |

```python
import openai
from tenacity import (retry, retry_if_exception, stop_after_attempt,
                      wait_random_exponential)

def _retryable(exc: BaseException) -> bool:
    if isinstance(exc, openai.RateLimitError):
        return getattr(exc, "code", None) != "insufficient_quota"
    return isinstance(exc, (openai.APITimeoutError, openai.APIConnectionError,
                            openai.InternalServerError))

@retry(retry=retry_if_exception(_retryable),
       wait=wait_random_exponential(min=1, max=30),   # exponential backoff with full jitter
       stop=stop_after_attempt(4),
       reraise=True)
async def complete(messages: list[dict], model: str = "gpt-4o-mini") -> str:
    resp = await client.chat.completions.create(model=model, messages=messages, max_tokens=800)
    return resp.choices[0].message.content
```

**Gotcha: retries multiply.** The SDK already retries twice by default (`max_retries=2`). Each SDK call is therefore up to 3 attempts. If you wrap it in four tenacity attempts inside a Celery task that runs up to three times, one user action can turn into 3 × 4 × 3 = 36 calls during an outage. Choose **one** retry layer (that is why the client above sets `max_retries=0`), and put a circuit breaker around the provider so that during a real outage requests fail fast or go straight to the fallback model.

When logging failures, record the model, token counts, latency, error class and a **hash** of the prompt, not the prompt itself, since prompts often contain user data.

## Token budgets and cost controls

```python
import tiktoken

enc = tiktoken.get_encoding("o200k_base")   # tokenizer used by the GPT-4o family

def fits(system: str, context_chunks: list[str], question: str, budget: int = 6000) -> list[str]:
    """Drop the lowest-ranked chunks until the prompt fits the budget."""
    fixed = len(enc.encode(system)) + len(enc.encode(question)) + 50   # ~overhead for message framing
    kept, used = [], fixed
    for chunk in context_chunks:            # assumed sorted best-first
        n = len(enc.encode(chunk))
        if used + n > budget:
            break
        kept.append(chunk)
        used += n
    return kept
```

The cost levers, from largest effect to smallest:

1. **Model tiering.** A small model handles classification, extraction, routing and short summaries. Send only the hard reasoning to the large model. Price gaps between tiers are often 10x or more.
2. **Send less context.** Retrieve the few relevant chunks (RAG) instead of the whole document.
3. **Cap the output** with `max_tokens` on every call, so a runaway answer cannot produce a surprise bill.
4. **Cache.** Providers apply prefix (prompt) caching automatically to long, repeated prompt prefixes, which makes cached input tokens cheaper and faster. Put the stable parts first (system prompt, tool definitions, few-shot examples) and the variable parts last, otherwise the prefix never matches. For your own response cache, see below.
5. **Batch APIs** run large offline jobs at a substantial discount (about half price at the time of writing), with results returned within hours instead of seconds.
6. **Measure:** tokens and cost per request, per user, per tenant and per feature. Alert on spikes, and enforce per-user quotas the same way as API rate limits.

## Caching responses safely

Cache a response only when the same input should produce the same output. Classification, extraction and FAQ answers qualify. Creative or personalised chat does not. The key must include everything that affects the output:

```python
import hashlib, json

def cache_key(model: str, prompt_version: str, messages: list[dict], params: dict, tenant_id: str) -> str:
    payload = json.dumps({"m": model, "pv": prompt_version, "msg": messages, "p": params},
                         sort_keys=True, ensure_ascii=False)
    return f"llm:{tenant_id}:{hashlib.sha256(payload.encode()).hexdigest()}"
```

Include the tenant (so one tenant's answer is never served to another), the prompt version (so a prompt change invalidates old answers) and sampling parameters. For RAG answers, also include the versions of the source documents, or give the entries a short TTL.

## Structured output and tool calling

When code consumes the answer, do not parse free text with regular expressions. Ask for **structured output** that matches a JSON Schema, then validate it anyway:

```python
from pydantic import BaseModel, ValidationError

class Triage(BaseModel):
    category: str
    priority: int          # 1..4
    summary: str

resp = await client.chat.completions.create(
    model="gpt-4o-mini",
    temperature=0,
    messages=[{"role": "system", "content": "Classify the support ticket."},
              {"role": "user", "content": ticket_text}],
    response_format={"type": "json_schema",
                     "json_schema": {"name": "triage", "strict": True,
                                     "schema": {**Triage.model_json_schema(),
                                                "additionalProperties": False}}},
)
try:
    triage = Triage.model_validate_json(resp.choices[0].message.content)
except ValidationError:
    triage = None          # refusal or truncated output: fall back, do not crash
```

**Tool (function) calling** lets the model ask your code to run a function. The model never executes anything itself. It returns the name of a tool and JSON arguments, your code runs the tool, and you send the result back. The loop:

```python
TOOLS = [{"type": "function", "function": {
    "name": "get_order_status",
    "description": "Look up the status of one of the current user's orders.",
    "parameters": {"type": "object",
                   "properties": {"order_id": {"type": "string"}},
                   "required": ["order_id"], "additionalProperties": False}}}]

async def answer(user, messages: list[dict], max_steps: int = 5) -> str:
    for _ in range(max_steps):                      # bound the loop: models can call tools forever
        resp = await client.chat.completions.create(model="gpt-4o-mini", messages=messages, tools=TOOLS)
        msg = resp.choices[0].message
        if not msg.tool_calls:
            return msg.content
        messages.append(msg.model_dump(exclude_none=True))
        for call in msg.tool_calls:
            args = json.loads(call.function.arguments)
            result = await run_tool(call.function.name, args, user=user)   # authorizes as *this* user
            messages.append({"role": "tool", "tool_call_id": call.id, "content": json.dumps(result)})
    return "Sorry, I could not complete that request."
```

Treat the model's tool arguments as **untrusted input**. A document or message the model has read can contain instructions planted by an attacker (prompt injection), and the model may follow them. So:

- Validate the arguments against the schema.
- Run every tool with the end user's permissions, never with an admin service account. `get_order_status` must check that the order belongs to `user`.
- Require explicit user confirmation before tools that change anything (refunds, emails, deletes).

## Prompts are code: version and evaluate them

A small wording change can quietly degrade answers. Store prompts as versioned artifacts, in the repository or in a table such as `prompts(name, version, template, created_at)`. Log the version with every call. Keep an **offline evaluation set** of 50 to 200 real inputs with expected outputs or grading rubrics, and run it in CI on every prompt or model change, the same way you run unit tests. Ship changes behind a flag to a slice of traffic, and compare quality signals (thumbs up/down, escalation rate) before rolling out to everyone.

## The pgvector side of document Q&A

```sql
CREATE EXTENSION IF NOT EXISTS vector;

CREATE TABLE document_chunks (
    id          bigserial PRIMARY KEY,
    tenant_id   bigint  NOT NULL,
    document_id bigint  NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
    chunk_index int     NOT NULL,
    page        int,
    content     text    NOT NULL,
    embedding   vector(1536) NOT NULL          -- must match the embedding model's dimension
);

CREATE INDEX ON document_chunks USING hnsw (embedding vector_cosine_ops);
CREATE INDEX ON document_chunks (tenant_id, document_id);
```

```sql
-- $1 = question embedding, $2 = tenant, $3 = document ids the user may read
SELECT id, document_id, page, content,
       1 - (embedding <=> $1) AS similarity          -- <=> is cosine DISTANCE
FROM document_chunks
WHERE tenant_id = $2 AND document_id = ANY($3)
ORDER BY embedding <=> $1
LIMIT 5;
```

Gotchas:

- **Filters and ANN indexes interact.** The HNSW index returns the nearest candidates first (about 40 by default, set by `hnsw.ef_search`), and the `WHERE` clause is applied afterwards. With a selective filter, such as one small document among millions of chunks, you can get fewer than 5 rows or even none. Fixes: pgvector 0.8 and later can keep scanning until enough rows pass the filter (`SET hnsw.iterative_scan = relaxed_order`), or you can partition by tenant, or skip the ANN index for small filtered sets, where an exact scan of a few thousand rows is fast anyway.
- **Use a similarity floor.** If the best match is below a tuned threshold, answer "I could not find this in your documents" instead of letting the model guess.
- **Return citations** (document, page, chunk) with the answer, so users can check it.
- **Ingestion is a background job.** Return `202`, then parse, chunk and embed (embedding APIs accept many inputs per request, so batch them), and set the document's status to `ready`. Re-embed everything when you change embedding models, because vectors from different models cannot be compared.
- `ivfflat` indexes need data present before they are built (the cluster centres come from existing rows) and need periodic rebuilding as the data shifts. HNSW can be built on an empty table and handles inserts, which is why it is the usual default.

<details>
<summary>"The LLM provider is down. What does your feature do?"</summary>

Retryable errors get one bounded retry layer with jittered backoff. A circuit breaker opens after a burst of failures, so later requests do not wait for timeouts. While it is open, the feature routes to a fallback model or provider if one is configured, otherwise it serves a cached answer where one is valid, otherwise it degrades gracefully: "AI summary unavailable, here is the original document" rather than a 500. Background jobs stay in the queue and drain once the breaker closes. All of this is visible on a dashboard of error rate and latency per model.
</details>

```knowledge-check
{ "questions": [
    { "id": "ip45-besys-llm-q1", "type": "mcq", "prompt": "Users see a streamed answer appear all at once after 20 seconds, but only in production behind nginx. What is the likely fix?",
      "options": [
        {"id":"a","text":"Disable proxy buffering for the stream, e.g. send the X-Accel-Buffering: no header"},
        {"id":"b","text":"Switch to a larger model"},
        {"id":"c","text":"Increase max_tokens"},
        {"id":"d","text":"Return application/json instead of text/event-stream"}],
      "correct": "a",
      "explanation": "nginx buffers upstream responses by default, so the tokens reach the client only when the buffer flushes at the end." },
    { "id": "ip45-besys-llm-q2", "type": "mcq", "prompt": "Which provider error should NOT be retried?",
      "options": [
        {"id":"a","text":"A 400 BadRequestError because the prompt exceeds the context window"},
        {"id":"b","text":"An APITimeoutError"},
        {"id":"c","text":"A 503 from the provider"},
        {"id":"d","text":"A 429 rate limit with a Retry-After header"}],
      "correct": "a",
      "explanation": "The same oversized input fails the same way every time. Trim the context instead." },
    { "id": "ip45-besys-llm-q3", "type": "mcq", "prompt": "A support bot can call a refund tool. What is the most important safeguard?",
      "options": [
        {"id":"a","text":"Run the tool with the end user's permissions, validate its arguments, and require confirmation for side effects"},
        {"id":"b","text":"Tell the model in the system prompt never to misuse tools"},
        {"id":"c","text":"Use temperature 0"},
        {"id":"d","text":"Hide the tool's name"}],
      "correct": "a",
      "explanation": "Prompt injection can steer the model. Only checks in your own code, outside the model, are reliable." }
] }
```

## Key takeaways

- Use async clients in async handlers. Long work goes to a background job (`202` plus a job ID). User-facing text streams over SSE.
- For SSE: JSON-encode tokens, disable proxy buffering, stop when the client disconnects, and close the upstream stream.
- Retry only transient errors, in exactly one layer, with jittered backoff. Put a circuit breaker and a fallback around the provider. `insufficient_quota` is not transient.
- Control cost with model tiering, smaller context, `max_tokens`, stable prompt prefixes for provider caching, batch APIs, and per-tenant metering.
- Cache keys include tenant, model, prompt version and parameters.
- Use structured output with validation. Tool calls are a bounded loop, and their arguments are untrusted input.
- With pgvector: cosine distance `<=>`, an HNSW index, awareness that filters apply after the ANN search, a similarity floor, and citations.
