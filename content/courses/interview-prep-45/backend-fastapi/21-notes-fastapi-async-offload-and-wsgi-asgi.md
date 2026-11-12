---
kind: lesson
id_key: interview-prep-45/note-fastapi-async-offload-wsgi-asgi
course: interview-prep-45
section: backend-fastapi
section_title: "FastAPI"
section_position: 8
section_group: "Backend"
title: "Notes: Offloading Blocking Work, WSGI/ASGI Callables and Flask vs FastAPI"
position: 21
estimated_minutes: 20
source:
    - fastapi.md
    - interview-bank/04-django-drf-fastapi.md
---

The ASGI-and-async lesson already covers the event loop, `await`, `asyncio.gather` and the blocking-in-async trap. This note adds the pieces interviewers use as follow-ups: how to offload blocking work, why CPU-bound work is different, what the WSGI and ASGI callables actually look like, how to mix the two worlds, and the Flask vs FastAPI comparison.

## Offloading blocking calls and CPU-bound work

- `async def` route: runs directly on the event loop. Right for I/O only with async libraries (`asyncpg`, `httpx`, `motor`, `aioredis`, `aiofiles`).
- `def` route: FastAPI runs it in an external thread pool (via `run_in_executor`), so blocking code does not stall the loop.
- If you must call blocking code from inside `async def`, offload it with `run_in_threadpool()` (Starlette) or `asyncio.to_thread()`.
- Do not force everything to be async. For sync-only libraries, plain `def` is safer than mixing sync calls into `async def`.
- **CPU-bound work blocks the loop regardless of async or sync**, because there is no I/O wait to yield during. For heavy computation use multiprocessing or a task queue (Celery, RQ), not just async.

| | `async def` | `def` |
|---|---|---|
| Runs in | Main event loop | External thread pool |
| Blocks event loop? | Only if you call blocking code | No (offloaded) |
| Use when | I/O-bound with async libraries | Sync libraries (`psycopg2`, `requests`) |

```python
import asyncio
import time


def blocking_call():
    time.sleep(1)          # stands in for requests.get / a sync DB driver
    return "done"


async def handler():
    # offload to a worker thread so the event loop stays free
    return await asyncio.to_thread(blocking_call)


async def main():
    results = await asyncio.gather(handler(), handler(), handler())
    print(results)


start = time.perf_counter()
asyncio.run(main())
print(f"elapsed ~{time.perf_counter() - start:.1f}s")   # ~1s, not 3s
```

```knowledge-check
{ "questions": [
  { "id": "ip45-fa-offload-q1", "type": "mcq", "prompt": "An `async def` route must call a sync-only library (`requests`). Best fix?",
    "options": [
      {"id":"a","text":"Call it directly; async def makes it non-blocking"},
      {"id":"b","text":"Wrap it with asyncio.to_thread / run_in_threadpool, or make the route a plain def"},
      {"id":"c","text":"Add more middleware"},
      {"id":"d","text":"Use time.sleep to space the calls"}
    ], "correct": "b",
    "explanation": "A blocking call inside async def freezes the loop. Offload to a thread, or declare the route with def so FastAPI runs it in its threadpool." },
  { "id": "ip45-fa-offload-q2", "type": "mcq", "prompt": "A route does heavy image processing (pure CPU). Which is the right approach?",
    "options": [
      {"id":"a","text":"async def is enough because async makes everything concurrent"},
      {"id":"b","text":"Use multiprocessing or a task queue such as Celery or RQ"},
      {"id":"c","text":"Use asyncio.sleep(0) in a loop"},
      {"id":"d","text":"Switch to GZipMiddleware"}
    ], "correct": "b",
    "explanation": "CPU-bound work has no I/O wait to yield on, so it blocks the loop regardless. It needs another process." }
] }
```

## WSGI and ASGI: the actual callables

**WSGI** (PEP 3333) is the synchronous standard interface between Python web apps and servers. **ASGI** is its async successor, built for `async`/`await` and for more than request/response HTTP (WebSockets, HTTP/2, SSE).

| | WSGI | ASGI |
|---|---|---|
| Model | One request per thread/process, blocking I/O | Event loop, thousands of concurrent connections |
| Protocols | HTTP only | HTTP, HTTP/2, WebSockets, SSE |
| Servers | Gunicorn, uWSGI, mod_wsgi, Waitress | Uvicorn, Daphne, Hypercorn, Granian |
| Frameworks | Flask, Django (sync), Bottle, Pyramid | FastAPI, Starlette, Django (async), Quart, Sanic |
| Memory scaling | Linear with concurrent requests | Flat, one loop serves many connections |
| Pros | Mature, stable, huge ecosystem | High concurrency, long-lived connections |
| Cons | No WebSockets, blocks on slow I/O | Needs async libraries throughout, harder to debug |

```text
# WSGI callable
def app(environ, start_response):
    start_response('200 OK', [('Content-Type', 'text/plain')])
    return [b'Hello']

# ASGI callable
async def app(scope, receive, send):
    await send({'type': 'http.response.start', 'status': 200,
                'headers': [[b'content-type', b'text/plain']]})
    await send({'type': 'http.response.body', 'body': b'Hello'})
```

- `environ` (WSGI): CGI-style dict (`REQUEST_METHOD`, `PATH_INFO`, ...). `start_response` sets status and headers. The return value is an iterable of bytes.
- `scope` (ASGI): connection metadata (type, path, headers). `receive` and `send` are async functions for reading and writing events. `scope` also carries lifespan (startup/shutdown) events.

One-liner: "WSGI is the synchronous, HTTP-only standard for Python web apps, one thread per request. ASGI is its async successor: an event loop that handles thousands of connections and adds WebSocket and HTTP/2 support, at the cost of needing an async-compatible stack."

```knowledge-check
{ "questions": [
  { "id": "ip45-fa-callable-q1", "type": "mcq", "prompt": "Which signature is an ASGI application?",
    "options": [
      {"id":"a","text":"def app(environ, start_response)"},
      {"id":"b","text":"async def app(scope, receive, send)"},
      {"id":"c","text":"def app(request)"},
      {"id":"d","text":"async def app(environ)"}
    ], "correct": "b",
    "explanation": "ASGI apps are async callables taking scope, receive and send. The environ/start_response pair is WSGI." },
  { "id": "ip45-fa-callable-q2", "type": "mcq", "prompt": "Which protocol can plain WSGI not serve?",
    "options": [
      {"id":"a","text":"HTTP GET"},
      {"id":"b","text":"WebSockets"},
      {"id":"c","text":"POST with JSON"},
      {"id":"d","text":"Static files"}
    ], "correct": "b",
    "explanation": "WSGI models one request and one response. Long-lived bidirectional connections need ASGI." }
] }
```

## Mixing sync and async: adapters and the async-ORM trap

- ASGI can host WSGI apps through an adapter: `asgiref.wsgi.WsgiToAsgi`.
- Django 3.0+ supports both deployment modes. `sync_to_async` and `async_to_sync` (from `asgiref`) let you mix sync and async code inside an ASGI app.
- Full async benefit needs async DB drivers (`asyncpg`, `databases`, Motor). An async view that calls a sync ORM underneath still blocks.
- Decision: WSGI for traditional CRUD, existing sync codebases, or sync-only libraries. ASGI for WebSockets, streaming, high-concurrency I/O-bound workloads, or microservices.

```knowledge-check
{ "questions": [
  { "id": "ip45-fa-adapt-q1", "type": "mcq", "prompt": "A Django `async def` view calls the regular sync ORM directly. What is the effect?",
    "options": [
      {"id":"a","text":"Fully non-blocking, because the view is async"},
      {"id":"b","text":"It still blocks; you need async drivers or sync_to_async wrapping"},
      {"id":"c","text":"Django raises a syntax error"},
      {"id":"d","text":"Queries are cached automatically"}
    ], "correct": "b",
    "explanation": "Async at the view level does not make the sync ORM non-blocking. Use async drivers or wrap the sync call with sync_to_async." }
] }
```

## Flask vs FastAPI

| | Flask | FastAPI |
|---|---|---|
| Type | Synchronous (WSGI) | Asynchronous (ASGI) |
| Release | 2010 | 2018 |
| Performance | Moderate | High (one of the fastest Python frameworks) |
| Learning curve | Very easy | Easy if you know type hints |

Five key differences:

1. **Async**: Flask has no native async (needs workarounds). FastAPI is built on `asyncio`.
2. **Validation**: Flask needs Marshmallow or WTForms separately. FastAPI validates with Pydantic out of the box.
3. **Docs**: Flask has none by default (Flask-Swagger manually). FastAPI generates Swagger UI and ReDoc.
4. **Type hints**: optional and unused by Flask itself. Core to FastAPI, driving validation and docs.
5. **Use case**: Flask suits traditional web apps, simple REST APIs, monoliths. FastAPI suits high-performance APIs, ML model serving, microservices.

Performance vs Flask/Django (rapid-fire Q12): the gain comes from ASGI and async I/O (one loop serves many waiting requests) plus Starlette's lean core. It does not make CPU-bound code faster.

One-liner: "Flask is a lightweight synchronous framework good for simple web apps, while FastAPI is a modern async framework with built-in validation, type safety and auto documentation, making it better suited for high-performance APIs."

How the Flask request cycle compares to Django is in the Django lifecycle note.

```knowledge-check
{ "questions": [
  { "id": "ip45-fa-flask-q1", "type": "mcq", "prompt": "Why is FastAPI faster than Flask for typical API workloads?",
    "options": [
      {"id":"a","text":"It compiles Python to C"},
      {"id":"b","text":"ASGI plus async I/O lets one loop serve many waiting requests"},
      {"id":"c","text":"It skips validation"},
      {"id":"d","text":"It makes CPU-bound code faster"}
    ], "correct": "b",
    "explanation": "The advantage is concurrency during I/O waits. CPU-bound code gains nothing." },
  { "id": "ip45-fa-flask-q2", "type": "mcq", "prompt": "Which is built into FastAPI but needs an extra library in Flask?",
    "options": [
      {"id":"a","text":"Request validation from type hints (Pydantic) and automatic Swagger docs"},
      {"id":"b","text":"Routing"},
      {"id":"c","text":"Returning JSON"},
      {"id":"d","text":"Running on port 8000"}
    ], "correct": "a",
    "explanation": "Flask relies on Marshmallow or WTForms for validation and extensions for docs." }
] }
```

## Key takeaways

- Blocking call in `async def`: offload with `asyncio.to_thread` / `run_in_threadpool`, or use plain `def`.
- CPU-bound work blocks the loop regardless; use processes or a task queue.
- WSGI = `(environ, start_response)`, ASGI = `async (scope, receive, send)`; adapters exist (`WsgiToAsgi`, `sync_to_async`, `async_to_sync`).
- An async view over a sync ORM still blocks.
- FastAPI beats Flask on concurrency, built-in validation and docs, not on raw CPU speed.

```knowledge-check
{ "questions": [
  { "id": "ip45-fa-takeaway-q1", "type": "mcq", "prompt": "Which adapter lets an ASGI server host a WSGI app?",
    "options": [
      {"id":"a","text":"asgiref.wsgi.WsgiToAsgi"},
      {"id":"b","text":"GZipMiddleware"},
      {"id":"c","text":"BackgroundTasks"},
      {"id":"d","text":"TestClient"}
    ], "correct": "a",
    "explanation": "WsgiToAsgi wraps a WSGI callable so an ASGI server can run it." }
] }
```
