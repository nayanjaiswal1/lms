---
kind: lesson
stable_key: advanced-python-interview/concurrency/asyncio-blocking-shared-state
course: advanced-python-interview
section: concurrency
section_title: Concurrency & Parallelism
section_position: 7
section_group: Advanced
title: Blocking Calls, Shared State & Async Iteration
position: 10
estimated_minutes: 20
source:
  - python-docs/library/asyncio-task.html
---

Because `asyncio` is cooperative, its bugs look different from thread bugs: nothing is preempted, so the damage comes from **blocking the loop** and from **yielding in the middle of a read-modify-write**.

## One blocking call freezes everything

The `asyncio` lesson above already covers `await asyncio.sleep` vs `time.sleep`; this adds the output and timing consequences. A coroutine only helps others when it `await`s something that suspends. A plain `time.sleep` (or a CPU loop, or a sync `requests.get`) holds the single thread and nothing else runs:

```python
import asyncio
import time

async def tick(name):
    for i in range(2):
        print(name, i)
        time.sleep(0.1)       # blocks the whole loop
        await asyncio.sleep(0)

async def main():
    await asyncio.gather(tick("A"), tick("B"))

asyncio.run(main())
```
```text
A 0
B 0
A 1
B 1
```

The interleaving still happens (at each `await asyncio.sleep(0)`), but each `time.sleep(0.1)` stalls the entire loop for 0.1s, so the total is about 0.4s, not the 0.1s you would get if both coroutines used `await asyncio.sleep(0.1)`. The *printed order* alone cannot tell you the loop was blocked; only timing can.

The fix for unavoidable blocking calls is to move them off the loop with `asyncio.to_thread` (I/O or C-extension code that releases the GIL) or `loop.run_in_executor` with a process pool (CPU-bound work):

```python
import asyncio
import time

def blocking():
    time.sleep(0.2)
    return "done"

async def main():
    t0 = time.perf_counter()
    r = await asyncio.gather(asyncio.to_thread(blocking), asyncio.to_thread(blocking))
    print(r, round(time.perf_counter() - t0, 1))

asyncio.run(main())
```
```text
['done', 'done'] 0.2
```

Two 0.2s blocking calls finish in ~0.2s in total because each runs on its own worker thread while the loop stays free.

```knowledge-check
{
  "questions": [
    {
      "id": "asyncio-blocking-q1",
      "type": "mcq",
      "prompt": "Two coroutines each call `time.sleep(1)` (not await asyncio.sleep) and are run with asyncio.gather. About how long does it take?",
      "options": [
        {
          "id": "a",
          "text": "~1 second"
        },
        {
          "id": "b",
          "text": "~2 seconds"
        },
        {
          "id": "c",
          "text": "~0.5 seconds"
        },
        {
          "id": "d",
          "text": "It deadlocks"
        }
      ],
      "correct": "b",
      "explanation": "time.sleep blocks the only thread, so the coroutines run strictly one after the other: 2 seconds. With await asyncio.sleep(1) the sleeps would overlap and take ~1 second."
    },
    {
      "id": "asyncio-blocking-q2",
      "type": "mcq",
      "prompt": "Which is the right tool to run a blocking `requests.get` from inside a coroutine without freezing the loop?",
      "options": [
        {
          "id": "a",
          "text": "await requests.get(...)"
        },
        {
          "id": "b",
          "text": "await asyncio.to_thread(requests.get, url)"
        },
        {
          "id": "c",
          "text": "asyncio.sleep(0) before the call"
        },
        {
          "id": "d",
          "text": "Wrap it in async def; that makes it non-blocking"
        }
      ],
      "correct": "b",
      "explanation": "to_thread runs the sync function on a worker thread and gives you an awaitable. Marking a function async does not make the code inside it non-blocking."
    }
  ]
}
```

## Single-threaded does not mean race-free

Between two `await`s your code is atomic. But any `await` is a point where another task may run, so a read-modify-write that spans an `await` can lose updates:

```python
import asyncio

counter = 0

async def inc():
    global counter
    for _ in range(3):
        v = counter
        await asyncio.sleep(0)   # yield between read and write
        counter = v + 1

async def main():
    await asyncio.gather(inc(), inc())
    print(counter)

asyncio.run(main())
```
```text
3
```

Each `inc` reads `counter`, yields, then writes `v + 1`. Both tasks read the same value before either writes, so each round loses one update: 3 instead of 6. Removing the `await` between the read and the write makes it atomic again. When the `await` is unavoidable (an API call between check and update), guard the section with `asyncio.Lock`:

```python
import asyncio

counter = 0
lock = asyncio.Lock()

async def inc():
    global counter
    for _ in range(3):
        async with lock:
            v = counter
            await asyncio.sleep(0)
            counter = v + 1

async def main():
    await asyncio.gather(inc(), inc())
    print(counter)

asyncio.run(main())
```
```text
6
```

Note `asyncio.Lock` is **not** thread-safe and cannot be shared with threads; it only coordinates coroutines inside one loop.

## Limiting concurrency with `Semaphore`

Launching 10,000 requests at once will exhaust sockets or rate limits. (The memory-optimization asyncio lesson uses a semaphore to cap memory; here the focus is the concurrency count.) A `Semaphore(n)` lets at most `n` coroutines inside the `async with` block:

```python
import asyncio

sem = asyncio.Semaphore(2)
active = 0
peak = 0

async def job(i):
    global active, peak
    async with sem:
        active += 1
        peak = max(peak, active)
        await asyncio.sleep(0.1)
        active -= 1
    return i

async def main():
    print(await asyncio.gather(*(job(i) for i in range(5))))
    print("peak", peak)

asyncio.run(main())
```
```text
[0, 1, 2, 3, 4]
peak 2
```

All five tasks are created immediately, but only two are inside the block at any moment (`peak 2`). The result order is still argument order, because that is how `gather` works.

```knowledge-check
{
  "questions": [
    {
      "id": "asyncio-blocking-q3",
      "type": "mcq",
      "prompt": "The lost-update example (two inc() coroutines, 3 iterations each, `await asyncio.sleep(0)` between read and write) prints:",
      "options": [
        {
          "id": "a",
          "text": "6"
        },
        {
          "id": "b",
          "text": "3"
        },
        {
          "id": "c",
          "text": "0"
        },
        {
          "id": "d",
          "text": "It varies run to run"
        }
      ],
      "correct": "b",
      "explanation": "Both tasks read the same counter before either writes, and the loop is deterministic here, so every round loses one increment: the output is reliably 3. Cooperative scheduling makes this reproducible, which is why it is easy to miss in tests and still wrong."
    },
    {
      "id": "asyncio-blocking-q4",
      "type": "mcq",
      "prompt": "With `Semaphore(2)` and five tasks that each hold the semaphore for 0.1s, roughly how long does the whole batch take?",
      "options": [
        {
          "id": "a",
          "text": "0.1s"
        },
        {
          "id": "b",
          "text": "0.3s"
        },
        {
          "id": "c",
          "text": "0.5s"
        },
        {
          "id": "d",
          "text": "0.2s"
        }
      ],
      "correct": "b",
      "explanation": "Tasks run in waves of two: 2 + 2 + 1 = three waves of 0.1s, so about 0.3s."
    }
  ]
}
```

## Async generators and `async for`

An `async def` containing `yield` is an **async generator**. Consume it with `async for` (or an async comprehension). Each step may `await` between items, which is how you stream paginated API results or rows from a DB cursor without loading everything:

```python
import asyncio

async def agen():
    for i in range(3):
        await asyncio.sleep(0)
        yield i

async def main():
    print([x async for x in agen()])
    async for x in agen():
        print(x)

asyncio.run(main())
```
```text
[0, 1, 2]
0
1
2
```

You cannot use a plain `for` on it (`TypeError: 'async_generator' object is not iterable`), and `async for` is only legal inside `async def`. The same split exists for context managers: `async with` calls `__aenter__`/`__aexit__`, which may themselves await (open a connection, flush, close). Write them with `@contextlib.asynccontextmanager`.

```knowledge-check
{
  "questions": [
    {
      "id": "asyncio-blocking-q5",
      "type": "mcq",
      "prompt": "What does `for x in agen()` do when `agen` is an async generator function?",
      "options": [
        {
          "id": "a",
          "text": "Works like a normal generator"
        },
        {
          "id": "b",
          "text": "Raises TypeError because an async generator must be consumed with async for"
        },
        {
          "id": "c",
          "text": "Runs the generator in a thread"
        },
        {
          "id": "d",
          "text": "Returns a list"
        }
      ],
      "correct": "b",
      "explanation": "An async generator object implements __aiter__/__anext__, not __iter__. Use `async for` (or `[x async for x in agen()]`) inside a coroutine."
    },
    {
      "id": "asyncio-blocking-q6",
      "type": "mcq",
      "prompt": "A coroutine does `v = await get_balance(); await save(v + 10)` and two copies run concurrently. What is the risk?",
      "options": [
        {
          "id": "a",
          "text": "None, asyncio is single-threaded"
        },
        {
          "id": "b",
          "text": "Lost update: both can read the same balance before either saves, so guard the sequence with asyncio.Lock (or use an atomic DB update)"
        },
        {
          "id": "c",
          "text": "Deadlock"
        },
        {
          "id": "d",
          "text": "Python raises RuntimeError"
        }
      ],
      "correct": "b",
      "explanation": "Each await is a context-switch point, so check-then-act across awaits is a race even on one thread. Serialize it with a Lock, or better, push the increment into the database as a single atomic statement."
    }
  ]
}
```
