---
kind: lesson
stable_key: advanced-python-interview/concurrency/asyncio-tasks-event-loop
course: advanced-python-interview
section: concurrency
section_title: Concurrency & Parallelism
section_position: 7
section_group: Advanced
title: 'Tasks & the Event Loop: Predicting Output'
position: 8
estimated_minutes: 20
source:
  - python-docs/library/asyncio-task.html
---

The basic `asyncio` lesson shows *how* to write coroutines. Interviews test whether you can predict **what prints, and in what order**, which comes down to three rules about the event loop:

1. A coroutine object does nothing until something drives it (`await`, `create_task`, `gather`, `asyncio.run`).
2. The loop only switches tasks at an `await` that actually suspends. Code between two awaits runs to completion with no interruption.
3. `create_task` *schedules* the task; it starts running the next time the current task yields to the loop, not immediately.

## `create_task` schedules, it does not run

`await asyncio.sleep(0)` is the smallest possible yield: "let everything that is ready run, then resume me". Trace this program (a very common interview question):

```python
import asyncio

async def fire_and_forget():
    try:
        print("child running")
        await asyncio.sleep(1)
        print("child finished")
    except asyncio.CancelledError:
        print("child cancelled")
        raise

async def main():
    print("main start")
    asyncio.create_task(fire_and_forget())
    await asyncio.sleep(0)
    print("main end")

asyncio.run(main())
print("process complete")
```

Walk through it in order:

- `main start` prints. `create_task` queues `fire_and_forget` but does not run it yet.
- `await asyncio.sleep(0)` yields, so the loop starts the child: `child running` prints, then the child hits `sleep(1)` and suspends.
- Control returns to `main`: `main end` prints, and `main` returns.
- `asyncio.run` does not wait for leftover tasks. It **cancels** them, so `CancelledError` is raised inside the child at its `sleep(1)` and `child cancelled` prints. `child finished` never prints.
- Only after `asyncio.run` returns does `process complete` print.

```text
main start
child running
main end
child cancelled
process complete
```

Two lessons hide in there. A task nobody awaits is **not** guaranteed to finish; it dies with the loop. (The separate garbage-collection hazard of untracked tasks is covered in the memory-optimization asyncio lesson, so it is not repeated here.)

```knowledge-check
{
  "questions": [
    {
      "id": "asyncio-tasks-q1",
      "type": "mcq",
      "prompt": "In the fire_and_forget program, what happens if you delete the `await asyncio.sleep(0)` line in `main`?",
      "options": [
        {
          "id": "a",
          "text": "Output is unchanged"
        },
        {
          "id": "b",
          "text": "'child running' never prints: the task is cancelled before it ever got a turn, because main returns without yielding to the loop"
        },
        {
          "id": "c",
          "text": "'child finished' prints after 1 second"
        },
        {
          "id": "d",
          "text": "RuntimeError: task was never awaited"
        }
      ],
      "correct": "b",
      "explanation": "create_task only schedules the child. Without a yield point main prints 'main start', 'main end', returns, and asyncio.run cancels the still-pending task before its first line runs. A task cancelled before it starts never executes its body, so not even its except block runs."
    },
    {
      "id": "asyncio-tasks-q2",
      "type": "mcq",
      "prompt": "Where does 'process complete' appear relative to 'child cancelled', and why?",
      "options": [
        {
          "id": "a",
          "text": "Before it, because asyncio.run returns as soon as main ends"
        },
        {
          "id": "b",
          "text": "After it, because asyncio.run finishes cancelling and cleaning up pending tasks before it returns"
        },
        {
          "id": "c",
          "text": "It never prints because the child re-raised CancelledError"
        },
        {
          "id": "d",
          "text": "They print in random order"
        }
      ],
      "correct": "b",
      "explanation": "asyncio.run cancels leftover tasks and waits for them to finish unwinding before it returns. The child's except block therefore runs inside asyncio.run, and only then does the next line of the script execute. Re-raising CancelledError is correct and does not stop the script."
    }
  ]
}
```

## Order of interleaving

`await some_coroutine()` runs the callee *inline* (no switch happens just by awaiting a coroutine). A task is a separate unit the loop interleaves.

```python
import asyncio

async def job(name):
    print(f"{name} start")
    await asyncio.sleep(0)
    print(f"{name} end")

async def main():
    t = asyncio.create_task(job("A"))
    print("after create_task")
    await job("B")
    await t

asyncio.run(main())
```
```text
after create_task
B start
A start
B end
A end
```

`B` is awaited directly, so it starts right away inside `main`; `A` is only scheduled. When `B` hits `sleep(0)` the loop gives `A` its turn (`A start`), then resumes `B` (`B end`), then `A` (`A end`). The same pattern explains why `print` calls before the first real `await` always come out first.

## `call_soon`, tasks and the ready queue

Callbacks and tasks go through the same FIFO ready queue, in the order they were scheduled:

```python
import asyncio

async def main():
    loop = asyncio.get_running_loop()
    loop.call_soon(print, "call_soon")

    async def c():
        print("task")

    asyncio.create_task(c())
    print("sync")
    await asyncio.sleep(0)
    print("after sleep0")

asyncio.run(main())
```
```text
sync
call_soon
task
after sleep0
```

All the plain synchronous code runs first (`sync`), because nothing has yielded yet. Then the loop drains the queue in scheduling order: the `call_soon` callback, then the task's first step, and finally `main` resumes after `sleep(0)`.

## A coroutine is not a task

```python
import asyncio

async def f():
    return 1

async def main():
    x = f()
    print(type(x).__name__)
    print(await x)
    t = asyncio.create_task(f())
    print(t.done())
    await asyncio.sleep(0)
    print(t.done(), t.result())

asyncio.run(main())
```
```text
coroutine
1
False
True 1
```

Calling `f()` only builds a coroutine object. `create_task` wraps it in a `Task`, which has not started (`done()` is `False`) until the loop gets control. Forgetting to `await` a coroutine produces `RuntimeWarning: coroutine 'f' was never awaited`, and the body never runs.

## `gather` keeps argument order, `as_completed` does not

```python
import asyncio

async def work(n, delay):
    await asyncio.sleep(delay)
    return n

async def main():
    print(await asyncio.gather(work(1, 0.3), work(2, 0.1), work(3, 0.2)))
    done = []
    for fut in asyncio.as_completed([work(1, 0.3), work(2, 0.1), work(3, 0.2)]):
        done.append(await fut)
    print(done)

asyncio.run(main())
```
```text
[1, 2, 3]
[2, 3, 1]
```

`gather` returns results **in the order you passed the awaitables**, regardless of which finished first. `as_completed` yields in **completion order** (shortest delay first). Mixing these up is a classic wrong answer.

```knowledge-check
{
  "questions": [
    {
      "id": "asyncio-tasks-q3",
      "type": "mcq",
      "prompt": "What does this print?\n\nasync def f():\n    print('f')\n\nasync def main():\n    asyncio.create_task(f())\n    print('main')\n    await asyncio.sleep(0)\n\nasyncio.run(main())",
      "options": [
        {
          "id": "a",
          "text": "f then main"
        },
        {
          "id": "b",
          "text": "main then f"
        },
        {
          "id": "c",
          "text": "main only"
        },
        {
          "id": "d",
          "text": "f only"
        }
      ],
      "correct": "b",
      "explanation": "create_task schedules f but does not run it. 'main' prints first (no yield yet); sleep(0) then lets f run and print 'f'."
    },
    {
      "id": "asyncio-tasks-q4",
      "type": "mcq",
      "prompt": "What does `print(await asyncio.gather(work(1, 0.3), work(2, 0.1), work(3, 0.2)))` print when work(n, d) sleeps d seconds then returns n?",
      "options": [
        {
          "id": "a",
          "text": "[2, 3, 1]"
        },
        {
          "id": "b",
          "text": "[1, 2, 3]"
        },
        {
          "id": "c",
          "text": "[3, 2, 1]"
        },
        {
          "id": "d",
          "text": "The order is unpredictable"
        }
      ],
      "correct": "b",
      "explanation": "gather returns results positionally, matching the order of the arguments, no matter which coroutine finishes first. Use as_completed if you want completion order."
    },
    {
      "id": "asyncio-tasks-q5",
      "type": "mcq",
      "prompt": "After `x = f()` where `async def f(): return 1`, what is true?",
      "options": [
        {
          "id": "a",
          "text": "x is 1"
        },
        {
          "id": "b",
          "text": "x is a coroutine object and f's body has not run yet"
        },
        {
          "id": "c",
          "text": "x is a Task that is already running"
        },
        {
          "id": "d",
          "text": "x is a Future with result 1"
        }
      ],
      "correct": "b",
      "explanation": "Calling an async function never runs its body; it returns a coroutine object. It only runs when awaited or wrapped in a task."
    }
  ]
}
```
