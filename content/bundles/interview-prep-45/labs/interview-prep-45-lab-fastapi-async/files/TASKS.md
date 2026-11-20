# FastAPI Async Lab

A FastAPI app is ALREADY RUNNING on http://localhost:8000 with --reload:
every save to main.py restarts it automatically. Try it:

    curl -s http://localhost:8000/ | jq
    curl -s http://localhost:8000/api/a | jq   # takes ~1 second

## Task 1 — Health endpoint
Add `GET /health` returning `{"status": "ok"}`.

## Task 2 — Concurrent aggregation with asyncio.gather
Implement `GET /aggregate`: call the three upstream endpoints
(`/api/a`, `/api/b`, `/api/c` on localhost:8000) CONCURRENTLY with
`httpx.AsyncClient` + `asyncio.gather`, and return:

    {"results": ["a", "b", "c"]}

Each upstream takes ~1 s. Done concurrently the whole request takes ~1 s;
done sequentially it takes ~3 s — the checker enforces < 2 s, so
sequential awaits FAIL.

Check each task with the "Check" button in the task panel.
