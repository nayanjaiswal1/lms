---
kind: lesson
id_key: interview-prep-45/note-db-logging-celery-signal-exceptions
course: interview-prep-45
section: backend-django
section_title: "Django"
section_position: 7
section_group: "Backend"
title: "Notes: DB, Logging, Celery and Signal Exceptions, Plus Golden Rules"
position: 43
estimated_minutes: 25
source:
    - interview-bank/04-django-drf-fastapi.md
---

Part 3 of the exception series: the layers around the view (database, logging, Celery, signals), the full architecture, the quick-fire answers and the golden rules. Transaction semantics are covered in depth in the databases transactions lesson, and retry settings in the Celery lesson; this note only shows how exceptions interact with them.

## Database exceptions

```text
from django.db import IntegrityError, DatabaseError, transaction

def create_order(data):
    try:
        with transaction.atomic():            # savepoint
            order = Order.objects.create(**data)
            OrderItem.objects.bulk_create(items)
            send_confirmation(order)          # if this raises -> rollback
    except IntegrityError as e:
        raise ValidationError("Duplicate entry or constraint violated") from e
    except DatabaseError as e:
        logger.error("DB error: %s", e)
        raise ServiceUnavailable() from e
```

| Exception | Cause |
|---|---|
| `IntegrityError` | Unique/FK constraint violation |
| `OperationalError` | DB connection lost, timeout |
| `DataError` | Data out of range for field |
| `ProgrammingError` | Bad SQL, wrong table |
| `DatabaseError` | Base for all DB errors |

Any exception that propagates out of `with transaction.atomic():` rolls back everything inside that block; if nested, it rolls back to the savepoint. Catch `IntegrityError` outside the atomic block, not inside it, or the transaction is left broken.

```knowledge-check
{ "questions": [
  { "id": "ip45-dj-dbx-q1", "type": "mcq", "prompt": "An exception propagates out of a `with transaction.atomic():` block. What happens to the writes inside?",
    "options": [
      {"id":"a","text":"They are committed"},
      {"id":"b","text":"They are rolled back (to the savepoint if nested)"},
      {"id":"c","text":"Only the last one is rolled back"},
      {"id":"d","text":"They stay pending"}
    ], "correct": "b",
    "explanation": "Leaving atomic via an exception triggers rollback." },
  { "id": "ip45-dj-dbx-q2", "type": "mcq", "prompt": "Which exception signals a dropped DB connection or timeout?",
    "options": [
      {"id":"a","text":"IntegrityError"},
      {"id":"b","text":"OperationalError"},
      {"id":"c","text":"DataError"},
      {"id":"d","text":"ProgrammingError"}
    ], "correct": "b",
    "explanation": "IntegrityError is a constraint, DataError is range, ProgrammingError is bad SQL." }
] }
```

## Logging exceptions

```text
import logging
logger = logging.getLogger(__name__)

logger.exception("Something failed")             # message + full traceback
logger.error("Failed", exc_info=True)            # same, manual

logger.error(
    "Order creation failed",
    extra={"user_id": user.id, "order_data": data},     # context
    exc_info=True,
)
```

```text
# settings.py - production logging
LOGGING = {
    'version': 1,
    'disable_existing_loggers': False,
    'formatters': {
        'verbose': {'format': '{levelname} {asctime} {module} {process} {message}', 'style': '{'}
    },
    'handlers': {
        'console': {'class': 'logging.StreamHandler', 'formatter': 'verbose'},
        'file': {
            'class': 'logging.handlers.RotatingFileHandler',
            'filename': 'logs/app.log',
            'maxBytes': 1024 * 1024 * 10,     # 10MB
            'backupCount': 5,
            'formatter': 'verbose',
        },
    },
    'loggers': {
        'django': {'handlers': ['console'], 'level': 'WARNING'},
        'myapp': {'handlers': ['console', 'file'], 'level': 'DEBUG', 'propagate': False},
    },
}
```

`logger.exception` only makes sense inside an `except` block. `RotatingFileHandler` caps disk use (10MB x 5 backups). Log at the boundary where you catch and do not re-raise.

```knowledge-check
{ "questions": [
  { "id": "ip45-dj-dbx-q3", "type": "mcq", "prompt": "Which call logs the message together with the current traceback?",
    "options": [
      {"id":"a","text":"logger.info(msg)"},
      {"id":"b","text":"logger.exception(msg) inside an except block"},
      {"id":"c","text":"print(msg)"},
      {"id":"d","text":"logger.debug(msg)"}
    ], "correct": "b",
    "explanation": "logger.exception is logger.error with exc_info=True." }
] }
```

## Celery task exceptions

```text
from celery import shared_task
from celery.utils.log import get_task_logger

logger = get_task_logger(__name__)

@shared_task(
    bind=True,
    max_retries=3,
    default_retry_delay=60,
    autoretry_for=(ExternalAPIError,),     # auto-retry on these
    retry_backoff=True,                    # exponential backoff
)
def send_email_task(self, user_id):
    try:
        user = User.objects.get(pk=user_id)
        send_email(user)
    except User.DoesNotExist:
        logger.error("User %s not found, not retrying", user_id)
        return                              # do not retry for this
    except ExternalAPIError as exc:
        logger.warning("Email API failed, retrying...")
        raise self.retry(exc=exc, countdown=2 ** self.request.retries)
    except Exception:
        logger.exception("Unexpected error in email task")
        raise                               # let Celery mark as FAILURE
```

Retry transient failures with backoff; do not retry permanent ones (a missing row will still be missing). Re-raise unexpected errors so the task is recorded as FAILURE.

```knowledge-check
{ "questions": [
  { "id": "ip45-dj-dbx-q4", "type": "mcq", "prompt": "In a Celery task, `User.DoesNotExist` is raised. What should you do?",
    "options": [
      {"id":"a","text":"Retry 3 times with backoff"},
      {"id":"b","text":"Log and return without retrying; it is permanent"},
      {"id":"c","text":"Swallow silently with no log"},
      {"id":"d","text":"Call sys.exit"}
    ], "correct": "b",
    "explanation": "Retries only help transient errors like network failures." }
] }
```

## Signals and exceptions

```text
@receiver(post_save, sender=Order)
def order_saved(sender, instance, created, **kwargs):
    try:
        if created:
            notify_warehouse(instance)
    except Exception:
        logger.exception("Warehouse notification failed for order %s", instance.pk)
        # do not re-raise: it would break the save caller
```

Signal exceptions propagate to the caller and can break the originating view, so always wrap handler bodies in try/except and do not re-raise. A signal failure does not roll the DB write back by default.

```knowledge-check
{ "questions": [
  { "id": "ip45-dj-dbx-q5", "type": "mcq", "prompt": "An unhandled exception in a `post_save` receiver does what?",
    "options": [
      {"id":"a","text":"Is ignored by Django"},
      {"id":"b","text":"Propagates to the code that called save(), possibly breaking the view"},
      {"id":"c","text":"Retries automatically"},
      {"id":"d","text":"Only logs"}
    ], "correct": "b",
    "explanation": "Wrap receivers in try/except and log." }
] }
```

## The full architecture

```text
Request
  |
[Django Middleware]  process_request can short-circuit; process_exception catches unhandled view exceptions
  |
[DRF Authentication / Permission / Throttle]  -> AuthenticationFailed, PermissionDenied, Throttled
  |
[View / ViewSet method]
  |-- Serializer.is_valid(raise_exception=True)  -> ValidationError (DRF)
  |-- Service layer                              -> domain exceptions (custom)
  |-- ORM / DB calls                             -> IntegrityError, OperationalError
  |-- anything unhandled bubbles up
  |
[APIView.handle_exception()]  Http404 -> NotFound, Django PermissionDenied -> DRF PermissionDenied
  |
[EXCEPTION_HANDLER (custom_exception_handler)]  APIException subclasses, domain exceptions, logs unknowns -> 500
  |
[Response -> Client]
```

```knowledge-check
{ "questions": [
  { "id": "ip45-dj-dbx-arch-q1", "type": "mcq", "prompt": "Where does a custom EXCEPTION_HANDLER sit in the request flow?",
    "options": [
      {"id":"a","text":"Before Django middleware"},
      {"id":"b","text":"After APIView.handle_exception(), as the last step before the Response"},
      {"id":"c","text":"Inside the serializer"},
      {"id":"d","text":"In the ORM layer"}
    ], "correct": "b",
    "explanation": "handle_exception() converts Http404 and PermissionDenied first, then the custom handler formats APIException and domain errors and logs unknowns as 500." }
] }
```

## Interview quick-fire

- **`raise` vs `raise exc`**: `raise` re-raises with the original traceback; `raise exc` raises a new instance and resets the traceback origin.
- **When does `finally` not run?** `os._exit()`, `SIGKILL`, or an interpreter crash.
- **How does DRF convert Django's `Http404`?** `APIView.handle_exception()` converts it to `rest_framework.exceptions.NotFound` before the handler.
- **`return None` from `process_exception`?** "I don't handle this"; Django goes to the next middleware, then `handler500`.
- **`except Exception` vs `except BaseException`?** The first misses `SystemExit`, `KeyboardInterrupt`, `GeneratorExit`.
- **Field vs non-field errors?** Field errors keyed by field name; `validate()` errors under `non_field_errors`.
- **Custom handler returns None?** Falls back to Django's 500, an HTML page with `DEBUG=False`, so always end with a JSON 500.
- **`transaction.atomic()` plus exception?** Rollback of the block, to the savepoint if nested.
- **`__cause__` vs `__context__`?** Explicit `from` vs implicit during handling.
- **Preventing leaks?** Generic messages to clients, details in server logs, never raw `str(exc)` on 500s.

```knowledge-check
{ "questions": [
  { "id": "ip45-dj-dbx-q6", "type": "mcq", "prompt": "A signal receiver fails and you catch the error. What is the correct handling?",
    "options": [
      {"id":"a","text":"Log it and do not re-raise"},
      {"id":"b","text":"Re-raise so the caller knows"},
      {"id":"c","text":"Pass silently"},
      {"id":"d","text":"Call os._exit"}
    ], "correct": "a",
    "explanation": "Log with the traceback; re-raising would break the originating save." }
] }
```

## Golden rules

```text
1.  Never use bare `except:` - always specify a type
2.  Never swallow exceptions silently (`except: pass`)
3.  Use `raise X from Y` to preserve root cause
4.  Always log at the boundary where you catch and don't re-raise
5.  Custom exceptions: one base per domain, typed subclasses
6.  In DRF: always use a custom exception_handler in production
7.  Serializer validation: prefer raise_exception=True over manual checks
8.  DB operations: always wrap in transaction.atomic() + IntegrityError catch
9.  Async tasks: always handle retries explicitly with backoff
10. Signal handlers: always wrap in try/except, never re-raise
```

```knowledge-check
{ "questions": [
  { "id": "ip45-dj-dbx-golden-q1", "type": "mcq", "prompt": "Which golden rule applies to a Celery task that hits a transient failure?",
    "options": [
      {"id":"a","text":"Swallow the error"},
      {"id":"b","text":"Handle retries explicitly with backoff"},
      {"id":"c","text":"Use bare except and return"},
      {"id":"d","text":"Re-raise from a signal handler"}
    ], "correct": "b",
    "explanation": "Async tasks retry transient errors explicitly with backoff; permanent errors fail fast." }
] }
```

## Key takeaways

- Map DB errors (`IntegrityError` to a validation error, other `DatabaseError` to a 503) at the service boundary, inside or around `atomic`.
- Log with `logger.exception`, structured `extra=`, rotating handlers.
- Celery: retry transient, fail fast on permanent. Signals: catch, log, do not re-raise.

```knowledge-check
{ "questions": [
  { "id": "ip45-dj-dbx-q7", "type": "mcq", "prompt": "Which rule is in the golden list?",
    "options": [
      {"id":"a","text":"Use bare except: to be safe"},
      {"id":"b","text":"Use raise X from Y to preserve the root cause"},
      {"id":"c","text":"Re-raise from signal handlers"},
      {"id":"d","text":"Return str(exc) from 500 handlers"}
    ], "correct": "b",
    "explanation": "Chained exceptions keep the original failure visible." }
] }
```
