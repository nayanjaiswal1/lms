---
kind: lesson
id_key: interview-prep-45/note-backend-production-optimization
course: interview-prep-45
section: backend-apis
section_title: "APIs, Security & Deployment"
section_position: 11
section_group: "Backend"
title: "Notes: Optimizing Backend Memory and CPU"
position: 41
estimated_minutes: 20
source:
    - devops/devops.md
---

An 8-point checklist for the interview question "how would you optimize a Python backend's memory and CPU?". Caching, Celery and Docker have their own lessons; this lesson stitches them into one answer and adds worker sizing, pooling and profiling.

## 1. Async where it matters

FastAPI handles I/O concurrency natively:

```py
@app.get("/users")
async def get_users():
    return await db.fetch_all("SELECT * FROM users")
```

Django 4.1+ supports async views. Rule: async helps I/O-bound work; never use it for CPU-bound work (offload that to workers).

```knowledge-check
{ "questions": [
    { "id": "backend-apis-n41-async-q1", "type": "mcq",
      "prompt": "Which workload does async NOT speed up?",
      "options": [
        {"id":"a","text":"Waiting on database queries"},
        {"id":"b","text":"Calling external HTTP APIs"},
        {"id":"c","text":"CPU-bound number crunching"},
        {"id":"d","text":"Reading from a socket"}
      ], "correct": "c",
      "explanation": "Async overlaps waiting; CPU-bound work still occupies the event loop and needs worker processes." }
] }
```

## 2. Database efficiency

- Fix N+1 queries with `select_related` (FK/one-to-one) and `prefetch_related` (many).
- Fetch fewer columns with `.only()` / `.defer()`.
- Add indexes on filtered and joined columns.
- Paginate every list.

```py
# N+1: one query per user for the profile
for user in User.objects.all():
    print(user.profile.bio)

# fixed: one joined query
for user in User.objects.select_related("profile"):
    print(user.profile.bio)
```

```knowledge-check
{ "questions": [
    { "id": "backend-apis-n41-db-q1", "type": "mcq",
      "prompt": "A loop reads `user.profile.bio` for 1,000 users and issues 1,001 queries. What is the fix?",
      "options": [
        {"id":"a","text":"select_related(\"profile\") on the queryset"},
        {"id":"b","text":"Add more Gunicorn workers"},
        {"id":"c","text":"Switch to async"},
        {"id":"d","text":"Cache the whole table in a global"}
      ], "correct": "a",
      "explanation": "select_related joins the profile in the same query, removing the per-row lookup." }
] }
```

## 3. Caching

Cache hot reads in Redis (or Django's cache API / `@cache_page`) with a timeout.

```py
from django.core.cache import cache

def get_product(pid):
    key = f"product:{pid}"
    product = cache.get(key)
    if product is None:
        product = Product.objects.get(id=pid)
        cache.set(key, product, timeout=300)
    return product
```

FastAPI: `aiocache` or `aioredis`. See the Redis caching lesson for stampede and invalidation.

```knowledge-check
{ "questions": [
    { "id": "backend-apis-n41-cache-q1", "type": "mcq",
      "prompt": "What does `timeout=300` in `cache.set` do?",
      "options": [
        {"id":"a","text":"Expires the entry after 300 seconds so stale data is bounded"},
        {"id":"b","text":"Limits the cache to 300 keys"},
        {"id":"c","text":"Retries the DB 300 times"},
        {"id":"d","text":"Sets 300 workers"}
      ], "correct": "a",
      "explanation": "The TTL bounds staleness and memory use." }
] }
```

## 4. Background tasks

Move slow work off the request path: Celery for durable jobs, FastAPI `BackgroundTasks` for light fire-and-forget.

```py
@app.post("/report")
async def create_report(background_tasks: BackgroundTasks):
    background_tasks.add_task(generate_report)
    return {"status": "queued"}
```

```knowledge-check
{ "questions": [
    { "id": "backend-apis-n41-bg-q1", "type": "mcq",
      "prompt": "When should you prefer Celery over FastAPI BackgroundTasks?",
      "options": [
        {"id":"a","text":"The job must survive a restart, be retried and be scaled across workers"},
        {"id":"b","text":"The job takes a few milliseconds"},
        {"id":"c","text":"You want no broker"},
        {"id":"d","text":"The job is CPU-free and trivial"}
      ], "correct": "a",
      "explanation": "BackgroundTasks run in the app process and die with it; Celery gives durability, retries and scaling." }
] }
```

## 5. Worker configuration

Use Gunicorn with Uvicorn workers for ASGI, sized at about `2 * CPU + 1`.

```bash
gunicorn main:app -w 4 -k uvicorn.workers.UvicornWorker      # FastAPI
gunicorn myproject.wsgi:application -w 4                      # Django
```

```knowledge-check
{ "questions": [
    { "id": "backend-apis-n41-workers-q1", "type": "mcq",
      "prompt": "On a 4-core box, the classic Gunicorn worker rule suggests how many workers?",
      "options": [
        {"id":"a","text":"2"},
        {"id":"b","text":"9"},
        {"id":"c","text":"100"},
        {"id":"d","text":"1"}
      ], "correct": "b",
      "explanation": "2 * 4 + 1 = 9, then tune against memory and measured load." }
] }
```

## 6. Avoiding memory leaks

- Avoid large global structures that grow forever.
- Stream with generators instead of loading everything.
- Use `with` blocks so files and connections close.

```py
def read_large_file(path):
    with open(path) as f:
        for line in f:
            yield line
```

```knowledge-check
{ "questions": [
    { "id": "backend-apis-n41-memory-q1", "type": "mcq",
      "prompt": "Why does `read_large_file` use `yield`?",
      "options": [
        {"id":"a","text":"It streams one line at a time, keeping memory flat"},
        {"id":"b","text":"It compresses the file"},
        {"id":"c","text":"It makes the read faster by caching"},
        {"id":"d","text":"It closes the file twice"}
      ], "correct": "a",
      "explanation": "A generator never materializes the whole file." }
] }
```

## 7. Connection pooling

Reuse DB connections instead of reconnecting per request. Django: `CONN_MAX_AGE: 60` in `DATABASES`. SQLAlchemy: `pool_size` on the engine.

```py
DATABASES = {"default": {"ENGINE": "django.db.backends.postgresql", "CONN_MAX_AGE": 60}}
```

```knowledge-check
{ "questions": [
    { "id": "backend-apis-n41-pool-q1", "type": "mcq",
      "prompt": "What does Django's `CONN_MAX_AGE: 60` do?",
      "options": [
        {"id":"a","text":"Keeps a DB connection open and reused for up to 60 seconds"},
        {"id":"b","text":"Deletes rows older than 60 days"},
        {"id":"c","text":"Caps queries to 60 per request"},
        {"id":"d","text":"Sets a 60 second request timeout"}
      ], "correct": "a",
      "explanation": "Persistent connections avoid the handshake cost on every request." }
] }
```

## 8. Profiling and monitoring

| Tool | Use |
| --- | --- |
| cProfile / py-spy | CPU hot spots (py-spy attaches to a live process) |
| memory_profiler | Line-by-line memory use |
| Django Debug Toolbar | Query counts and timings per request |
| Prometheus + Grafana | Metrics and dashboards |
| Sentry | Error tracking |

Interview summary, four areas: efficient I/O (async), efficient DB (N+1, indexes, pooling), efficient processing (caching, background tasks, workers), and observability (profile before optimizing).

```knowledge-check
{ "questions": [
    { "id": "backend-apis-n41-profile-q1", "type": "mcq",
      "prompt": "Which tool inspects a running production Python process for CPU hot spots without code changes?",
      "options": [
        {"id":"a","text":"py-spy"},
        {"id":"b","text":"Django Debug Toolbar"},
        {"id":"c","text":"Sentry"},
        {"id":"d","text":"memory_profiler"}
      ], "correct": "a",
      "explanation": "py-spy samples a live process externally; the toolbar is a dev-time tool and Sentry tracks errors." }
] }
```

## Key takeaways

- Async for I/O only; offload CPU work; fix N+1 with `select_related`/`prefetch_related`; paginate and index.
- Cache with TTLs, background-task slow work, size workers near `2*CPU+1`, pool DB connections (`CONN_MAX_AGE`).
- Stream with generators and `with`; measure with py-spy/cProfile before changing anything.
