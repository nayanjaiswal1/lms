Implement `GET /aggregate` in `main.py`: fetch `/api/a`, `/api/b` and
`/api/c` concurrently using `httpx.AsyncClient` and `asyncio.gather`,
returning `{"results": ["a", "b", "c"]}`. Each upstream sleeps ~1 s, so a
concurrent implementation answers in ~1 s — the check fails anything
slower than 2 s (i.e. sequential awaits).
