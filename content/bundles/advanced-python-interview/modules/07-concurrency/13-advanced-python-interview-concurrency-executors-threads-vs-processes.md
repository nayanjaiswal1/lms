---
kind: lesson
stable_key: advanced-python-interview/concurrency/executors-threads-vs-processes
course: advanced-python-interview
section: concurrency
section_title: Concurrency & Parallelism
section_position: 7
section_group: Advanced
title: '`concurrent.futures`: One Pool API for Threads and Processes'
position: 13
estimated_minutes: 15
source:
  - python-concurrency.md
---

The Multithreading lesson introduced `ThreadPoolExecutor`. Its sibling `ProcessPoolExecutor` has the identical API, so moving from I/O-bound to CPU-bound work is a one-word change. This lesson shows the swap, how to collect results and errors, and the rule for choosing a tool.

## Same API, different workers

```python
from concurrent.futures import ThreadPoolExecutor, ProcessPoolExecutor
import time

def fetch(url):
    time.sleep(0.5)            # stands in for a network wait: the GIL is released
    return f"fetched {url}"

def crunch(n):
    return sum(i * i for i in range(n))   # pure computation: holds the GIL

if __name__ == "__main__":     # required for process pools on spawn platforms (Windows/macOS)
    urls = ["a", "b", "c", "d"]

    with ThreadPoolExecutor(max_workers=4) as ex:      # I/O-bound -> threads
        print(list(ex.map(fetch, urls)))

    with ProcessPoolExecutor(max_workers=2) as ex:     # CPU-bound -> processes
        print(list(ex.map(crunch, [10**6, 10**6, 10**6, 10**6])))
```

`map` returns results in **input order**, not completion order. Both executors are context managers: leaving the `with` block waits for all work and shuts the workers down.

Processes bypass the GIL because each worker has its own interpreter, but arguments and return values must be picklable, and starting workers costs far more than starting threads. For tiny tasks the process pool can be slower than a plain loop.

```knowledge-check
{
  "questions": [
    {
      "id": "concurrency-executors-same-api-q1",
      "type": "mcq",
      "prompt": "You have a ThreadPoolExecutor job that is now CPU-bound (hashing large files). What is the smallest correct change?",
      "options": [
        { "id": "a", "text": "Swap ThreadPoolExecutor for ProcessPoolExecutor; the rest of the code stays the same" },
        { "id": "b", "text": "Increase max_workers on the thread pool until it is fast enough" },
        { "id": "c", "text": "Wrap the work in asyncio.gather" },
        { "id": "d", "text": "Call time.sleep(0) inside the function to release the GIL" }
      ],
      "correct": "a",
      "explanation": "CPU-bound Python code holds the GIL, so more threads don't help. ProcessPoolExecutor shares the API but runs workers in separate interpreters, giving real parallelism."
    },
    {
      "id": "concurrency-executors-same-api-q2",
      "type": "mcq",
      "prompt": "Why is `if __name__ == \"__main__\":` needed around a ProcessPoolExecutor on Windows/macOS?",
      "options": [
        { "id": "a", "text": "Workers re-import the main module (spawn), so unguarded pool creation would recursively start new pools" },
        { "id": "b", "text": "It makes the pool use more CPU cores" },
        { "id": "c", "text": "It is only a style convention with no runtime effect" },
        { "id": "d", "text": "It stops the GIL from being acquired" }
      ],
      "correct": "a",
      "explanation": "With the spawn start method each worker imports the main module. Without the guard, that import would create another pool, which fails or recurses."
    }
  ]
}
```

## `submit`, `Future` and `as_completed`

Use `submit` when you want results as they finish or per-task error handling:

```python
from concurrent.futures import ThreadPoolExecutor, as_completed
import time

def job(n):
    time.sleep(0.3 * (3 - n))   # later jobs finish first
    if n == 1:
        raise ValueError("bad input 1")
    return n * 10

with ThreadPoolExecutor(max_workers=3) as ex:
    futures = {ex.submit(job, n): n for n in range(3)}
    for fut in as_completed(futures):          # completion order, not submit order
        n = futures[fut]
        try:
            print(n, "->", fut.result())       # re-raises the worker's exception here
        except ValueError as e:
            print(n, "failed:", e)
```

An exception inside a worker is stored on the `Future` and only surfaces when you call `.result()` (or `.exception()`). With `ex.map`, it is raised when you iterate to that item. Dropping the futures without reading them silently loses the error.

```knowledge-check
{
  "questions": [
    {
      "id": "concurrency-executors-submit-q1",
      "type": "mcq",
      "prompt": "Where does an exception raised inside a worker submitted with ex.submit(...) surface?",
      "options": [
        { "id": "a", "text": "When you call .result() on the returned Future" },
        { "id": "b", "text": "Immediately in the main thread at submit time" },
        { "id": "c", "text": "Nowhere; worker exceptions are always swallowed" },
        { "id": "d", "text": "Only when the executor is garbage collected" }
      ],
      "correct": "a",
      "explanation": "The exception is stored on the Future and re-raised by .result(). If you never read the Future, the error is lost."
    }
  ]
}
```

## Choosing the tool

| Workload | Best tool | Why |
|---|---|---|
| I/O-bound, blocking libraries | `ThreadPoolExecutor` / `threading` | The GIL is released while waiting |
| I/O-bound, many thousands of connections | `asyncio` | One thread, no per-task OS thread cost |
| CPU-bound | `ProcessPoolExecutor` / `multiprocessing` | Separate interpreters, no shared GIL |
| "Just run this function over an iterable" | `concurrent.futures` | Handles worker lifecycle and result collection |

Inside async code, push blocking or CPU work off the event loop with `asyncio.to_thread` or `loop.run_in_executor(process_pool, ...)` (see the blocking-calls lesson).

## Key takeaways

- `ThreadPoolExecutor` and `ProcessPoolExecutor` share one API; pick by workload, not by habit.
- `map` keeps input order; `as_completed` gives completion order.
- Errors live on the `Future` until you read the result.
- Process pools need picklable arguments, a `__main__` guard, and tasks big enough to repay the startup cost.

```knowledge-check
{
  "questions": [
    {
      "id": "concurrency-executors-choose-q1",
      "type": "mcq",
      "prompt": "Which workload is the best fit for ProcessPoolExecutor?",
      "options": [
        { "id": "a", "text": "Resizing 500 large images" },
        { "id": "b", "text": "Calling 500 REST endpoints" },
        { "id": "c", "text": "Reading 500 rows one at a time from a remote database" },
        { "id": "d", "text": "Waiting on 500 websocket messages" }
      ],
      "correct": "a",
      "explanation": "Image resizing is CPU-bound, so separate processes give real parallelism. The other options are I/O waits where threads or asyncio are cheaper."
    }
  ]
}
```
