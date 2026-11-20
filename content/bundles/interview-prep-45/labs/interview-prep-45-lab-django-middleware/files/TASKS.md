# Django Middleware Lab

A Django app is ALREADY RUNNING on http://localhost:8000 with auto-reload:
every file you save is picked up automatically. Try it:

    curl -i http://localhost:8000/

## Task 1 — X-Request-ID middleware
Implement `RequestIDMiddleware` in `app/middleware.py` so every response
carries a unique `X-Request-ID` header (use `uuid.uuid4()`), then register
it in `MIDDLEWARE` in `config/settings.py`.

## Task 2 — Response time middleware
Implement `ResponseTimeMiddleware` in `app/middleware.py` so every response
carries an `X-Response-Time-Ms` header with the elapsed milliseconds, then
register it. `curl -i http://localhost:8000/slow/` should show ≥ 300 ms.

## Task 3 — Health endpoint
Add a `health` view in `app/views.py` returning `{"status": "ok"}` and
route it at `/health/` in `config/urls.py`.

Check each task with the "Check" button in the task panel.
