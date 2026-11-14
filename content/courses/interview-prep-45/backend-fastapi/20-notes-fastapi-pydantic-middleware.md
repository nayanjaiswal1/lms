---
kind: lesson
id_key: interview-prep-45/note-fastapi-pydantic-middleware
course: interview-prep-45
section: backend-fastapi
section_title: "FastAPI"
section_position: 8
section_group: "Backend"
title: "Notes: FastAPI Foundations, Pydantic and Middleware"
position: 20
estimated_minutes: 20
source:
    - fastapi.md
    - interview-bank/04-django-drf-fastapi.md
---

This note fills the gaps around the FastAPI lessons you have already done. The async model and `Depends` live in the ASGI and dependency-injection lessons, and `RequestValidationError` handlers live in the API error-handling lesson. What follows is the layer those lessons assume: what FastAPI is built from, how Pydantic validates, and how middleware differs from a dependency.

## Why FastAPI: Starlette plus Pydantic

FastAPI is two libraries glued together by type hints.

- **Starlette** is the ASGI toolkit: routing, middleware, WebSockets, background tasks, the test client.
- **Pydantic** is the data-validation layer.
- Request validation and the OpenAPI docs are generated from Python type hints: Swagger UI at `/docs`, ReDoc at `/redoc`.
- It is async-native from the ground up, not retrofitted like Flask. For I/O-bound work its performance is comparable to Node.js and Go, because of ASGI.

Mental model: WSGI frameworks handle one request per thread, like a cook who stands and stares at the oven. ASGI lets one thread juggle many requests: start dish A, put it in the oven, move to dish B while A bakes.

**Starlette vs FastAPI** (rapid-fire Q13): Starlette is the generic ASGI framework. FastAPI adds Pydantic validation, `Depends` injection, and automatic OpenAPI generation on top of it.

```knowledge-check
{ "questions": [
  { "id": "ip45-fa-found-q1", "type": "mcq", "prompt": "What does FastAPI add on top of Starlette?",
    "options": [
      {"id":"a","text":"The ASGI server itself"},
      {"id":"b","text":"Pydantic validation, Depends injection and auto-generated OpenAPI docs driven by type hints"},
      {"id":"c","text":"An ORM and an admin site"},
      {"id":"d","text":"WSGI compatibility"}
    ], "correct": "b",
    "explanation": "Starlette supplies routing, middleware and ASGI plumbing. FastAPI layers type-hint driven validation (Pydantic), dependency injection and OpenAPI docs over it. It has no ORM or admin." }
] }
```

## Pydantic: the validation layer

- Models define request and response schemas from type hints. Invalid input becomes an automatic **422** with field-level errors, with no manual `if` checks.
- **Pydantic v2 syntax**: `@field_validator` and `model_config = ConfigDict(from_attributes=True)` replace v1's `@validator` and `Config.orm_mode`.
- `BaseModel` is for data. `BaseSettings` (from the separate `pydantic-settings` package in v2) is for env-var-driven config, 12-factor style, reading from `.env`.
- Nested models, `Optional` or `| None` fields with defaults, and `Field(...)` constraints (`min_length`, `gt`, `pattern`).
- **`response_model=`** filters and shapes the output. Even if the DB object has extra fields, only schema fields are returned. This is security-relevant: it stops password hashes leaking.

```text
class UserOut(BaseModel):
    model_config = ConfigDict(from_attributes=True)   # build from ORM objects
    id: int
    email: str = Field(min_length=3)

    @field_validator("email")
    @classmethod
    def lower(cls, v):
        return v.lower()

@app.get("/me", response_model=UserOut)   # password_hash on the ORM row is never serialised
def me(user = Depends(get_current_user)):
    return user
```

Rapid-fire Q6, `response_model` vs returning a dict: a bare dict ships whatever you put in it. `response_model` validates and filters the response to the declared schema and documents it in OpenAPI.

```knowledge-check
{ "questions": [
  { "id": "ip45-fa-pyd-q1", "type": "mcq", "prompt": "Your ORM `User` row has a `password_hash` column. The route returns the ORM object with `response_model=UserOut` (no hash field). What does the client see?",
    "options": [
      {"id":"a","text":"The whole row, including password_hash"},
      {"id":"b","text":"Only the fields declared on UserOut"},
      {"id":"c","text":"A 500 error because the schemas differ"},
      {"id":"d","text":"A 422 validation error"}
    ], "correct": "b",
    "explanation": "response_model filters the output down to the declared schema, so extra attributes such as password_hash are dropped." },
  { "id": "ip45-fa-pyd-q2", "type": "mcq", "prompt": "In Pydantic v2, how do you configure a model to be built from ORM attributes?",
    "options": [
      {"id":"a","text":"class Config: orm_mode = True"},
      {"id":"b","text":"model_config = ConfigDict(from_attributes=True)"},
      {"id":"c","text":"@validator('*')"},
      {"id":"d","text":"BaseSettings"}
    ], "correct": "b",
    "explanation": "v2 replaced Config.orm_mode with model_config = ConfigDict(from_attributes=True), and @validator with @field_validator. BaseSettings is for env config." }
] }
```

## Middleware: ordering, built-ins, and how it differs from Depends

Middleware runs before and after every request: logging, timing, CORS, auth headers. Register with `@app.middleware("http")` or `app.add_middleware(...)`.

```text
import time
from fastapi import FastAPI
from starlette.middleware.base import BaseHTTPMiddleware
from starlette.requests import Request

app = FastAPI()

class TimingMiddleware(BaseHTTPMiddleware):
    async def dispatch(self, request: Request, call_next):
        start = time.time()
        response = await call_next(request)          # calls the route handler
        response.headers["X-Response-Time"] = str(time.time() - start)
        return response

app.add_middleware(TimingMiddleware)
```

- **Order matters**: middleware wraps in the order added, like layers of an onion.
- **Built-ins**: `CORSMiddleware`, `GZipMiddleware`, `TrustedHostMiddleware`.
- **Middleware vs `Depends`**: middleware runs for every request globally and cannot easily see path params. A dependency is route-specific and can read path params.
- Common middleware uses: authentication on every request, logging method, URL and status, CORS headers, rate limiting, timing.
- Middleware follows the chain-of-responsibility pattern. Whatever it wraps, it should always hand back a response object.

```knowledge-check
{ "questions": [
  { "id": "ip45-fa-mw-q1", "type": "mcq", "prompt": "You need a permission check that depends on the `{project_id}` path parameter, on only some routes. Middleware or dependency?",
    "options": [
      {"id":"a","text":"Middleware, because it runs on every request"},
      {"id":"b","text":"A dependency, because it is route-specific and can read path params"},
      {"id":"c","text":"CORSMiddleware"},
      {"id":"d","text":"GZipMiddleware"}
    ], "correct": "b",
    "explanation": "Middleware is global and has no easy access to resolved path params. Dependencies attach per route and receive path and query params." },
  { "id": "ip45-fa-mw-q2", "type": "mcq", "prompt": "Which statement about middleware ordering is correct?",
    "options": [
      {"id":"a","text":"Order is irrelevant"},
      {"id":"b","text":"Middleware wraps in the order added, like onion layers"},
      {"id":"c","text":"Only the last middleware runs"},
      {"id":"d","text":"They run in parallel"}
    ], "correct": "b",
    "explanation": "Each middleware wraps the next, so ordering decides what sees the request first and the response last." }
] }
```

## Authorization beyond authentication

Authentication (`OAuth2PasswordBearer`, `get_current_user`, passlib with bcrypt) is in the dependency-injection and API-security lessons. The extra point from these notes: authentication alone is not enough. Add **authorization** via OAuth2 scopes or custom role-check dependencies, for example `Depends(require_role("admin"))` built on `get_current_user`, and return 401 for a bad token but 403 for a valid user lacking rights.

```knowledge-check
{ "questions": [
  { "id": "ip45-fa-authz-q1", "type": "mcq", "prompt": "A valid, authenticated user calls an admin-only route. Which status is correct?",
    "options": [
      {"id":"a","text":"401"},
      {"id":"b","text":"403"},
      {"id":"c","text":"404"},
      {"id":"d","text":"422"}
    ], "correct": "b",
    "explanation": "401 means not authenticated. 403 means authenticated but not permitted. Scopes or role dependencies implement that second check." }
] }
```

## Key takeaways

- FastAPI = Starlette (ASGI plumbing) + Pydantic (validation), glued by type hints.
- Pydantic v2: `field_validator`, `ConfigDict(from_attributes=True)`, `pydantic-settings` for env config.
- `response_model` filters output and is a leak-prevention tool.
- Middleware is global and ordered; dependencies are per route and path-aware.
- Authorization (scopes or roles) is a separate step from authentication.

```knowledge-check
{ "questions": [
  { "id": "ip45-fa-takeaways-q1", "type": "mcq", "prompt": "Which statement about response_model is correct?",
    "options": [
      {"id":"a","text":"It speeds up the database"},
      {"id":"b","text":"It filters the output to the declared schema, preventing leaks of extra fields"},
      {"id":"c","text":"It replaces authentication"},
      {"id":"d","text":"It runs before middleware"}
    ], "correct": "b",
    "explanation": "response_model serializes only the declared fields, so internal attributes such as password hashes are not returned." }
] }
```
