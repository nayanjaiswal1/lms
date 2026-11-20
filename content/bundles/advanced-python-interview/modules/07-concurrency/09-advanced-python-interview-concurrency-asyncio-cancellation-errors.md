---
kind: lesson
stable_key: advanced-python-interview/concurrency/asyncio-cancellation-errors
course: advanced-python-interview
section: concurrency
section_title: Concurrency & Parallelism
section_position: 7
section_group: Advanced
title: Cancellation, Timeouts & Error Handling
position: 9
estimated_minutes: 20
source:
  - python-docs/library/asyncio-task.html
---

Most async bugs in production are not about the happy path; they are about what happens when a task is cancelled, times out or raises while its siblings are still running. Every snippet below is runnable, and the output shown is what Python 3.12+ prints.

## How cancellation works

`task.cancel()` does not kill a task. It requests cancellation: at the task's next suspension point a `CancelledError` is raised **inside** it, so `try/finally` and `except` blocks run normally. A task can only be cancelled while it is suspended on an `await`.

```python
import asyncio

async def worker():
    try:
        await asyncio.sleep(10)
    except asyncio.CancelledError:
        print("cleanup")
        raise
    finally:
        print("finally")

async def main():
    t = asyncio.create_task(worker())
    await asyncio.sleep(0)
    t.cancel()
    try:
        await t
    except asyncio.CancelledError:
        print("main saw cancel")
    print(t.cancelled(), t.done())

asyncio.run(main())
```
```text
cleanup
finally
main saw cancel
True True
```

The worker's `except` runs first (`cleanup`), re-raises, then `finally` runs. Awaiting a cancelled task raises `CancelledError` in the awaiter too, which is why `main saw cancel` prints. The rule: **always re-raise `CancelledError`**. Swallowing it makes the task impossible to cancel, and breaks `timeout`, `TaskGroup` and `asyncio.run` shutdown.

```knowledge-check
{
  "questions": [
    {
      "id": "asyncio-cancel-q1",
      "type": "mcq",
      "prompt": "Inside a task, `except asyncio.CancelledError: print('cancelled')` runs but does NOT re-raise. What is the consequence?",
      "options": [
        {
          "id": "a",
          "text": "Nothing, the task still ends as cancelled"
        },
        {
          "id": "b",
          "text": "The task finishes normally and `t.cancelled()` is False, so timeouts and TaskGroups cannot reliably stop it"
        },
        {
          "id": "c",
          "text": "A RuntimeError is raised"
        },
        {
          "id": "d",
          "text": "The event loop crashes"
        }
      ],
      "correct": "b",
      "explanation": "Swallowing CancelledError turns the cancellation into a normal return. The caller's cancel request is lost, which breaks asyncio.timeout, TaskGroup and orderly shutdown. Clean up, then re-raise."
    },
    {
      "id": "asyncio-cancel-q2",
      "type": "mcq",
      "prompt": "In the worker example, what are `t.cancelled()` and `t.done()` after `await t` raised CancelledError?",
      "options": [
        {
          "id": "a",
          "text": "False, True"
        },
        {
          "id": "b",
          "text": "True, True"
        },
        {
          "id": "c",
          "text": "True, False"
        },
        {
          "id": "d",
          "text": "False, False"
        }
      ],
      "correct": "b",
      "explanation": "A task that ended by cancellation is both done and cancelled."
    }
  ]
}
```

## Timeouts

```python
import asyncio

async def slow():
    await asyncio.sleep(5)

async def main():
    try:
        async with asyncio.timeout(0.1):
            await slow()
    except TimeoutError:
        print("timed out")
    try:
        await asyncio.wait_for(slow(), 0.1)
    except TimeoutError:
        print("wait_for timed out")

asyncio.run(main())
```
```text
timed out
wait_for timed out
```

Both cancel the inner work when time runs out and surface it as the builtin `TimeoutError` (3.11+; before that it was `asyncio.TimeoutError`). Prefer `asyncio.timeout()` (3.11+): it wraps a whole block, not just one awaitable. A timeout is just a cancellation delivered by the loop, so the same re-raise rule applies.

`asyncio.shield` protects an inner task from the *outer* cancellation:

```python
import asyncio

async def child():
    try:
        await asyncio.sleep(1)
        return "finished"
    except asyncio.CancelledError:
        print("child cancelled")
        raise

async def main():
    t = asyncio.create_task(child())
    await asyncio.sleep(0)
    try:
        await asyncio.wait_for(asyncio.shield(t), 0.1)
    except TimeoutError:
        print("timeout, cancelled?", t.cancelled())
    print(await t)

asyncio.run(main())
```
```text
timeout, cancelled? False
finished
```

`wait_for` timed out and cancelled the shield wrapper, but the inner `child` kept running: `t.cancelled()` is `False` and `child cancelled` never prints. The later `await t` simply waits out the remaining second and returns `"finished"`. Use `shield` for work that must complete, such as committing a transaction, even if the caller gives up waiting.

```knowledge-check
{
  "questions": [
    {
      "id": "asyncio-cancel-q3",
      "type": "mcq",
      "prompt": "`await asyncio.wait_for(asyncio.shield(t), 0.1)` times out while `t` is still running. What happens to `t`?",
      "options": [
        {
          "id": "a",
          "text": "t is cancelled"
        },
        {
          "id": "b",
          "text": "t keeps running; only the wait on it was cancelled"
        },
        {
          "id": "c",
          "text": "t is paused until resumed"
        },
        {
          "id": "d",
          "text": "t raises TimeoutError"
        }
      ],
      "correct": "b",
      "explanation": "shield makes the outer await cancellable without propagating the cancellation to the inner task, so t continues. You can still await t later to get its result."
    }
  ]
}
```

## Errors in `gather`

By default the **first exception propagates to the awaiter, and the other awaitables keep running** (they are not cancelled):

```python
import asyncio

async def boom():
    await asyncio.sleep(0.1)
    raise ValueError("boom")

async def slow():
    try:
        await asyncio.sleep(1)
        print("slow done")
    except asyncio.CancelledError:
        print("slow cancelled")
        raise

async def main():
    try:
        await asyncio.gather(boom(), slow())
    except ValueError as e:
        print("caught", e)
    await asyncio.sleep(1.2)
    print("end")

asyncio.run(main())
```
```text
caught boom
slow done
end
```

`caught boom` prints at 0.1s, but `slow` was never cancelled and still prints `slow done` at 1s. If you want the opposite, collect everything instead:

```python
import asyncio

async def boom():
    raise ValueError("boom")

async def ok():
    return "ok"

async def main():
    print(await asyncio.gather(boom(), ok(), return_exceptions=True))

asyncio.run(main())
```
```text
[ValueError('boom'), 'ok']
```

With `return_exceptions=True`, exceptions are returned as values in argument order, so one failure cannot hide the other results.

## `TaskGroup`: structured concurrency (3.11+)

A `TaskGroup` guarantees that every task started inside the `async with` block is finished before the block exits. If one task fails, the **siblings are cancelled** and the errors are raised together as an `ExceptionGroup`, caught with `except*`.

```python
import asyncio

async def a():
    await asyncio.sleep(0.1)
    raise ValueError("a")

async def b():
    try:
        await asyncio.sleep(0.2)
        print("b finished")
    except asyncio.CancelledError:
        print("b cancelled")
        raise

async def main():
    try:
        async with asyncio.TaskGroup() as tg:
            tg.create_task(a())
            tg.create_task(b())
    except* ValueError as eg:
        print("group:", [str(e) for e in eg.exceptions])
    print("end")

asyncio.run(main())
```
```text
b cancelled
group: ['a']
end
```

Compare with `gather`: the failure cancels `b` (`b cancelled`; `b finished` never prints), the block waits for it to unwind, and only then does the `except*` handler run. That makes `TaskGroup` the right default for "all or nothing" fan-out.

```knowledge-check
{
  "questions": [
    {
      "id": "asyncio-cancel-q4",
      "type": "mcq",
      "prompt": "With plain `await asyncio.gather(boom(), slow())` where boom raises after 0.1s and slow sleeps 1s, is slow cancelled?",
      "options": [
        {
          "id": "a",
          "text": "Yes, gather cancels all siblings on the first error"
        },
        {
          "id": "b",
          "text": "No, the exception propagates immediately but slow keeps running in the background"
        },
        {
          "id": "c",
          "text": "Only if return_exceptions=True"
        },
        {
          "id": "d",
          "text": "Only if slow is a Task"
        }
      ],
      "correct": "b",
      "explanation": "gather does not cancel the other awaitables when one fails (unlike TaskGroup). The awaiter gets the exception right away while the remaining work carries on."
    },
    {
      "id": "asyncio-cancel-q5",
      "type": "mcq",
      "prompt": "`await asyncio.gather(boom(), ok(), return_exceptions=True)` where boom raises ValueError('boom') and ok returns 'ok'. What is the result?",
      "options": [
        {
          "id": "a",
          "text": "Raises ValueError"
        },
        {
          "id": "b",
          "text": "[ValueError('boom'), 'ok']"
        },
        {
          "id": "c",
          "text": "['ok']"
        },
        {
          "id": "d",
          "text": "[None, 'ok']"
        }
      ],
      "correct": "b",
      "explanation": "With return_exceptions=True failures are returned in place, preserving argument order."
    },
    {
      "id": "asyncio-cancel-q6",
      "type": "mcq",
      "prompt": "Which statement about `TaskGroup` is correct?",
      "options": [
        {
          "id": "a",
          "text": "It collects results like gather"
        },
        {
          "id": "b",
          "text": "When one task fails, the others are cancelled and the errors surface as an ExceptionGroup"
        },
        {
          "id": "c",
          "text": "It ignores exceptions from tasks"
        },
        {
          "id": "d",
          "text": "It only works with return_exceptions=True"
        }
      ],
      "correct": "b",
      "explanation": "TaskGroup implements structured concurrency: no task outlives the block, a failure cancels siblings, and multiple errors are bundled in an ExceptionGroup handled with except*."
    }
  ]
}
```
