---
kind: lesson
stable_key: advanced-python-interview/internals/gc-tuning-del-and-leak-hunting
course: advanced-python-interview
section: internals
section_title: Memory & the Interpreter
section_position: 5
section_group: Advanced
title: GC Tuning, __del__ and Leak Hunting
position: 6
estimated_minutes: 15
source:
  - knowledge/backend/python/python-internals.md
---

Builds on the reference-counting and cycle-collection lessons in this section. This one covers the knobs (`gc` thresholds and generations), why `__del__` is not cleanup, and how to find and profile problems.

## Generations and `gc` thresholds

Reference counting frees most objects immediately. The cyclic collector handles the rest and is **generational**: new objects start in generation 0; survivors move to 1, then 2. Younger generations are collected more often because most objects die young. `gc.get_threshold()` returns the trigger counts; the classic defaults are `(700, 10, 10)`: collect gen 0 when allocations minus deallocations exceed 700, gen 1 after 10 gen-0 collections, gen 2 after 10 gen-1 collections. Recent CPython versions changed the collector internals, so treat the numbers as version-dependent and print them on your target interpreter.

```python
import gc

print(gc.get_threshold())      # e.g. (700, 10, 10) on classic CPython; check your version
print(gc.get_count())          # current counters per generation
print(gc.isenabled())          # True

gc.disable()                   # only if you manage cycles yourself (e.g. short batch job)
print(gc.isenabled())          # False
gc.enable()
print(gc.collect() >= 0)       # force a full collection; returns number of unreachable objects found
```

Disabling the collector is a deliberate trade for latency-sensitive or short-lived processes (no cycle pauses) that risks unbounded growth if cycles are created. Reference counting still works with the collector disabled.

```knowledge-check
{ "questions": [
    { "id": "advanced-python-interview-internals-gc-tuning-generations-q1", "type": "mcq",
      "prompt": "Why are younger generations collected more often than older ones?",
      "options": [
        {"id": "a", "text": "Most objects die young, so scanning young objects frees the most memory per unit of work"},
        {"id": "b", "text": "Older objects cannot be freed"},
        {"id": "c", "text": "Young objects are larger"},
        {"id": "d", "text": "Reference counting only works on old objects"}
      ],
      "correct": "a",
      "explanation": "The generational hypothesis: collect the young generation often and cheaply, and promote survivors to rarely scanned older generations." },
    { "id": "advanced-python-interview-internals-gc-tuning-generations-q2", "type": "mcq",
      "prompt": "After gc.disable(), what still frees objects?",
      "options": [
        {"id": "a", "text": "Nothing, memory is never freed"},
        {"id": "b", "text": "Reference counting still frees objects whose count hits zero; only cyclic garbage is left uncollected"},
        {"id": "c", "text": "The OS reclaims objects immediately"},
        {"id": "d", "text": "Only gen 2 collection runs"}
      ],
      "correct": "b",
      "explanation": "gc controls the cycle detector; refcounting is independent and always active in CPython." }
] }
```

## `__del__`: not a destructor you can rely on

`__del__` runs when an object is about to be finalized. Pitfalls: it may run late or at interpreter shutdown (module globals may already be torn down), exceptions inside it are printed and ignored, and resurrecting `self` is possible. Since Python 3.4 (PEP 442) objects with `__del__` that sit in reference cycles **can** be collected (earlier they leaked in `gc.garbage`), but timing is still unspecified. Release resources with `with` / `try`-`finally` / `weakref.finalize`, not `__del__`.

```python
import weakref


class Resource:
    def __init__(self, name):
        self.name = name


def cleanup(name):
    print("cleaned", name)


r = Resource("db")
weakref.finalize(r, cleanup, r.name)   # runs when r is collected, not tied to __del__ quirks
del r                                  # cleaned db
```

```knowledge-check
{ "questions": [
    { "id": "advanced-python-interview-internals-gc-tuning-del-q1", "type": "mcq",
      "prompt": "What changed for objects with __del__ in reference cycles in Python 3.4 (PEP 442)?",
      "options": [
        {"id": "a", "text": "They can now be collected instead of being stuck in gc.garbage"},
        {"id": "b", "text": "__del__ is guaranteed to run immediately"},
        {"id": "c", "text": "__del__ was removed"},
        {"id": "d", "text": "They are never freed"}
      ],
      "correct": "a",
      "explanation": "PEP 442 made finalization of cyclic garbage safe, but when __del__ runs is still not guaranteed." },
    { "id": "advanced-python-interview-internals-gc-tuning-del-q2", "type": "mcq",
      "prompt": "What is the recommended way to release a file or connection deterministically?",
      "options": [
        {"id": "a", "text": "Put the close call in __del__"},
        {"id": "b", "text": "A context manager (with) or try/finally"},
        {"id": "c", "text": "Call gc.collect() everywhere"},
        {"id": "d", "text": "Set the variable to None and hope"}
      ],
      "correct": "b",
      "explanation": "with/try-finally runs at a defined point; __del__ timing is unspecified." }
] }
```

## Finding leaks and profiling

A Python "leak" is almost always objects still referenced: a growing module-level list or dict, an unbounded cache, closures or callbacks holding big objects, or lingering exception tracebacks. Tools:

- `sys.getrefcount(obj)` shows the count (one higher than expected because the argument itself holds a reference).
- `gc.get_objects()` / `tracemalloc` show what is alive and where it was allocated.
- `objgraph` (third-party) answers "what is holding this object": `objgraph.show_growth()`, `objgraph.show_backrefs(obj)`.
- For CPU: `cProfile` (function level), `line_profiler` (line level, third-party), `py-spy` for a running process.
- To go faster: vectorize with NumPy, JIT with Numba (`@njit`), compile hot loops with Cython, use `multiprocessing` for CPU-bound work and `asyncio` for I/O-bound work.

```bash
pip install objgraph line_profiler
python -m cProfile -s cumtime app.py | head -20
kernprof -l -v app.py          # needs @profile on the functions to inspect
```

```python
import sys
import tracemalloc

x = []
print(sys.getrefcount(x))              # 2: the name x plus the argument

tracemalloc.start()
data = [bytes(1000) for _ in range(1000)]
current, peak = tracemalloc.get_traced_memory()
print(current > 900_000)               # True: about 1 MB tracked
```

```knowledge-check
{ "questions": [
    { "id": "advanced-python-interview-internals-gc-tuning-leaks-q1", "type": "mcq",
      "prompt": "Why does sys.getrefcount(x) report one more than the number of names you hold?",
      "options": [
        {"id": "a", "text": "The function argument temporarily holds a reference"},
        {"id": "b", "text": "Python always counts objects twice"},
        {"id": "c", "text": "The garbage collector holds one"},
        {"id": "d", "text": "It is a bug"}
      ],
      "correct": "a",
      "explanation": "Passing x as an argument creates a temporary reference for the duration of the call." },
    { "id": "advanced-python-interview-internals-gc-tuning-leaks-q2", "type": "mcq",
      "prompt": "A long-running service's memory keeps growing. What is the most likely cause?",
      "options": [
        {"id": "a", "text": "A global list, dict or cache that keeps references to objects forever"},
        {"id": "b", "text": "Python never frees memory"},
        {"id": "c", "text": "Too many local variables"},
        {"id": "d", "text": "The GC is enabled"}
      ],
      "correct": "a",
      "explanation": "Reachable objects are never collected; look for unbounded containers and use objgraph or tracemalloc to find the holder." },
    { "id": "advanced-python-interview-internals-gc-tuning-leaks-q3", "type": "mcq",
      "prompt": "Which fits a CPU-bound numeric loop best?",
      "options": [
        {"id": "a", "text": "asyncio"},
        {"id": "b", "text": "NumPy vectorization, Numba, Cython or multiprocessing"},
        {"id": "c", "text": "More threads under the GIL"},
        {"id": "d", "text": "gc.disable()"}
      ],
      "correct": "b",
      "explanation": "asyncio and threads help I/O-bound work; CPU-bound work needs compiled/vectorized code or separate processes." }
] }
```

## Key takeaways

- `gc.get_threshold()` (classically `(700, 10, 10)`) controls generational collection; `gc.disable()` leaves refcounting intact but stops cycle collection.
- `__del__` timing is unspecified (PEP 442 only made cyclic finalization safe): use context managers or `weakref.finalize`.
- Leaks are lingering references: find holders with `objgraph`/`tracemalloc`; profile with `cProfile` and `line_profiler`.
- CPU-bound: vectorize, Numba/Cython, `multiprocessing`; I/O-bound: `asyncio`.
