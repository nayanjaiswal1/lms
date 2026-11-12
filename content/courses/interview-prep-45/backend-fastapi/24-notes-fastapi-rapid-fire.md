---
kind: lesson
id_key: interview-prep-45/note-fastapi-rapid-fire
course: interview-prep-45
section: backend-fastapi
section_title: "FastAPI"
section_position: 8
section_group: "Backend"
title: "Notes: FastAPI Rapid-Fire Interview Questions"
position: 24
estimated_minutes: 20
source:
    - interview-bank/04-django-drf-fastapi.md
---

The 14 short-answer FastAPI questions that come up most, with the one-line answer first and the lesson that explains it. Use it as a final-day drill.

## Async, blocking and dependencies (Q1-Q4)

1. **`async def` vs `def` routes**: `async def` runs on the event loop (use with async libraries); `def` runs in a threadpool, so blocking code is safe there.
2. **Blocking code in an async route**: it freezes the whole loop for every other request. Offload with `asyncio.to_thread` / `run_in_threadpool`, or declare the route `def`.
3. **`Depends` and caching**: a dependency is resolved once per request and reused across sub-dependencies (`use_cache=True` by default); pass `use_cache=False` to force a fresh call.
4. **Purpose of `yield` in a dependency**: code before `yield` is setup (open a DB session), code after is teardown (close it) and runs even when the route raises.

```knowledge-check
{ "questions": [
  { "id": "ip45-fa-rf1-q1", "type": "mcq", "prompt": "A dependency `get_db` is used by the route and by two sub-dependencies in the same request. How many times does it run by default?",
    "options": [
      {"id":"a","text":"Three"},
      {"id":"b","text":"Once; the result is cached for the request (use_cache=True)"},
      {"id":"c","text":"Never"},
      {"id":"d","text":"Once per worker"}
    ], "correct": "b",
    "explanation": "Within one request FastAPI caches a dependency's result unless use_cache=False." },
  { "id": "ip45-fa-rf1-q2", "type": "mcq", "prompt": "What is the `yield` in a dependency for?",
    "options": [
      {"id":"a","text":"Streaming the response"},
      {"id":"b","text":"Separating setup from teardown so cleanup runs after the response, even on errors"},
      {"id":"c","text":"Making the dependency async"},
      {"id":"d","text":"Caching across requests"}
    ], "correct": "b",
    "explanation": "Everything after yield is the finally-style cleanup, such as closing a session." }
] }
```

## Docs, schemas and auth (Q5-Q7)

5. **How OpenAPI docs are generated**: FastAPI inspects route signatures, type hints and Pydantic models at startup and builds an OpenAPI schema, served as Swagger UI at `/docs` and ReDoc at `/redoc`.
6. **`response_model` vs returning a dict**: a dict ships whatever is in it; `response_model` validates and filters the output to the declared schema (no leaked password hash) and documents it.
7. **JWT auth**: `OAuth2PasswordBearer` extracts the bearer token, a `get_current_user` dependency decodes and verifies it, and routes depend on that. Return 401 for a bad token, 403 for a valid user lacking rights.

```knowledge-check
{ "questions": [
  { "id": "ip45-fa-rf2-q1", "type": "mcq", "prompt": "Where does the content of `/docs` come from?",
    "options": [
      {"id":"a","text":"A hand-written YAML file"},
      {"id":"b","text":"The OpenAPI schema FastAPI builds from route signatures, type hints and Pydantic models"},
      {"id":"c","text":"A separate Swagger server"},
      {"id":"d","text":"The database"}
    ], "correct": "b",
    "explanation": "The schema is generated from your code, so docs stay in sync." }
] }
```

## Background work, errors and testing (Q8-Q10)

8. **`BackgroundTasks` vs Celery**: `BackgroundTasks` runs after the response in the same process; fine for light fire-and-forget work (send an email). Celery gives a separate worker, retries, persistence and scheduling for heavy or must-not-lose jobs.
9. **Global validation error handling**: register `@app.exception_handler(RequestValidationError)` to reshape the 422 body; add a catch-all `Exception` handler for 500s that logs and returns a generic message.
10. **Testing without a real DB**: `TestClient` plus `app.dependency_overrides[get_db] = fake_provider`.

```knowledge-check
{ "questions": [
  { "id": "ip45-fa-rf3-q1", "type": "mcq", "prompt": "Generating a report that takes 5 minutes and must survive a restart. BackgroundTasks or Celery?",
    "options": [
      {"id":"a","text":"BackgroundTasks"},
      {"id":"b","text":"Celery (or another queue); BackgroundTasks dies with the web process"},
      {"id":"c","text":"Middleware"},
      {"id":"d","text":"A global variable"}
    ], "correct": "b",
    "explanation": "Durable, long, retryable work belongs in a queue with separate workers." }
] }
```

## Database, performance and scaling (Q11-Q14)

11. **N+1 in async SQLAlchemy**: lazy loading is not allowed in async, so eager load with `selectinload` or `joinedload`.
12. **Performance vs Flask/Django**: ASGI plus async I/O lets one loop serve many waiting requests. It does not speed up CPU-bound code.
13. **Starlette vs FastAPI**: Starlette is the ASGI toolkit; FastAPI adds Pydantic validation, `Depends` and OpenAPI generation.
14. **Scaling in production**: Gunicorn with `UvicornWorker` (or `--workers N`) behind nginx or a load balancer; keep the app stateless, use Redis for shared state, a queue for long jobs, a sized connection pool per worker, and scale horizontally.

```knowledge-check
{ "questions": [
  { "id": "ip45-fa-rf4-q1", "type": "mcq", "prompt": "Which is the right order of fixes for a slow, CPU-heavy endpoint?",
    "options": [
      {"id":"a","text":"Make it async def"},
      {"id":"b","text":"Offload to a queue or process pool and scale worker processes"},
      {"id":"c","text":"Add CORS"},
      {"id":"d","text":"Switch to Flask"}
    ], "correct": "b",
    "explanation": "Async helps I/O waits only. CPU work needs more processes." },
  { "id": "ip45-fa-rf4-q2", "type": "mcq", "prompt": "In an async SQLAlchemy route you access `author.books` lazily. What happens?",
    "options": [
      {"id":"a","text":"It works normally"},
      {"id":"b","text":"It raises; load the relationship up front with selectinload or joinedload"},
      {"id":"c","text":"It is cached"},
      {"id":"d","text":"It returns None silently always"}
    ], "correct": "b",
    "explanation": "Lazy IO cannot happen implicitly in async, so eager loading is required." }
] }
```

## Key takeaways

- Know the one-liner for each of the 14, then the lesson behind it: offload and WSGI/ASGI (note 21), DB, testing and deployment (note 22), uploads, caching and DI (note 23), Pydantic and middleware (note 20).
- Recurring themes: do not block the loop, filter output with `response_model`, override dependencies in tests, scale by processes.

```knowledge-check
{ "questions": [
  { "id": "ip45-fa-take24-q1", "type": "mcq", "prompt": "What single idea ties together async def, to_thread, workers and queues?",
    "options": [
      {"id":"a","text":"Never block the event loop; put blocking or CPU work somewhere else"},
      {"id":"b","text":"Always use sync code"},
      {"id":"c","text":"Avoid type hints"},
      {"id":"d","text":"Use one worker only"}
    ], "correct": "a",
    "explanation": "One loop per worker; anything slow must leave it." }
] }
```
