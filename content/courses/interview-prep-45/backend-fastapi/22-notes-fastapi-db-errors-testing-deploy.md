---
kind: lesson
id_key: interview-prep-45/note-fastapi-db-errors-testing-deploy
course: interview-prep-45
section: backend-fastapi
section_title: "FastAPI"
section_position: 8
section_group: "Backend"
title: "Notes: FastAPI Database, Testing, Practical Gotchas and Deployment"
position: 22
estimated_minutes: 25
source:
    - fastapi.md
---

Follow-up territory once you have the basics: how FastAPI talks to a database without N+1 and pool exhaustion, the error-handling and testing details, the practical gotchas (CORS, streaming, rate limiting, pagination) and how it runs in production. The `yield` session dependency, `dependency_overrides` basics, `RequestValidationError` handlers, and WebSockets are covered in the dependency-injection, API error-handling, testing and WebSocket lessons; this note only adds what those leave out.

## Database integration: async SQLAlchemy, N+1 and pooling

- Typical stack: SQLAlchemy (sync, or async via `asyncpg` plus `SQLAlchemy[asyncio]`), or an ORM such as Tortoise or SQLModel. Alembic handles migrations.
- Session per request via a `yield` dependency, so the session closes even when the route raises.
- **N+1 query problem**: one query for the parent rows, then one more per row to load a relationship. Avoid it with eager loading: `selectinload` (a second `IN (...)` query, good for collections) or `joinedload` (one JOIN, good for single related rows).
- In async SQLAlchemy lazy loading is worse than slow: touching an unloaded relationship outside an awaited call raises, so eager loading is mandatory, not an optimisation.
- **Connection pooling** matters under concurrent load: each request borrowing a fresh connection exhausts the database. Tune pool size against DB limits and the number of worker processes (each worker has its own pool).

```text
from sqlalchemy import select
from sqlalchemy.orm import selectinload

@app.get("/authors")
async def authors(db: AsyncSession = Depends(get_db)):
    stmt = select(Author).options(selectinload(Author.books))   # 2 queries total, not N+1
    result = await db.execute(stmt)
    return result.scalars().all()
```

```knowledge-check
{ "questions": [
  { "id": "ip45-fa-db-q1", "type": "mcq", "prompt": "Listing 100 authors and then reading `author.books` for each fires 101 queries. What is this and what fixes it?",
    "options": [
      {"id":"a","text":"Connection leak; increase the pool size"},
      {"id":"b","text":"N+1; eager load with selectinload or joinedload"},
      {"id":"c","text":"Deadlock; add a lock"},
      {"id":"d","text":"Cache stampede; add a TTL"}
    ], "correct": "b",
    "explanation": "One query for parents plus one per child is N+1. selectinload (IN query) or joinedload (JOIN) load the relation up front." },
  { "id": "ip45-fa-db-q2", "type": "mcq", "prompt": "You run 4 Uvicorn workers, each with a pool of 20 connections. How many connections can the app open to the DB at most?",
    "options": [
      {"id":"a","text":"20, the pool is shared"},
      {"id":"b","text":"80, each worker process has its own pool"},
      {"id":"c","text":"4"},
      {"id":"d","text":"Unlimited"}
    ], "correct": "b",
    "explanation": "Pools are per process. Size pools against the database connection limit multiplied by the worker count." }
] }
```

## Error handling: the parts that are easy to forget

- `HTTPException(status_code, detail)` is the standard way to return an error.
- `@app.exception_handler(CustomException)` centralises formatting instead of scattering `try/except` in routes.
- Pydantic 422s are automatic; override with a `RequestValidationError` handler for custom formatting (covered in the API error-handling lesson).
- Add a **global handler for unhandled exceptions (500s)**: log the traceback server-side and return a safe generic message. Never leak stack traces to clients in production.

```knowledge-check
{ "questions": [
  { "id": "ip45-fa-err-q1", "type": "mcq", "prompt": "What should the global 500 handler send to the client?",
    "options": [
      {"id":"a","text":"The full stack trace to help debugging"},
      {"id":"b","text":"A generic message; the details are logged server-side"},
      {"id":"c","text":"Nothing, close the connection"},
      {"id":"d","text":"The SQL that failed"}
    ], "correct": "b",
    "explanation": "Tracebacks leak internals. Log them, respond with a safe generic body." }
] }
```

## Testing without a real server or database

- `TestClient` (from `starlette.testclient`, built on `httpx`) calls routes without running a live server.
- `app.dependency_overrides[get_db] = get_test_db` swaps the real DB for a test DB or fake cleanly. Clear the dict after the test.
- For `async` routes use `httpx.AsyncClient` with `ASGITransport` and `pytest-asyncio`.

```text
def override_get_db():
    return FakeDB()

app.dependency_overrides[get_db] = override_get_db
client = TestClient(app)
assert client.get("/users").status_code == 200
```

This ease of mocking is one reason teams reach for FastAPI in microservices: dependencies are explicit parameters, so a test can replace any of them.

```knowledge-check
{ "questions": [
  { "id": "ip45-fa-test-q1", "type": "mcq", "prompt": "How do you test a route that depends on `get_db` without touching the real database?",
    "options": [
      {"id":"a","text":"Monkeypatch the sqlalchemy package"},
      {"id":"b","text":"Set app.dependency_overrides[get_db] to a test or fake provider"},
      {"id":"c","text":"Run the tests against production"},
      {"id":"d","text":"Disable Depends"}
    ], "correct": "b",
    "explanation": "dependency_overrides maps a dependency callable to a replacement for the duration of the test." }
] }
```

## Practical gotchas: CORS, uploads vs bytes, streaming

- **CORS** via `CORSMiddleware`: `allow_origins`, `allow_credentials`, `allow_methods`. Common real-world bug: a wildcard `*` origin does not work with `allow_credentials=True`. List explicit origins when cookies or auth headers are sent.
- **Uploads**: `UploadFile` is spooled to disk when large (memory efficient). A `bytes` parameter loads the whole body into memory. Details and code are in the uploads and caching note.
- **Streaming**: `StreamingResponse` sends large files or generated data in chunks without loading everything into memory.

```text
app.add_middleware(
    CORSMiddleware,
    allow_origins=["https://app.example.com"],   # not ["*"] when credentials are on
    allow_credentials=True,
    allow_methods=["*"],
    allow_headers=["*"],
)

@app.get("/export")
def export():
    return StreamingResponse(generate_rows(), media_type="text/csv")
```

```knowledge-check
{ "questions": [
  { "id": "ip45-fa-cors-q1", "type": "mcq", "prompt": "The browser blocks credentialed requests although `allow_origins=['*']` is set. Why?",
    "options": [
      {"id":"a","text":"A wildcard origin is not allowed together with allow_credentials=True"},
      {"id":"b","text":"CORS only works over HTTP"},
      {"id":"c","text":"GZipMiddleware is missing"},
      {"id":"d","text":"The route must be async"}
    ], "correct": "a",
    "explanation": "With credentials the spec requires explicit origins; list them instead of using *." },
  { "id": "ip45-fa-cors-q2", "type": "mcq", "prompt": "Which response class avoids loading a very large export fully into memory?",
    "options": [
      {"id":"a","text":"JSONResponse"},
      {"id":"b","text":"StreamingResponse"},
      {"id":"c","text":"HTMLResponse"},
      {"id":"d","text":"RedirectResponse"}
    ], "correct": "b",
    "explanation": "StreamingResponse consumes a generator chunk by chunk." }
] }
```

## Rate limiting, pagination, settings, versioning

- **Rate limiting** is not built in. Do it in middleware, with a library such as `slowapi`, or at the infrastructure level (nginx or an API gateway). The infra layer is usually best because it protects every worker.
- **Pagination**: limit/offset or cursor-based, implemented through query params in a reusable dependency (`pagination(skip: int = 0, limit: int = 10)` returned from `Depends`). Cursor pagination stays stable and fast on large or changing tables; offset is simpler but drifts and slows down deep pages.
- **Settings**: `pydantic-settings` `BaseSettings` reading from `.env`, 12-factor style, exposed through a `get_settings` dependency.
- **Versioning**: URL prefixes (`/v1/`, `/v2/`) or `APIRouter` instances with different prefixes, the usual pattern for large apps.

```knowledge-check
{ "questions": [
  { "id": "ip45-fa-misc-q1", "type": "mcq", "prompt": "Where is rate limiting best enforced for a multi-worker FastAPI deployment?",
    "options": [
      {"id":"a","text":"It is built into FastAPI by default"},
      {"id":"b","text":"At the edge (nginx or API gateway), or with a shared-store library such as slowapi"},
      {"id":"c","text":"Inside each worker with a Python dict"},
      {"id":"d","text":"In the Pydantic model"}
    ], "correct": "b",
    "explanation": "FastAPI has no built-in limiter. Per-process memory counters do not agree across workers; use the edge or a shared store." },
  { "id": "ip45-fa-misc-q2", "type": "mcq", "prompt": "Why prefer cursor pagination over offset on a large, frequently changing table?",
    "options": [
      {"id":"a","text":"It needs no query parameters"},
      {"id":"b","text":"Results stay stable as rows change and deep pages stay fast"},
      {"id":"c","text":"It returns all rows at once"},
      {"id":"d","text":"It avoids indexes"}
    ], "correct": "b",
    "explanation": "Offset scans and skips rows and shifts when data is inserted; a cursor seeks directly from the last seen key." }
] }
```

## Deployment and scaling

- **Uvicorn** is the ASGI server. In production run it behind **Gunicorn with `UvicornWorker`** for multi-process supervision, or plain Uvicorn with `--workers N`.
- **One worker = one process = one event loop.** Scaling CPU-bound load needs more workers (processes), not more `async`.
- Put a reverse proxy or load balancer (nginx, cloud LB) in front, and scale horizontally across machines. Keep the app stateless: shared state belongs in Redis or the database, not in process memory.
- Offload long jobs to a queue (Celery, RQ, Arq) so web workers stay responsive.

```text
gunicorn app.main:app -k uvicorn.workers.UvicornWorker -w 4 -b 0.0.0.0:8000
```

```knowledge-check
{ "questions": [
  { "id": "ip45-fa-deploy-q1", "type": "mcq", "prompt": "Your FastAPI app is CPU-bound and one core is saturated. What helps most?",
    "options": [
      {"id":"a","text":"Convert every route to async def"},
      {"id":"b","text":"Run more worker processes (and offload heavy jobs to a queue)"},
      {"id":"c","text":"Add GZipMiddleware"},
      {"id":"d","text":"Increase the DB pool size"}
    ], "correct": "b",
    "explanation": "One worker is one process with one event loop on one core. CPU scaling means more processes or offloaded workers." }
] }
```

## Key takeaways

- Avoid N+1 with `selectinload` or `joinedload`; in async SQLAlchemy lazy loads fail outright. Pools are per worker.
- Global 500 handler: log inside, generic message outside.
- Test by overriding dependencies; use `AsyncClient` plus `ASGITransport` for async routes.
- CORS: no `*` with credentials. Stream large responses.
- Rate limit at the edge or with a shared store; paginate through a dependency.
- Scale with Gunicorn plus `UvicornWorker` (or `--workers`) and keep the app stateless.

```knowledge-check
{ "questions": [
  { "id": "ip45-fa-take22-q1", "type": "mcq", "prompt": "Which statement about workers is true?",
    "options": [
      {"id":"a","text":"Workers share one event loop"},
      {"id":"b","text":"Each worker is a separate process with its own event loop and connection pool"},
      {"id":"c","text":"Workers always share memory"},
      {"id":"d","text":"A single worker can use every CPU core for Python code"}
    ], "correct": "b",
    "explanation": "Workers are processes. State kept in process memory is not shared between them." }
] }
```
