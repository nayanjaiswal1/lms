---
kind: lesson
id_key: interview-prep-45/note-fastapi-uploads-caching-di-vs-django
course: interview-prep-45
section: backend-fastapi
section_title: "FastAPI"
section_position: 8
section_group: "Backend"
title: "Notes: FastAPI Uploads, Caching and DI vs Django"
position: 23
estimated_minutes: 25
source:
    - interview-bank/04-django-drf-fastapi.md
    - fastapi.md
---

Three things the existing FastAPI lessons do not cover: handling file uploads, caching (FastAPI has no built-in cache), and the interview framing of dependency injection as explicit in FastAPI versus implicit in Django. The mechanics of `Depends`, `yield` and `use_cache` are in the dependency-injection lesson. Django file uploads are in the Django section notes.

## File uploads with UploadFile

Install the form parser first: FastAPI will not parse form or file data without `python-multipart`.

```bash
pip install fastapi python-multipart
```

```text
from fastapi import FastAPI, File, Form, UploadFile
from typing import List
import shutil

app = FastAPI()

@app.post("/upload")
async def upload_file(file: UploadFile = File(...)):
    contents = await file.read()
    return {"filename": file.filename, "content_type": file.content_type, "size": len(contents)}

@app.post("/upload-multiple")
async def upload_multiple(files: List[UploadFile] = File(...)):
    return [{"filename": f.filename} for f in files]

@app.post("/upload-save")
async def save_file(file: UploadFile = File(...)):
    with open(f"uploads/{file.filename}", "wb") as buffer:
        shutil.copyfileobj(file.file, buffer)       # streams, no full read into memory
    return {"saved": file.filename}

@app.post("/upload-with-form")
async def upload_with_form(name: str = Form(...), file: UploadFile = File(...)):
    return {"name": name, "filename": file.filename}
```

| Property | Description |
|---|---|
| `file.filename` | Original file name |
| `file.content_type` | MIME type (for example `image/png`) |
| `await file.read()` | Read the entire file into memory |
| `file.file` | `SpooledTemporaryFile`, use with `shutil` |
| `File(...)` | Required file field |
| `File(None)` | Optional file field |

- `UploadFile` is preferred over `bytes` because it uses a spooled temp file (memory efficient). A `bytes` parameter loads the whole upload into memory.
- Use `shutil.copyfileobj()` for large files so you do not load everything into memory.
- For async saving of large files use `aiofiles`.
- Mixing a file and a form field is fine (multipart). Mixing a file and a JSON body in one request is not; use `Form` fields.
- The `filename` is user-controlled: the example saves under it for brevity, but production code generates its own random name and checks size and MIME type (see the Django uploads note for the security checklist).

```knowledge-check
{ "questions": [
  { "id": "ip45-fa-upload-q1", "type": "mcq", "prompt": "A file route returns 'form data requires python-multipart' on startup. What is wrong?",
    "options": [
      {"id":"a","text":"The route must be a plain def"},
      {"id":"b","text":"python-multipart is not installed"},
      {"id":"c","text":"CORS is misconfigured"},
      {"id":"d","text":"The file is too large"}
    ], "correct": "b",
    "explanation": "FastAPI relies on python-multipart to parse multipart/form-data. It is a separate install." },
  { "id": "ip45-fa-upload-q2", "type": "mcq", "prompt": "Why is `UploadFile` preferred over a `bytes` parameter for uploads?",
    "options": [
      {"id":"a","text":"It validates MIME types automatically"},
      {"id":"b","text":"It uses a spooled temporary file instead of loading the whole body into memory"},
      {"id":"c","text":"It is faster for tiny files only"},
      {"id":"d","text":"It encrypts the file"}
    ], "correct": "b",
    "explanation": "UploadFile spools to disk past a size threshold. bytes holds the entire upload in memory." }
] }
```

## Caching in FastAPI

FastAPI has no built-in cache. Use a library or implement cache-aside by hand. (The caching-framework lesson in the Django section and the Redis caching lesson cover the patterns in depth; this is the FastAPI-specific wiring.)

`fastapi-cache2` is the most popular library, initialised in the `lifespan` handler:

```text
from contextlib import asynccontextmanager
from fastapi import FastAPI
from fastapi_cache import FastAPICache
from fastapi_cache.backends.redis import RedisBackend
from fastapi_cache.decorator import cache
from redis import asyncio as aioredis

@asynccontextmanager
async def lifespan(app: FastAPI):
    redis = aioredis.from_url("redis://localhost")
    FastAPICache.init(RedisBackend(redis), prefix="fastapi-cache")
    yield

app = FastAPI(lifespan=lifespan)

@app.get("/data")
@cache(expire=60)          # cache for 60 seconds
async def get_data():
    return expensive_operation()
```

Manual cache-aside with Redis:

```text
import json, redis
r = redis.Redis(host="localhost", port=6379)

@app.get("/user/{id}")
async def get_user(id: int):
    cached = r.get(f"user:{id}")
    if cached:
        return json.loads(cached)
    user = db.query(id)
    r.setex(f"user:{id}", 300, json.dumps(user))     # TTL = 300s
    return user
```

Note: the sync `redis.Redis` client blocks the event loop inside an `async def` route. In real code use the async client (`redis.asyncio`) or declare the route with `def`.

| Strategy | When to use |
|---|---|
| TTL (time-to-live) | Data that changes predictably |
| Manual delete | After write or update operations |
| Cache-aside | Load on demand, the most common pattern |
| Write-through | Write to cache and DB simultaneously |

Interview points:

- Cache-aside is the most used pattern in both Django and FastAPI; Redis is the production backend (TTL, pub/sub, persistence).
- Always handle a cache miss gracefully by falling back to the database.
- Cache invalidation is one of the hardest problems; be ready to discuss it.
- Cache read-heavy, rarely changing data.
- Namespace keys for user-specific data (`user:{id}:profile`) so one user never receives another's cached response.

```knowledge-check
{ "questions": [
  { "id": "ip45-fa-cache-q1", "type": "mcq", "prompt": "Why is the `r.get(...)` call with the sync `redis.Redis` client a problem inside an `async def` route?",
    "options": [
      {"id":"a","text":"Redis does not support GET"},
      {"id":"b","text":"It is a blocking call that stalls the event loop; use the async client or a def route"},
      {"id":"c","text":"TTL is ignored"},
      {"id":"d","text":"It returns bytes"}
    ], "correct": "b",
    "explanation": "A blocking network call in async def freezes every other request on that loop." },
  { "id": "ip45-fa-cache-q2", "type": "mcq", "prompt": "Cached `/profile` responses are keyed only by the path. What goes wrong?",
    "options": [
      {"id":"a","text":"Nothing"},
      {"id":"b","text":"One user can be served another user's cached data; namespace by user id"},
      {"id":"c","text":"Redis runs out of keys"},
      {"id":"d","text":"The TTL becomes zero"}
    ], "correct": "b",
    "explanation": "User-specific data needs a key such as user:{id}:profile." }
] }
```

## Dependency injection: explicit in FastAPI, implicit in Django

Plain-language definition: dependency injection means giving a function the things it needs from outside instead of creating them inside.

```text
def get_users():
    db = DatabaseConnection()      # tightly coupled

def get_users(db: DatabaseConnection):     # injected, caller decides what db is
    return db.fetch_users()
```

In Django you rarely see DI: the ORM is a global (`User.objects.all()`), so the dependency is implicit and hidden coupling follows. You cannot easily swap the DB, mock the ORM, control the lifecycle or inject an alternate service. FastAPI makes the dependency an explicit parameter:

```text
def get_users(db: Session = Depends(get_db)):
    return db.query(User).all()
```

FastAPI runs `get_db()`, creates the session, passes it in, and closes it after the response. Testing follows directly:

```text
def override_get_db():
    return FakeDB()

app.dependency_overrides[get_db] = override_get_db     # tests run without a real DB
```

Where DI is used in real projects:

| Use case | Example |
|---|---|
| Database session | `get_db` |
| Authentication | `get_current_user` |
| Permissions | `check_admin` |
| Caching | `get_redis` |
| External APIs | `get_s3_client` |
| Settings | `get_settings` |
| Logging | `get_logger` |
| Multi-tenant apps | `get_tenant` |
| Feature flags | `get_feature_service` |

| Feature | Django | FastAPI |
|---|---|---|
| Dependency injection | Hidden / implicit | Explicit with `Depends` |
| Architecture | Monolithic | Microservice-ready |
| Testing | Hard to mock | Easy override |
| Resource lifecycle | Django controlled | Developer controlled |
| Async support | Limited | Native |
| Reusability | Medium | Very high |

Interviewers ask about DI because it shows you understand clean architecture, resource lifecycle, decoupling and testability.

One-line definition: "Dependency Injection in FastAPI is a built-in system using `Depends()` that provides external resources like database connections, authentication or services to route functions automatically, enabling loose coupling, reusability and easier testing."

```knowledge-check
{ "questions": [
  { "id": "ip45-fa-di-q1", "type": "mcq", "prompt": "Why is mocking the database easier in FastAPI than in a typical Django view?",
    "options": [
      {"id":"a","text":"FastAPI has no database layer"},
      {"id":"b","text":"The DB is an explicit Depends parameter that dependency_overrides can replace, whereas Django views use the global ORM"},
      {"id":"c","text":"FastAPI always uses SQLite"},
      {"id":"d","text":"Django forbids tests"}
    ], "correct": "b",
    "explanation": "Explicit parameters are replaceable per test; a global ORM is implicit coupling." }
] }
```

## Key takeaways

- Uploads: install `python-multipart`; prefer `UploadFile`; stream with `shutil.copyfileobj` or `aiofiles`; never trust the client filename.
- No built-in cache: `fastapi-cache2` initialised in `lifespan`, or manual cache-aside with an async Redis client.
- Always namespace user-specific cache keys and fall back to the DB on a miss.
- DI is explicit in FastAPI (`Depends`) and implicit in Django (global ORM); that difference drives the testing story.

```knowledge-check
{ "questions": [
  { "id": "ip45-fa-take23-q1", "type": "mcq", "prompt": "Which is the most commonly used cache pattern in both Django and FastAPI?",
    "options": [
      {"id":"a","text":"Write-through"},
      {"id":"b","text":"Cache-aside (load on miss, then store)"},
      {"id":"c","text":"Write-behind"},
      {"id":"d","text":"Refresh-ahead"}
    ], "correct": "b",
    "explanation": "Cache-aside is simple and tolerant of cache failure: on a miss, read the DB and populate the cache." }
] }
```
