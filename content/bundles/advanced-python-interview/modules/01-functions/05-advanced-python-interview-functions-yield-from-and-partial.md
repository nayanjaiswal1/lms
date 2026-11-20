---
kind: lesson
stable_key: advanced-python-interview/functions/yield-from-and-partial
course: advanced-python-interview
section: functions
section_title: Functions & Scope
section_position: 1
section_group: Fundamentals
title: yield from and functools.partial
position: 5
estimated_minutes: 12
source:
  - knowledge/backend/python/python-functions.md
---

Two function-level tools that interviews probe and the earlier lessons only touched: delegating to a sub-generator with `yield from`, and pre-filling arguments with `functools.partial`.

## `yield from`: delegating to a sub-generator

`yield from iterable` yields every item of the inner iterable straight to the caller, replacing a `for x in it: yield x` loop. It also forwards `send()`/`throw()` to a sub-generator and **returns the sub-generator's `return` value**, which a plain loop cannot do.

```python
def chain(*iterables):
    for it in iterables:
        yield from it


print(list(chain([1, 2], "ab", range(2))))   # [1, 2, 'a', 'b', 0, 1]


def inner():
    yield 1
    yield 2
    return "done"                            # becomes the value of the yield-from expression


def outer():
    result = yield from inner()
    print("inner returned", result)
    yield 3


print(list(outer()))                         # inner returned done / [1, 2, 3]
```

```knowledge-check
{ "questions": [
    { "id": "advanced-python-interview-functions-yield-from-q1", "type": "mcq",
      "prompt": "What does `result = yield from inner()` give you that `for x in inner(): yield x` does not?",
      "options": [
        {"id": "a", "text": "The sub-generator's return value is assigned to result"},
        {"id": "b", "text": "It runs inner() in a separate thread"},
        {"id": "c", "text": "It makes inner() asynchronous"},
        {"id": "d", "text": "It caches the yielded values"}
      ],
      "correct": "a",
      "explanation": "yield from is an expression whose value is the inner generator's return value, and it also forwards send() and throw()." }
] }
```

## `functools.partial`: freezing arguments

`partial(func, *args, **kwargs)` returns a new callable with some arguments pre-filled. Positional prefills fill from the left; keyword prefills can be overridden at call time. The object exposes `.func`, `.args` and `.keywords`. Unlike a `lambda`, it is introspectable, picklable (for multiprocessing) and does not late-bind variables.

```python
from functools import partial

square = partial(pow, exp=2)
print(square(5))                              # 25

base2 = partial(int, base=2)
print(base2("1010"))                          # 10

add10 = partial(lambda a, b: a + b, 10)       # positional prefill: a=10
print(add10(5))                               # 15

p = partial(print, "LOG:", sep="|")
print(p.func is print, p.args, p.keywords)    # True ('LOG:',) {'sep': '|'}
p("a", "b")                                   # LOG:|a|b

fs = [partial(pow, 2) for _ in range(3)]      # no late-binding surprise, unlike lambda: ... i
print([f(3) for f in fs])                     # [8, 8, 8]
```

```knowledge-check
{ "questions": [
    { "id": "advanced-python-interview-functions-partial-q1", "type": "mcq",
      "prompt": "What does partial(int, base=2)('101') return?",
      "options": [
        {"id": "a", "text": "101"},
        {"id": "b", "text": "5"},
        {"id": "c", "text": "'101'"},
        {"id": "d", "text": "TypeError"}
      ],
      "correct": "b",
      "explanation": "base=2 is pre-filled, so the call is int('101', base=2) which is 5." },
    { "id": "advanced-python-interview-functions-partial-q2", "type": "mcq",
      "prompt": "Why is partial often preferred over a lambda for pre-filling arguments?",
      "options": [
        {"id": "a", "text": "It is always faster than any function call"},
        {"id": "b", "text": "It is introspectable (.func/.args/.keywords), picklable, and binds values now rather than late"},
        {"id": "c", "text": "It can modify the original function"},
        {"id": "d", "text": "Lambdas cannot take arguments"}
      ],
      "correct": "b",
      "explanation": "partial stores the frozen arguments as attributes and evaluates them immediately; a lambda closes over variables and reads them at call time." }
] }
```

## Key takeaways

- `yield from it` replaces a yield loop and also forwards `send`/`throw` and returns the sub-generator's `return` value.
- `partial(f, *a, **k)` pre-fills arguments; inspect with `.func`, `.args`, `.keywords`.
- Prefer `partial` over `lambda` for argument freezing (picklable, no late binding).
