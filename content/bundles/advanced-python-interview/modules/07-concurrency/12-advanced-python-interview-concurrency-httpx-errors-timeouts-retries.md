---
kind: lesson
stable_key: advanced-python-interview/concurrency/httpx-errors-timeouts-retries
course: advanced-python-interview
section: concurrency
section_title: Concurrency & Parallelism
section_position: 7
section_group: Advanced
title: '`httpx`: Errors, Timeouts, Retries & Limits'
position: 12
estimated_minutes: 20
source:
  - python-httpx.org
---

Network code fails in three different ways: the server answers with an error status, the request never completes (timeout, connection reset), or your code gives up. `httpx` keeps these separate, and interviews probe whether you do.

## Status codes do not raise by default

A `404` or `503` is a successful *HTTP exchange*, so `httpx` returns the response. You opt in to exceptions with `raise_for_status()`:

```python
import httpx

def handler(request):
    if request.url.path == "/missing":
        return httpx.Response(404, json={"error": "nope"})
    return httpx.Response(200, json={"ok": True})

with httpx.Client(transport=httpx.MockTransport(handler), base_url="https://api.test") as c:
    r = c.get("/missing")
    print(r.status_code, r.is_success)
    try:
        r.raise_for_status()
    except httpx.HTTPStatusError as e:
        print(type(e).__name__, e.response.status_code)
```
```text
404 False
HTTPStatusError 404
```

`r.is_success` is true for 2xx. `HTTPStatusError` carries the `response`, so the handler can read the error body.

## The exception hierarchy

```python
import asyncio
import httpx

def handler(request):
    raise httpx.ConnectTimeout("connect timed out", request=request)

async def main():
    async with httpx.AsyncClient(transport=httpx.MockTransport(handler)) as c:
        try:
            await c.get("https://api.test/x")
        except httpx.TimeoutException as e:
            print("timeout:", type(e).__name__)
        except httpx.HTTPError:
            print("other")

asyncio.run(main())
print(issubclass(httpx.ConnectTimeout, httpx.TimeoutException), issubclass(httpx.HTTPStatusError, httpx.HTTPError), issubclass(httpx.TimeoutException, httpx.TransportError))
```
```text
timeout: ConnectTimeout
True True True
```

All errors derive from `httpx.HTTPError`. Below it, `TransportError` (the request failed to complete: `TimeoutException` and its `ConnectTimeout`/`ReadTimeout`/`WriteTimeout`/`PoolTimeout`, `ConnectError`, ...) and `HTTPStatusError` (only raised by `raise_for_status`). Catch the narrowest class you can handle: retry on timeouts, surface 4xx to the caller.

## Timeouts: the default is 5 seconds, not forever

Unlike `requests`, `httpx` applies a default timeout of 5s to connect, read, write and pool acquisition separately. Set them per phase with `httpx.Timeout`:

```python
import httpx
r = httpx.Response(200, json={"a": 1})
print(r.headers["content-type"], r.text, r.content)
t = httpx.Timeout(5.0, connect=2.0)
print(t.connect, t.read, t.write, t.pool)
print(httpx.Client().timeout.read, httpx.Client(timeout=None).timeout.read)
```
```text
application/json {"a":1} b'{"a":1}'
2.0 5.0 5.0 5.0
5.0 None
```

`Timeout(5.0, connect=2.0)` sets 5s for everything but connect, which gets 2s. `timeout=None` disables them, which is almost always a bug in production: one hung server then hangs your task forever. Each timeout is *per phase*, not total; to cap a whole call use `asyncio.timeout()` around it.

## Retrying

`httpx` can retry connection failures (`httpx.HTTPTransport(retries=3)`) but not bad status codes. Retrying a 5xx is your logic, and only for requests that are safe to repeat (GET, or idempotent calls with an idempotency key):

```python
import asyncio
import httpx

calls = {"n": 0}

def handler(request):
    calls["n"] += 1
    if calls["n"] < 3:
        return httpx.Response(503)
    return httpx.Response(200, json={"attempt": calls["n"]})

async def fetch_with_retry(client, url, attempts=3):
    for attempt in range(1, attempts + 1):
        r = await client.get(url)
        if r.status_code < 500:
            return r
        print("retry", attempt, r.status_code)
        await asyncio.sleep(0)
    r.raise_for_status()

async def main():
    async with httpx.AsyncClient(transport=httpx.MockTransport(handler)) as c:
        r = await fetch_with_retry(c, "https://api.test/x")
        print(r.json())

asyncio.run(main())
```
```text
retry 1 503
retry 2 503
{'attempt': 3}
```

Real code should also back off between attempts (`await asyncio.sleep(2 ** attempt)` plus jitter) and cap attempts; the `sleep(0)` above only keeps the demo instant.

## Capping concurrency

`gather` over 10,000 URLs opens a connection per request. Combine one client with an `asyncio.Semaphore` (covered in the shared-state lesson) so at most N requests are in flight:

```python
import asyncio
import httpx

active = peak = 0

async def handler(request):
    global active, peak
    active += 1
    peak = max(peak, active)
    await asyncio.sleep(0.05)
    active -= 1
    return httpx.Response(200, text="x")

async def main():
    sem = asyncio.Semaphore(3)
    async with httpx.AsyncClient(transport=httpx.MockTransport(handler)) as c:
        async def get(i):
            async with sem:
                return (await c.get(f"https://api.test/{i}")).status_code
        print(await asyncio.gather(*(get(i) for i in range(8))))
    print("peak", peak)

asyncio.run(main())
```
```text
[200, 200, 200, 200, 200, 200, 200, 200]
peak 3
```

Eight tasks, never more than three requests in the handler at once. The client's own `limits=httpx.Limits(max_connections=...)` bounds the pool too, but tasks beyond it queue and can hit `PoolTimeout`, so the semaphore is the clearer control.

```knowledge-check
{
  "questions": [
    {
      "id": "httpx-q4",
      "type": "mcq",
      "prompt": "`r = await client.get('/missing')` and the server returns 404. What happens?",
      "options": [
        {
          "id": "a",
          "text": "httpx.HTTPStatusError is raised immediately"
        },
        {
          "id": "b",
          "text": "Nothing is raised; r.status_code is 404 until you call r.raise_for_status()"
        },
        {
          "id": "c",
          "text": "The request is retried automatically"
        },
        {
          "id": "d",
          "text": "r is None"
        }
      ],
      "correct": "b",
      "explanation": "HTTP error statuses are valid responses. Only raise_for_status() turns them into HTTPStatusError."
    },
    {
      "id": "httpx-q5",
      "type": "mcq",
      "prompt": "What does this print?\n\ntry:\n    raise httpx.ConnectTimeout('x', request=req)\nexcept httpx.TimeoutException:\n    print('timeout')\nexcept httpx.HTTPError:\n    print('other')",
      "options": [
        {
          "id": "a",
          "text": "other"
        },
        {
          "id": "b",
          "text": "timeout"
        },
        {
          "id": "c",
          "text": "Nothing, it propagates"
        },
        {
          "id": "d",
          "text": "TypeError"
        }
      ],
      "correct": "b",
      "explanation": "ConnectTimeout is a subclass of TimeoutException, which is a TransportError and therefore an HTTPError. The first matching except clause wins, so 'timeout' prints."
    },
    {
      "id": "httpx-q6",
      "type": "mcq",
      "prompt": "What is httpx's default timeout if you pass nothing?",
      "options": [
        {
          "id": "a",
          "text": "No timeout"
        },
        {
          "id": "b",
          "text": "5 seconds for each of connect, read, write and pool"
        },
        {
          "id": "c",
          "text": "30 seconds total"
        },
        {
          "id": "d",
          "text": "1 second"
        }
      ],
      "correct": "b",
      "explanation": "httpx defaults to a 5s timeout per phase. Passing timeout=None disables it, which risks hanging forever on an unresponsive server."
    },
    {
      "id": "httpx-q7",
      "type": "mcq",
      "prompt": "Eight tasks call `async with sem: await client.get(...)` with `Semaphore(3)`. What is the maximum number of requests in flight?",
      "options": [
        {
          "id": "a",
          "text": "8"
        },
        {
          "id": "b",
          "text": "3"
        },
        {
          "id": "c",
          "text": "1"
        },
        {
          "id": "d",
          "text": "5"
        }
      ],
      "correct": "b",
      "explanation": "The semaphore admits three tasks at a time into the block; the other five wait their turn."
    }
  ]
}
```
