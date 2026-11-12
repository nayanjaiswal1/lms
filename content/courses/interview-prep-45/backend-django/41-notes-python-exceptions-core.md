---
kind: lesson
id_key: interview-prep-45/note-python-exceptions-core
course: interview-prep-45
section: backend-django
section_title: "Django"
section_position: 7
section_group: "Backend"
title: "Notes: Python Exception Internals for Django Interviews"
position: 41
estimated_minutes: 20
source:
    - interview-bank/04-django-drf-fastapi.md
---

Part 1 of a three-note exception-handling series (Python core, then Django and DRF, then database, logging, Celery and signals). Interviewers ask about Django error handling, but they probe the Python rules underneath first. The context-manager `__exit__` protocol is also covered in the functions deep-dive; here it is shown only for its exception behaviour.

## How Python handles an exception

- Every exception is an object inheriting from `BaseException`.
- When raised, Python unwinds the call stack frame by frame looking for a matching `except`.
- If none is found, the traceback is printed and the program exits.
- The info is available as `sys.exc_info()` which returns `(type, value, traceback)`.

```text
BaseException
├── SystemExit              <- sys.exit(), not caught by except Exception
├── KeyboardInterrupt       <- Ctrl+C
├── GeneratorExit           <- generator.close()
└── Exception               <- everything you normally catch
    ├── StopIteration
    ├── ArithmeticError
    │   └── ZeroDivisionError
    ├── LookupError
    │   ├── KeyError
    │   └── IndexError
    ├── OSError
    │   ├── FileNotFoundError
    │   ├── PermissionError
    │   └── TimeoutError
    ├── ValueError
    ├── TypeError
    ├── AttributeError
    ├── NameError
    ├── RuntimeError
    │   └── RecursionError
    ├── NotImplementedError
    └── ImportError
        └── ModuleNotFoundError
```

```knowledge-check
{ "questions": [
  { "id": "ip45-dj-exc-q1", "type": "mcq", "prompt": "Which exceptions are NOT caught by `except Exception`?",
    "options": [
      {"id":"a","text":"ValueError and KeyError"},
      {"id":"b","text":"SystemExit, KeyboardInterrupt and GeneratorExit"},
      {"id":"c","text":"OSError and its subclasses"},
      {"id":"d","text":"RecursionError"}
    ], "correct": "b",
    "explanation": "Those three inherit directly from BaseException, so a normal except Exception lets them through." }
] }
```

## try / except / else / finally

```python
def do_something():
    return int("42")


def process(result):
    print("processed", result)


def cleanup():
    print("cleanup always runs")


try:
    result = do_something()         # monitored block
except ValueError as e:             # specific first
    print("value error", e)
except (KeyError, IndexError):      # multiple types
    print("lookup error")
except Exception as e:              # catch-all (broad)
    print("unexpected", e)
    raise                           # re-raise same exception
else:
    process(result)                 # runs ONLY if no exception was raised in try
finally:
    cleanup()                       # ALWAYS runs, even with return/break/continue in try
```

- Order specific exceptions before general ones.
- `else` keeps the success path out of the monitored block, so you do not accidentally catch errors from it.
- `finally` runs even when `try` returns. It does not run on `os._exit()`, `SIGKILL`, or a crash of the interpreter itself.

```knowledge-check
{ "questions": [
  { "id": "ip45-dj-exc-q2", "type": "mcq", "prompt": "When does the `else` block of a try statement run?",
    "options": [
      {"id":"a","text":"Always"},
      {"id":"b","text":"Only when the try block raised no exception"},
      {"id":"c","text":"Only when an exception was caught"},
      {"id":"d","text":"Only after finally"}
    ], "correct": "b",
    "explanation": "else is the no-exception path; errors raised inside else are not caught by the preceding excepts." },
  { "id": "ip45-dj-exc-q3", "type": "mcq", "prompt": "In which case does `finally` NOT run?",
    "options": [
      {"id":"a","text":"The try block returns"},
      {"id":"b","text":"os._exit() is called or the process is killed with SIGKILL"},
      {"id":"c","text":"An exception is raised and caught"},
      {"id":"d","text":"A break inside a loop"}
    ], "correct": "b",
    "explanation": "Those terminate the process without unwinding." }
] }
```

## raise variants and chaining

```python
def demo():
    try:
        try:
            {}["missing"]
        except KeyError as e:
            raise RuntimeError("wrap") from e      # explicit chain: sets __cause__
    except RuntimeError as err:
        assert isinstance(err.__cause__, KeyError)

    try:
        try:
            1 / 0
        except ZeroDivisionError:
            raise ValueError("while handling")     # implicit: sets __context__
    except ValueError as err:
        assert isinstance(err.__context__, ZeroDivisionError)
        assert err.__cause__ is None

    try:
        try:
            1 / 0
        except ZeroDivisionError:
            raise ValueError("hidden") from None   # suppress chaining in the display
    except ValueError as err:
        assert err.__suppress_context__


demo()
print("ok")
```

| Form | Meaning |
|---|---|
| `raise ValueError("bad")` | raise new |
| `raise` | re-raise the current exception (inside `except`) with the original traceback |
| `raise RuntimeError("wrap") from e` | chain: sets `__cause__` |
| `raise RuntimeError("wrap") from None` | suppress chaining |

`__cause__` is set explicitly via `raise X from Y` (shows "The above exception was the direct cause"). `__context__` is set implicitly whenever an exception occurs while another is being handled. `raise exc` raises a new instance and resets the traceback origin; bare `raise` keeps it.

```knowledge-check
{ "questions": [
  { "id": "ip45-dj-exc-q4", "type": "mcq", "prompt": "What is the difference between `__cause__` and `__context__`?",
    "options": [
      {"id":"a","text":"None, they are aliases"},
      {"id":"b","text":"__cause__ is set by raise X from Y; __context__ is set implicitly when raised during handling of another exception"},
      {"id":"c","text":"__context__ is only for SystemExit"},
      {"id":"d","text":"__cause__ is only set by finally"}
    ], "correct": "b",
    "explanation": "Explicit chain versus implicit chain." },
  { "id": "ip45-dj-exc-q5", "type": "mcq", "prompt": "Inside an `except` block you want to re-raise the same error and keep the original traceback. Use:",
    "options": [
      {"id":"a","text":"raise exc"},
      {"id":"b","text":"raise"},
      {"id":"c","text":"raise from None"},
      {"id":"d","text":"return exc"}
    ], "correct": "b",
    "explanation": "Bare raise re-raises the active exception unchanged." }
] }
```

## Context managers and custom exception hierarchies

```text
class ManagedResource:
    def __enter__(self):
        return self

    def __exit__(self, exc_type, exc_val, exc_tb):
        cleanup()
        return False     # False = exception propagates
                         # True  = exception suppressed

with ManagedResource() as r:
    risky()
```

Returning a truthy value from `__exit__` swallows the exception, so do it only deliberately.

Custom exception best practice is a domain-based hierarchy with one base per application:

```python
class AppException(Exception):
    """Base for all app exceptions"""

    def __init__(self, message, code=None, detail=None):
        super().__init__(message)
        self.code = code
        self.detail = detail


class NotFoundException(AppException):
    pass


class ValidationException(AppException):
    pass


class PermissionException(AppException):
    pass


try:
    raise NotFoundException("User not found", code="USER_404")
except AppException as e:
    assert e.code == "USER_404"
    print(e, e.code)
```

A single base lets one `except AppException` (or one middleware or exception handler) translate every domain error to an HTTP response, which is how the Django and DRF notes use it.

```knowledge-check
{ "questions": [
  { "id": "ip45-dj-exc-q6", "type": "mcq", "prompt": "`__exit__` returns True. What happens to an exception raised in the with-body?",
    "options": [
      {"id":"a","text":"It propagates"},
      {"id":"b","text":"It is suppressed"},
      {"id":"c","text":"It is converted to RuntimeError"},
      {"id":"d","text":"The program exits"}
    ], "correct": "b",
    "explanation": "A truthy return value tells Python the exception was handled." },
  { "id": "ip45-dj-exc-q7", "type": "mcq", "prompt": "Why create one base `AppException` for a project?",
    "options": [
      {"id":"a","text":"Python requires it"},
      {"id":"b","text":"One handler can catch and map all domain errors, and subclasses stay typed"},
      {"id":"c","text":"It speeds up exceptions"},
      {"id":"d","text":"It disables tracebacks"}
    ], "correct": "b",
    "explanation": "A shared base is the hook for middleware or API exception handlers." }
] }
```

## Key takeaways

- Exceptions are objects; they unwind the stack; `except Exception` does not catch `SystemExit`, `KeyboardInterrupt` or `GeneratorExit`.
- `else` = success path, `finally` = always (except process death).
- `raise` re-raises with the original traceback; `from e` sets `__cause__`; `from None` hides context.
- `except Exception` vs `except BaseException`: use `BaseException` only in cleanup that must run for everything.
- One base exception per domain with typed subclasses.

```knowledge-check
{ "questions": [
  { "id": "ip45-dj-exc-q8", "type": "mcq", "prompt": "When is `except BaseException` appropriate?",
    "options": [
      {"id":"a","text":"Everywhere, to be safe"},
      {"id":"b","text":"Only in cleanup code that must run for absolutely everything"},
      {"id":"c","text":"Never in any program"},
      {"id":"d","text":"For validating user input"}
    ], "correct": "b",
    "explanation": "It also catches Ctrl+C and sys.exit, which normal code should let through." }
] }
```
