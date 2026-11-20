---
kind: lesson
stable_key: advanced-python-interview/concurrency/httpx-async-client
course: advanced-python-interview
section: concurrency
section_title: Concurrency & Parallelism
section_position: 7
section_group: Advanced
title: '`httpx`: Sync and Async HTTP Clients'
position: 11
estimated_minutes: 20
source:
  - python-httpx.org
---

`httpx` is the HTTP client most async Python code reaches for: the same API as `requests`, plus `AsyncClient` for use with `asyncio`. It is a third-party package (`pip install httpx`), unlike `asyncio`. Every example here uses `httpx.MockTransport`, a built-in way to answer requests in-process, so the output is deterministic and no network is needed. That is also how you unit-test code that calls an API without patching anything.

## Requests, responses and `base_url`

A `Client` or `AsyncClient` holds a `base_url`, shared headers, timeouts and a connection pool. Relative paths are joined onto the base URL and `params` are encoded for you:

```python
import asyncio
import httpx

def handler(request: httpx.Request) -> httpx.Response:
    return httpx.Response(200, json={"path": request.url.path, "q": request.url.params.get("q")})

async def main():
    transport = httpx.MockTransport(handler)
    async with httpx.AsyncClient(transport=transport, base_url="https://api.test") as client:
        r = await client.get("/users", params={"q": "asha"})
        print(r.status_code, r.json())
        print(r.url)

asyncio.run(main())
```
```text
200 {'path': '/users', 'q': 'asha'}
https://api.test/users?q=asha
```

`r.json()` parses the body; `r.text` and `r.content` give the decoded string and raw bytes. Use `async with` so the pool is closed when the block ends. Without it connections leak and you get `ResourceWarning`s.

## Reuse the client

Creating a client per request throws away connection pooling and TLS reuse. Build **one** client for the lifetime of the app (or the batch job) and share it across tasks; `AsyncClient` is safe to use from many coroutines in the same loop. `httpx.get(...)` and `httpx.post(...)` shortcuts exist, but they create and close a client every call, so keep them for scripts.

## Concurrency is `gather` plus one client

`await client.get(...)` suspends only the calling task, so the `gather` rules from the earlier asyncio lessons apply directly. Five requests that each take 0.1s:

```python
import asyncio
import httpx

async def delay_handler(request: httpx.Request) -> httpx.Response:
    await asyncio.sleep(0.1)
    return httpx.Response(200, text=request.url.path)

async def main():
    async with httpx.AsyncClient(transport=httpx.MockTransport(delay_handler), base_url="https://api.test") as client:
        loop = asyncio.get_running_loop()
        t0 = loop.time()
        rs = await asyncio.gather(*(client.get(f"/{i}") for i in range(5)))
        print([r.text for r in rs], round(loop.time() - t0, 1))
        t0 = loop.time()
        for i in range(5):
            await client.get(f"/{i}")
        print(round(loop.time() - t0, 1))

asyncio.run(main())
```
```text
['/0', '/1', '/2', '/3', '/4'] 0.1
0.5
```

Concurrent: about 0.1s total, results in argument order. Sequential `await` in a loop: about 0.5s (the exact digits vary a little by machine). Same client, same requests, five times slower, which is the most common reason an "async" scraper is not faster than a sync one.

## Sync and async share one API

`httpx.Client` is the blocking twin (same methods, no `await`). Use it in scripts, Django/Flask views and anywhere there is no event loop. Never call the sync client inside a coroutine: it blocks the loop exactly like `time.sleep` (see the blocking-calls lesson).

```knowledge-check
{
  "questions": [
    {
      "id": "httpx-q1",
      "type": "mcq",
      "prompt": "Why is `async with httpx.AsyncClient() as client:` around the whole batch preferable to a new client per request?",
      "options": [
        {
          "id": "a",
          "text": "It is required for await to work"
        },
        {
          "id": "b",
          "text": "One client reuses pooled connections and is closed cleanly; a client per request wastes connections and leaks them if never closed"
        },
        {
          "id": "c",
          "text": "It makes requests run in parallel threads"
        },
        {
          "id": "d",
          "text": "It disables timeouts"
        }
      ],
      "correct": "b",
      "explanation": "The client owns the connection pool. Sharing one gives keep-alive and TLS reuse; creating one per call defeats that and can leak sockets."
    },
    {
      "id": "httpx-q2",
      "type": "mcq",
      "prompt": "Five `await client.get(...)` calls each take 0.1s. Done in a for-loop with await vs `await asyncio.gather(*(client.get(...) for ...))`, the totals are about:",
      "options": [
        {
          "id": "a",
          "text": "0.5s and 0.1s"
        },
        {
          "id": "b",
          "text": "0.1s and 0.5s"
        },
        {
          "id": "c",
          "text": "0.5s and 0.5s"
        },
        {
          "id": "d",
          "text": "0.1s and 0.1s"
        }
      ],
      "correct": "a",
      "explanation": "A loop awaits each request before starting the next (sequential). gather starts them all and lets the waits overlap, so total time is about the slowest single request."
    },
    {
      "id": "httpx-q3",
      "type": "mcq",
      "prompt": "What is `httpx.MockTransport` used for?",
      "options": [
        {
          "id": "a",
          "text": "Throttling real network traffic"
        },
        {
          "id": "b",
          "text": "Answering requests in-process from a handler function, which makes client code testable without network access or patching"
        },
        {
          "id": "c",
          "text": "Encrypting requests"
        },
        {
          "id": "d",
          "text": "Retrying failed requests"
        }
      ],
      "correct": "b",
      "explanation": "MockTransport takes a function (sync or async) that receives the Request and returns a Response, so the full client code path runs against fake responses."
    }
  ]
}
```
