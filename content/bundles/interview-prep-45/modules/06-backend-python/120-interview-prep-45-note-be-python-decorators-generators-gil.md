---
kind: lesson
stable_key: interview-prep-45/note-be-python-decorators-generators-gil
course: interview-prep-45
section: backend-python
section_title: Python
section_position: 6
section_group: Backend
title: 'Notes: Decorators, Generator Protocol, Concurrency Choice and Object Gotchas'
position: 120
estimated_minutes: 25
source:
  - learning/interview-prep-60days/day54-python-fundamentals.md
---

"Functions Deep Dive" covers closures, context managers, basic generators, LEGB and the mutable default trap; "How Python Runs Your Code" covers reference counting and why the GIL exists; the stdlib lesson names `lru_cache`, `islice` and `concurrent.futures`. This note adds what those lessons leave out: how decorators are actually built (plain, parameterised, class-based), a memoize-with-LRU decorator and the argument-normalisation trap inside it, the two-way generator protocol (`send`, `yield from`), a decision table for threads vs asyncio vs processes, and the object-model questions that come up next (`__new__` vs `__init__`, `__slots__`, late binding, `is` vs `==`).

## Decorators: three shapes

`@deco` above a `def` is only sugar for `f = deco(f)`. The wrapper is a closure over the original function.

```python
import functools

def log_calls(func):
    @functools.wraps(func)            # copies __name__, __doc__, __module__, __qualname__, sets __wrapped__
    def wrapper(*args, **kwargs):     # *args/**kwargs so any signature passes through
        print(f"calling {func.__name__}")
        return func(*args, **kwargs)  # always return the result
    return wrapper                    # return the function, not wrapper()
```

A **decorator with arguments** is a factory that returns a decorator, so there are three layers:

```python
def retry(times, exceptions=(Exception,)):
    def decorator(func):
        @functools.wraps(func)
        def wrapper(*args, **kwargs):
            for attempt in range(1, times + 1):
                try:
                    return func(*args, **kwargs)
                except exceptions:
                    if attempt == times:
                        raise              # re-raise the last failure
        return wrapper
    return decorator

@retry(times=3, exceptions=(TimeoutError,))
def fetch(): ...
```

A **class-based decorator** is useful when the decorator keeps state across calls. `__call__` makes the instance callable; `functools.update_wrapper` is the non-decorator form of `wraps`.

```python
class CountCalls:
    def __init__(self, func):
        functools.update_wrapper(self, func)
        self.func = func
        self.calls = 0

    def __call__(self, *args, **kwargs):
        self.calls += 1
        return self.func(*args, **kwargs)
```

Why `wraps` matters: without it every decorated function is named `wrapper` with no docstring. That breaks `help()`, logs and metrics keyed on `__name__`, test assertions on resolved view names, and `inspect.unwrap()`, which follows `__wrapped__` back to the original. Django's `login_required`, `cache_page` and `permission_required` are exactly this pattern wrapped around a view.

```knowledge-check
{ "questions": [
  { "id": "ip45-be-py-deco-q1", "type": "mcq", "prompt": "How many nested function layers does a decorator that takes its own arguments, like @retry(times=3), need?",
    "options": [
      {"id":"a","text":"One: the wrapper"},
      {"id":"b","text":"Two: decorator and wrapper"},
      {"id":"c","text":"Three: factory, decorator, wrapper"},
      {"id":"d","text":"It must be a class"}],
    "correct": "c",
    "explanation": "retry(times=3) runs first and must return the real decorator, which then receives func and returns the wrapper." }
] }
```

## Memoize with LRU eviction, and the key-normalisation trap

```python
import functools, inspect
from collections import OrderedDict

def memoize(max_size=128):
    def decorator(func):
        sig = inspect.signature(func)          # compute once, not per call
        cache = OrderedDict()

        @functools.wraps(func)
        def wrapper(*args, **kwargs):
            bound = sig.bind(*args, **kwargs)
            bound.apply_defaults()
            key = tuple(bound.arguments.items())   # same key for f(1, m=2), f(n=1, m=2), f(1)
            if key in cache:
                cache.move_to_end(key)             # mark most recently used
                return cache[key]
            result = func(*args, **kwargs)
            cache[key] = result
            if len(cache) > max_size:
                cache.popitem(last=False)          # evict least recently used, O(1)
            return result

        wrapper.cache_clear = cache.clear
        return wrapper
    return decorator
```

Points an interviewer probes:

- **Key normalisation.** `f(1)`, `f(n=1)` and `f(1, m=2)` (when `m` defaults to 2) are the same call. Binding to the signature and applying defaults gives them one key. The standard library's `functools.lru_cache` does **not** do this: its documentation says `f(a=1, b=2)` and `f(b=2, a=1)` may get separate cache entries, and positional vs keyword spellings are also distinct. It is still correct, just less deduplicated.
- **Hashability.** Every argument value must be hashable. A list argument, or a function that takes `**kwargs` (bound as a dict), raises `TypeError`.
- **O(1) LRU.** `OrderedDict.move_to_end` plus `popitem(last=False)` is the same idea as the hash map plus doubly linked list LRU cache.
- **Thread safety.** This version is not thread-safe; `lru_cache` is.

## The generator protocol: send and yield from

A generator can receive values as well as produce them. `value = yield x` hands `x` out and pauses; the next `send(v)` resumes it with `value = v`.

```python
def running_total():
    total = 0
    while True:
        value = yield total
        if value is None:
            return total
        total += value

g = running_total()
next(g)        # prime: run to the first yield (returns 0)
g.send(10)     # 10
g.send(20)     # 30
```

Calling `send(10)` on a fresh generator raises `TypeError: can't send non-None value to a just-started generator`, because there is no paused `yield` to receive it. Prime with `next(g)` or `g.send(None)` first.

`yield from sub` delegates to a sub-generator. It is more than `for x in sub: yield x`: it also forwards `send()` and `throw()` into the sub-generator and evaluates to the sub-generator's `return` value. That delegation mechanism is what `await` was originally built on.

```python
def flatten(*iterables):
    for it in iterables:
        yield from it

def reader(path, size=4096):
    with open(path, "rb") as f:
        while chunk := f.read(size):    # constant memory for any file size
            yield chunk
```

```knowledge-check
{ "questions": [
  { "id": "ip45-be-py-gen-q1", "type": "mcq", "prompt": "g = running_total(); g.send(5) is the first call. What happens?",
    "options": [
      {"id":"a","text":"Returns 5"},
      {"id":"b","text":"TypeError: the generator has not reached a yield yet"},
      {"id":"c","text":"Returns 0"},
      {"id":"d","text":"StopIteration"}],
    "correct": "b",
    "explanation": "A just-started generator can only receive None. Prime it with next(g) first." }
] }
```

## Picking threads, asyncio or processes

The GIL lets one thread run Python bytecode at a time, but a thread releases it while blocked on I/O, and C extensions such as NumPy or Pillow can release it during heavy native work.

| Workload | Tool | Why |
|---|---|---|
| I/O-bound, tens of concurrent calls, blocking libraries | `ThreadPoolExecutor` | GIL is released while each thread waits |
| I/O-bound, thousands of connections | `asyncio` with async libraries | one thread, no per-connection OS thread cost |
| CPU-bound pure Python | `ProcessPoolExecutor` / `multiprocessing.Pool` | each process has its own interpreter and GIL |
| CPU-bound inside a C extension that releases the GIL | threads can work | the native code runs outside the GIL |

```python
from concurrent.futures import ThreadPoolExecutor, ProcessPoolExecutor
import requests

def status(url):
    return requests.get(url, timeout=10).status_code    # always set a timeout

with ThreadPoolExecutor(max_workers=8) as pool:          # I/O-bound
    codes = list(pool.map(status, urls))

def resize(path): ...                                    # CPU-bound, must be importable at module level

if __name__ == "__main__":                               # required where processes are spawned (Windows, macOS)
    with ProcessPoolExecutor() as pool:
        outputs = list(pool.map(resize, paths))
```

Adding threads to CPU-bound pure-Python code usually makes it slower, not faster: there is no parallelism, only extra switching and lock contention. Arguments and results sent to worker processes are pickled, so passing huge objects back and forth can eat the speed-up.

## Object model questions that follow

**`__new__` vs `__init__`.** `__new__(cls)` creates and returns the instance; `__init__(self)` initialises an instance that already exists. Override `__new__` to control creation: caching or singleton instances, or subclassing an immutable type (`int`, `str`, `tuple`), whose value is fixed before `__init__` runs. If `__new__` returns an existing instance, `__init__` still runs on it again, which surprises people writing singletons.

**`__slots__`.** Replaces the per-instance `__dict__` with fixed slots: less memory per object and faster attribute access, and assigning an undeclared attribute raises `AttributeError` (catches typos). Costs: no dynamic attributes, and a subclass that does not declare its own `__slots__` gets a `__dict__` back. Worth it for millions of small objects, not for ordinary application classes.

**Late-binding closures.** A closure looks a variable up when it is called, not when it is created:

```python
fns = [lambda: i for i in range(3)]
[f() for f in fns]                      # [2, 2, 2]
fns = [lambda i=i: i for i in range(3)]  # default argument freezes the current value
[f() for f in fns]                      # [0, 1, 2]
```

**`is` vs `==`.** `==` compares values; `is` compares identity. CPython caches small integers (-5 to 256), so `x is y` can be true for equal small ints, but for other values the answer depends on implementation details such as constant folding. Use `is` only for singletons: `None`, `True`, `False`, sentinels.

**Mutable default, the correct fix.** Use `if items is None: items = []`, not `items = items or []`: the `or` form silently replaces an empty list the caller passed in on purpose.

```knowledge-check
{ "questions": [
  { "id": "ip45-be-py-obj-q1", "type": "mcq", "prompt": "Why does [lambda: i for i in range(3)] produce functions that all return 2?",
    "options": [
      {"id":"a","text":"Lambdas cannot capture loop variables"},
      {"id":"b","text":"The closure looks up i when called, after the loop has finished at 2"},
      {"id":"c","text":"range is lazy"},
      {"id":"d","text":"The GIL reorders the calls"}],
    "correct": "b",
    "explanation": "Closures bind names, not values. Binding i as a default argument captures the value at creation time." },
  { "id": "ip45-be-py-obj-q2", "type": "mcq", "prompt": "Image resizing in pure Python is slow. Which executor gives real parallel speed-up?",
    "options": [
      {"id":"a","text":"ThreadPoolExecutor"},
      {"id":"b","text":"asyncio.gather"},
      {"id":"c","text":"ProcessPoolExecutor"},
      {"id":"d","text":"A generator pipeline"}],
    "correct": "c",
    "explanation": "CPU-bound pure Python needs separate processes, each with its own GIL." }
] }
```

## Key takeaways

- Decorator = function in, wrapper out; always `functools.wraps`; arguments mean a three-layer factory; state means a class with `__call__`.
- A hand-written memoizer should bind arguments to the signature so equivalent calls share a key; `lru_cache` does not normalise keyword order.
- Prime a generator before `send`; `yield from` forwards `send`/`throw` and returns the sub-generator's result.
- Threads or asyncio for I/O, processes for CPU-bound Python.
- `__new__` creates, `__init__` initialises; `__slots__` trades flexibility for memory; closures bind late; `is` only for singletons.
