---
kind: lesson
id_key: interview-prep-45/note-flask-django-lifecycle-orm-vs-raw
course: interview-prep-45
section: backend-django
section_title: "Django"
section_position: 7
section_group: "Backend"
title: "Notes: Flask vs Django Lifecycle, Middleware Examples, ORM vs Raw SQL"
position: 44
estimated_minutes: 15
source:
    - interview-bank/04-django-drf-fastapi.md
---

The seven-step Django request cycle is covered in the request-lifecycle lesson. This note adds the Flask side, the comparison table, concrete middleware examples, and the ORM-vs-raw-SQL question.

## Request/response cycle: Django vs Flask

Django (summary of the 7 steps): WSGI server receives the request, request-phase middleware runs top-down, `urls.py` routes to a view, the view runs logic and hits the DB, an optional template renders, response-phase middleware runs bottom-up, the response is sent.

```text
Django: Request -> Middleware -> urls.py -> View -> (Model + Template) -> Middleware -> Response
```

Flask:

1. Request comes in, the WSGI server receives it.
2. `before_request` hooks run (`@app.before_request`: auth checks, DB setup).
3. URL routing: `@app.route()` maps the URL to a view function.
4. The view executes logic, optionally querying a DB via an ORM such as SQLAlchemy.
5. Response creation: `render_template()`, `jsonify()` or a `Response` object.
6. `after_request` hooks run (`@app.after_request`: add headers, logging).
7. Response sent.

```text
Flask: Request -> before_request -> Route -> View -> after_request -> Response
```

| | Django | Flask |
|---|---|---|
| Middleware | Class-based, configured in `settings.py` | Function hooks (`before/after_request`) |
| Routing | Centralized `urls.py` | Decorators on view functions |
| Structure | Full-stack, batteries included | Lightweight, minimal by default |

One-line interview summary: a request enters the WSGI server, passes through middleware/hooks, gets routed to a view, the view processes logic and returns a response, which passes through middleware again before reaching the client.

```knowledge-check
{ "questions": [
  { "id": "ip45-dj-lc-q1", "type": "mcq", "prompt": "Which Flask mechanism plays the role of Django's response-phase middleware (adding headers, logging)?",
    "options": [
      {"id":"a","text":"@app.before_request"},
      {"id":"b","text":"@app.after_request"},
      {"id":"c","text":"@app.route"},
      {"id":"d","text":"urls.py"}
    ], "correct": "b",
    "explanation": "after_request hooks run after the view and receive the response." },
  { "id": "ip45-dj-lc-q2", "type": "mcq", "prompt": "Where is routing defined in Django versus Flask?",
    "options": [
      {"id":"a","text":"Django: decorators; Flask: urls.py"},
      {"id":"b","text":"Django: centralized urls.py; Flask: decorators on view functions"},
      {"id":"c","text":"Both use urls.py"},
      {"id":"d","text":"Both use decorators"}
    ], "correct": "b",
    "explanation": "Django centralizes URL patterns; Flask attaches routes to functions." }
] }
```

## Middleware examples

Middleware sits between the request and response cycle: it intercepts requests before they reach the view and responses before they reach the client.

```text
Client -> Middleware 1 -> Middleware 2 -> View -> Middleware 2 -> Middleware 1 -> Client
```

Django registration and a skeleton:

```text
# settings.py
MIDDLEWARE = [
    'django.middleware.security.SecurityMiddleware',
    'myapp.middleware.CustomMiddleware',  # your custom middleware
]

class CustomMiddleware:
    def __init__(self, get_response):
        self.get_response = get_response  # called once on startup

    def __call__(self, request):
        # ---- Before view ----
        print("Before request")

        response = self.get_response(request)  # calls the view

        # ---- After view ----
        print("After response")
        return response
```

Real-world example, an auth token check that short-circuits:

```text
class AuthMiddleware:
    def __init__(self, get_response):
        self.get_response = get_response

    def __call__(self, request):
        token = request.headers.get("Authorization")

        if not token:
            from django.http import JsonResponse
            return JsonResponse({"error": "Unauthorized"}, status=401)

        response = self.get_response(request)
        return response
```

FastAPI (Starlette) equivalent:

```text
from fastapi import FastAPI
from starlette.middleware.base import BaseHTTPMiddleware
from starlette.requests import Request
import time

app = FastAPI()

class TimingMiddleware(BaseHTTPMiddleware):
    async def dispatch(self, request: Request, call_next):
        start = time.time()
        response = await call_next(request)  # calls the route handler
        duration = time.time() - start
        response.headers["X-Response-Time"] = str(duration)
        return response

app.add_middleware(TimingMiddleware)
```

| Use case | Example |
|---|---|
| Authentication | Check token on every request |
| Logging | Log request method, URL, status |
| CORS | Add cross-origin headers |
| Rate limiting | Block excessive requests |
| Timing | Measure response time |

Key points:

- Middleware follows the chain of responsibility pattern.
- In Django, order in the `MIDDLEWARE` list matters: top-down on request, bottom-up on response.
- `__init__` runs once at server startup; `__call__` runs on every request.
- Middleware should always return a response object.

```knowledge-check
{ "questions": [
  { "id": "ip45-dj-lc-q3", "type": "mcq", "prompt": "When does a class-based Django middleware's `__init__` run?",
    "options": [
      {"id":"a","text":"On every request"},
      {"id":"b","text":"Once, at server startup; __call__ runs per request"},
      {"id":"c","text":"Only on errors"},
      {"id":"d","text":"Only for POST"}
    ], "correct": "b",
    "explanation": "Per-request state must not be stored on self; it is shared across requests." },
  { "id": "ip45-dj-lc-q4", "type": "mcq", "prompt": "AuthMiddleware returns a 401 JsonResponse when the token is missing. What happens to the view?",
    "options": [
      {"id":"a","text":"It still runs"},
      {"id":"b","text":"It never runs; the response travels back up through earlier middleware"},
      {"id":"c","text":"It runs twice"},
      {"id":"d","text":"It runs after the response"}
    ], "correct": "b",
    "explanation": "Not calling get_response short-circuits the chain." }
] }
```

## ORM vs raw queries

An ORM (Hibernate, SQLAlchemy, Sequelize, Django ORM) lets you use language objects instead of SQL. A raw query is plain SQL sent directly to the database.

| Feature | ORM | Raw query |
|---|---|---|
| Syntax | Language objects/methods | Plain SQL |
| Speed (dev) | Faster to write | Slower to write |
| Performance | Slightly slower | Faster |
| Readability | High (for simple queries) | Better for complex queries |
| DB dependency | Database agnostic | Tied to specific DB |
| Control | Less control | Full control |
| Security | Auto prevents SQL injection | Manual handling needed |
| Learning curve | Need to learn ORM API | Need SQL knowledge |

Use the ORM for CRUD-heavy apps, rapid development, teams more comfortable with the app language than SQL, and DB portability. Use raw queries for complex joins, aggregations or stored procedures, performance-critical operations, and fine-tuned query optimization.

Common follow-up, "Can you use both together?": yes. Most ORMs allow a raw-query fallback; the best practice in large applications is ORM for standard operations and raw SQL for complex or performance-sensitive ones. (Django's raw-SQL fallback is shown in the ORM and querysets lesson.)

One-liner: ORM improves developer productivity and safety, raw queries give performance and full control; use both depending on the case.

```knowledge-check
{ "questions": [
  { "id": "ip45-dj-lc-q5", "type": "mcq", "prompt": "Which statement about ORM vs raw SQL is correct?",
    "options": [
      {"id":"a","text":"Raw SQL automatically prevents SQL injection"},
      {"id":"b","text":"ORMs parameterize by default and are DB-agnostic; raw SQL gives full control but needs manual injection care"},
      {"id":"c","text":"ORMs are always faster"},
      {"id":"d","text":"You must pick one for the whole project"}
    ], "correct": "b",
    "explanation": "The trade-off is productivity and safety against control and peak performance." }
] }
```

## Key takeaways

- Django: centralized `urls.py` plus class-based middleware; Flask: route decorators plus `before_request`/`after_request`.
- Middleware is a chain: order matters, `__init__` once, `__call__` per request, always return a response.
- ORM for the common path, raw SQL for complex or hot queries; mixing both is normal.

```knowledge-check
{ "questions": [
  { "id": "ip45-dj-lc-q6", "type": "mcq", "prompt": "Best-practice answer to 'ORM or raw SQL?' in a large app:",
    "options": [
      {"id":"a","text":"Only ORM"},
      {"id":"b","text":"Only raw SQL"},
      {"id":"c","text":"ORM by default, raw SQL for complex or performance-critical queries"},
      {"id":"d","text":"Stored procedures only"}
    ], "correct": "c",
    "explanation": "Use each where it fits." }
] }
```
