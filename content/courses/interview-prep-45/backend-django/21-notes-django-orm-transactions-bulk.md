---
kind: lesson
id_key: interview-prep-45/note-django-orm-transactions-bulk
course: interview-prep-45
section: backend-django
section_title: "Django"
section_position: 7
section_group: "Backend"
title: "Notes: Django ORM Locking, Transactions and Production"
position: 21
estimated_minutes: 25
source:
    - orm.md
    - drf.md
---

This lesson covers the senior half of the Django ORM: row locking, transactions in depth, the three-layer write model, and production concerns (debugging, pitfalls, large datasets, pooling, replicas). It builds on the ORM and querysets lesson (position 3, which covers `bulk_create` basics and `assertNumQueries`) and on the databases section (isolation levels and `select_for_update` at the SQL level); this one adds the Django-specific APIs and gotchas.

## Locking: pessimistic and optimistic

Pessimistic: lock rows until the transaction ends.

```text
with transaction.atomic():
    product = Product.objects.select_for_update().get(id=1)
    product.stock -= 1
    product.save()
# variants: select_for_update(nowait=True)      fail immediately if locked
#           select_for_update(skip_locked=True) skip locked rows (job queues)
#           select_for_update(of=("self",))     lock only some tables in a join
```

Use for money, inventory, critical counters. Optimistic: a version column, no locks, detect conflicts:

```text
updated = Account.objects.filter(id=1, version=old_version).update(
    balance=new_balance, version=F("version") + 1
)
if updated == 0:
    raise ConcurrentUpdateError()
```

Use it when contention is low or the work between read and write is long.

```knowledge-check
{ "questions": [
  { "id": "ip45-django-lock-q1", "type": "mcq",
    "prompt": "select_for_update() must be used inside:",
    "options": [
      {"id": "a", "text": "Any queryset, it works in autocommit mode"},
      {"id": "b", "text": "transaction.atomic(), because the lock lasts until the transaction ends"},
      {"id": "c", "text": "A signal receiver"},
      {"id": "d", "text": "iterator() only"}
    ],
    "correct": "b",
    "explanation": "Row locks are held for the life of the transaction; in autocommit mode they would release immediately, so Django raises an error outside atomic()." },
  { "id": "ip45-django-lock-q2", "type": "mcq",
    "prompt": "In the optimistic update, what does updated == 0 mean?",
    "options": [
      {"id": "a", "text": "The row was changed by someone else since you read the version, so there is a conflict"},
      {"id": "b", "text": "The update succeeded"},
      {"id": "c", "text": "The row is locked"},
      {"id": "d", "text": "The table is empty"}
    ],
    "correct": "a",
    "explanation": "filter(version=old_version).update() matches zero rows if another writer bumped the version, so you raise and retry." },
  { "id": "ip45-django-lock-q3", "type": "mcq",
    "prompt": "Which variant suits a job queue where workers should skip rows another worker already claimed?",
    "options": [
      {"id": "a", "text": "select_for_update(nowait=True)"},
      {"id": "b", "text": "select_for_update(skip_locked=True)"},
      {"id": "c", "text": "select_for_update(of=('self',))"},
      {"id": "d", "text": "Plain select_for_update()"}
    ],
    "correct": "b",
    "explanation": "skip_locked returns only unlocked rows. nowait raises immediately; plain blocks until the lock is free." }
] }
```

## Transactions: atomic, savepoints and on_commit

```text
from django.db import transaction

@transaction.atomic
def transfer_money(from_acc, to_acc, amount):
    from_acc.balance -= amount; from_acc.save()
    to_acc.balance += amount;   to_acc.save()          # both commit or both roll back

with transaction.atomic():
    user = User.objects.create(username="test")
    try:
        with transaction.atomic():                     # savepoint
            risky_operation()
    except Exception:
        pass                                           # inner rolled back, outer continues
    transaction.on_commit(lambda: send_email(user))    # runs only after a successful commit
```

`transaction.atomic` rolls back every DB write in the block if an exception escapes it, so a signup that creates a `User` and then fails leaves no half-created rows. The default is autocommit: every query commits immediately unless wrapped in `atomic()`. Keep blocks short and keep external API calls, email and long loops out (they hold locks and connections); use `on_commit()` for those side effects, because signals fire inside the transaction and `post_save` does not mean committed.

```knowledge-check
{ "questions": [
  { "id": "ip45-django-tx-q1", "type": "mcq",
    "prompt": "Where should you send the welcome email after creating a user inside atomic()?",
    "options": [
      {"id": "a", "text": "Inside the block right after create()"},
      {"id": "b", "text": "In transaction.on_commit(...), so it only runs if the transaction commits"},
      {"id": "c", "text": "In a pre_save signal"},
      {"id": "d", "text": "In a finally block"}
    ],
    "correct": "b",
    "explanation": "If the transaction later rolls back, an email sent inside the block cannot be taken back. on_commit runs only after a successful commit." },
  { "id": "ip45-django-tx-q2", "type": "mcq",
    "prompt": "What does a nested transaction.atomic() create?",
    "options": [
      {"id": "a", "text": "A second connection"},
      {"id": "b", "text": "A savepoint, so the inner block can roll back without aborting the outer one"},
      {"id": "c", "text": "A new top-level transaction"},
      {"id": "d", "text": "Nothing, it is ignored"}
    ],
    "correct": "b",
    "explanation": "Nested atomic blocks use savepoints; an exception caught outside the inner block rolls back only to that savepoint." }
] }
```

## IntegrityError, isolation levels, deadlocks and testing

Duplicate-key gotcha: for example a signup with a `unique=True` email. Rely on the constraint and catch `IntegrityError`. If you catch it inside an outer atomic block, the failing write must be wrapped in its own nested `atomic()` (savepoint) first; otherwise the whole outer transaction is poisoned and any further query raises `TransactionManagementError`.

Isolation levels: Postgres defaults to `READ COMMITTED` (MVCC: readers do not block writers). `SERIALIZABLE` gives full correctness but needs application-level retry logic on serialization failures. The senior skill is choosing the lowest isolation level that is still safe, not reaching for `SERIALIZABLE` by default.

Deadlocks come from conflicting lock order between concurrent transactions; the database detects and aborts one, and the application must retry (it is not automatic).

Testing: `TestCase` wraps each test in a transaction and rolls it back (fast, no real commit, so `on_commit()` callbacks never fire). `TransactionTestCase` does real commits (slower) and is required to test `on_commit()` hooks or real locking behaviour.

No distributed transactions: `atomic(using="db")` is per database. Multi-DB consistency needs the outbox pattern or eventual consistency, not a cross-DB transaction.

```knowledge-check
{ "questions": [
  { "id": "ip45-django-txedge-q1", "type": "mcq",
    "prompt": "You catch IntegrityError inside an outer atomic() without a nested atomic around the failing write. What happens on the next query?",
    "options": [
      {"id": "a", "text": "It works normally"},
      {"id": "b", "text": "TransactionManagementError, because the outer transaction is already broken"},
      {"id": "c", "text": "The query is retried automatically"},
      {"id": "d", "text": "The outer block commits early"}
    ],
    "correct": "b",
    "explanation": "After a database error the transaction is unusable; only a savepoint (nested atomic) lets you recover and continue." },
  { "id": "ip45-django-txedge-q2", "type": "mcq",
    "prompt": "A test asserts that an on_commit callback sent an email. Which test base class makes the callback run?",
    "options": [
      {"id": "a", "text": "TestCase, because it commits at the end"},
      {"id": "b", "text": "TransactionTestCase, which performs real commits"},
      {"id": "c", "text": "SimpleTestCase"},
      {"id": "d", "text": "Any of them"}
    ],
    "correct": "b",
    "explanation": "TestCase rolls back instead of committing, so on_commit hooks never fire there." },
  { "id": "ip45-django-txedge-q3", "type": "mcq",
    "prompt": "Who retries after a database deadlock abort?",
    "options": [
      {"id": "a", "text": "The database automatically"},
      {"id": "b", "text": "Django automatically"},
      {"id": "c", "text": "Your application code"},
      {"id": "d", "text": "Nobody; deadlocks cannot occur in Postgres"}
    ],
    "correct": "c",
    "explanation": "The DB aborts one transaction with an error; the app must catch it and retry. Consistent lock ordering prevents most deadlocks." }
] }
```

## Bulk operations and the write layers

```text
User.objects.bulk_create([User(username=f"user_{i}") for i in range(1000)], batch_size=500)
# no save(), no signals, no M2M
User.objects.bulk_update(users, ["email"], batch_size=500)
user, created = User.objects.update_or_create(username="admin", defaults={"email": "admin@x.com", "is_staff": True})
```

Three layers, each skipping the layer above for speed:

| Layer | API | Runs signals/`save()`/validation? |
|---|---|---|
| Python object | `instance.save()` | Yes: full lifecycle, `auto_now`, hooks |
| ORM bulk | `bulk_create()` / `bulk_update()` | No: set-based SQL, PKs only populated if the DB supports `RETURNING` |
| SQL layer | `QuerySet.update()` | No: single SQL `UPDATE`, supports `F()` expressions for lock-free counters |

Any logic in `save()`, a signal or a model hook is silently skipped by `.update()`, `bulk_update()` and `bulk_create()`. When "my logic is not running", check first whether the write path bypassed `save()`.

Why there is no `bulk_save()`: it would need to call `save()` (correctness) and be set-based SQL (performance) at once, which are contradictory. Django gives orthogonal APIs instead (the same pattern as SQLAlchemy, Hibernate, ActiveRecord).

Hybrid insert/update (syncing external data such as CRMs or payment gateways):

```text
to_create = [o for o in incoming if not o.pk]
to_update = [o for o in incoming if o.pk]
with transaction.atomic():
    Model.objects.bulk_create(to_create)
    Model.objects.bulk_update(to_update, ["f1", "f2"])
```

Selection matrix: business rules or signals use `save()`; data migration uses `bulk_update()`; counters use `update(F(...))`; imports and ETL use `bulk_create()`; external sync uses the hybrid.

```knowledge-check
{ "questions": [
  { "id": "ip45-django-bulk-q1", "type": "mcq",
    "prompt": "A model sets a slug inside save(). After a nightly job calls bulk_update on those rows, slugs are stale. Why?",
    "options": [
      {"id": "a", "text": "bulk_update bypasses save(), so save()-level logic and signals never run"},
      {"id": "b", "text": "bulk_update is asynchronous"},
      {"id": "c", "text": "The batch_size was too small"},
      {"id": "d", "text": "Slugs are cached"}
    ],
    "correct": "a",
    "explanation": "bulk_create, bulk_update and QuerySet.update() are set-based SQL; they skip save(), signals and auto_now." },
  { "id": "ip45-django-bulk-q2", "type": "mcq",
    "prompt": "Which API is best for an atomic counter increment under concurrency?",
    "options": [
      {"id": "a", "text": "obj.count += 1; obj.save()"},
      {"id": "b", "text": "Model.objects.filter(pk=pk).update(count=F('count') + 1)"},
      {"id": "c", "text": "bulk_update([obj], ['count'])"},
      {"id": "d", "text": "get_or_create"}
    ],
    "correct": "b",
    "explanation": "A single UPDATE with F() is atomic and lock-free in your code; the read-modify-write variants can lose updates." },
  { "id": "ip45-django-bulk-q3", "type": "mcq",
    "prompt": "Why does Django not offer bulk_save()?",
    "options": [
      {"id": "a", "text": "It was removed for security"},
      {"id": "b", "text": "Calling save() per object and being set-based SQL are contradictory goals, so Django provides separate APIs"},
      {"id": "c", "text": "PostgreSQL forbids it"},
      {"id": "d", "text": "bulk_create already does it"}
    ],
    "correct": "b",
    "explanation": "Correctness (per-object lifecycle) and performance (one set-based statement) cannot both hold in one call." }
] }
```

## Database functions and raw SQL

```text
from django.db.models.functions import Concat, Coalesce, Lower, ExtractYear, TruncDate
User.objects.annotate(full_name=Concat("first_name", Value(" "), "last_name"))
Order.objects.annotate(year=ExtractYear("created_at"), date=TruncDate("created_at"))
Product.objects.annotate(price=Coalesce("sale_price", "regular_price"))
```

Raw SQL, for queries the ORM cannot express or DB-specific features:

```text
User.objects.raw("SELECT * FROM auth_user WHERE is_active = %s", [True])

from django.db import connection
with connection.cursor() as cursor:
    cursor.execute("""
        SELECT u.username, COUNT(o.id) AS order_count
        FROM auth_user u LEFT JOIN orders o ON o.user_id = u.id
        GROUP BY u.id HAVING COUNT(o.id) > %s
    """, [10])
    rows = cursor.fetchall()
```

Always parameterise (`%s` plus params), never f-strings.

```knowledge-check
{ "questions": [
  { "id": "ip45-django-raw-q1", "type": "mcq",
    "prompt": "How do you pass a user-supplied value into cursor.execute safely?",
    "options": [
      {"id": "a", "text": "f-string formatting with quotes"},
      {"id": "b", "text": "%s placeholders with a separate params list"},
      {"id": "c", "text": "str.replace on the SQL"},
      {"id": "d", "text": "Escape it manually with re"}
    ],
    "correct": "b",
    "explanation": "The driver binds parameters, which prevents SQL injection; string-built SQL does not." },
  { "id": "ip45-django-raw-q2", "type": "mcq",
    "prompt": "Which function returns the first non-NULL of two columns?",
    "options": [
      {"id": "a", "text": "Concat"},
      {"id": "b", "text": "Lower"},
      {"id": "c", "text": "Coalesce"},
      {"id": "d", "text": "TruncDate"}
    ],
    "correct": "c",
    "explanation": "Coalesce(a, b) maps to SQL COALESCE." }
] }
```

## Debugging and testing queries

```text
print(qs.query)                                   # SQL
from django.db import connection, reset_queries
reset_queries(); ...; print(len(connection.queries))   # needs DEBUG=True
User.objects.filter(is_active=True).explain(analyze=True)
```

```text
class QueryTests(TestCase):
    def test_no_n_plus_1(self):
        with self.assertNumQueries(1):
            list(User.objects.select_related("profile"))

    def test_atomic_rollback(self):
        try:
            with transaction.atomic():
                User.objects.create(username="test")
                raise ValueError()
        except ValueError:
            pass
        self.assertEqual(User.objects.count(), 0)
```

Correction worth remembering: a `select_related` fetch is a single JOIN query, so `assertNumQueries(1)`, not 2.

```knowledge-check
{ "questions": [
  { "id": "ip45-django-debug-q1", "type": "mcq",
    "prompt": "connection.queries only records SQL when:",
    "options": [
      {"id": "a", "text": "DEBUG=True"},
      {"id": "b", "text": "DEBUG=False"},
      {"id": "c", "text": "CONN_MAX_AGE=0"},
      {"id": "d", "text": "Always"}
    ],
    "correct": "a",
    "explanation": "Query logging is only on with DEBUG=True (tests use CaptureQueriesContext/assertNumQueries instead)." },
  { "id": "ip45-django-debug-q2", "type": "mcq",
    "prompt": "How many queries does list(User.objects.select_related('profile')) run?",
    "options": [
      {"id": "a", "text": "1, a single JOIN"},
      {"id": "b", "text": "2"},
      {"id": "c", "text": "N + 1"},
      {"id": "d", "text": "0"}
    ],
    "correct": "a",
    "explanation": "select_related joins in SQL; prefetch_related is the one that uses a second query." }
] }
```

## Pitfalls and large datasets

- `if User.objects.filter(...)` loads rows; use `.exists()`.
- `filter(orders__status="completed").annotate(Count("orders"))` also drops users with no completed orders and counts only completed ones. For a per-user conditional count use `Count("orders", filter=Q(orders__status="completed"))`.
- `if order.user and ...` fetches the user; check `order.user_id` first when you only need to know it is set.

```text
for user in User.objects.iterator(chunk_size=1000):   # stream, don't cache everything
    process(user)

last_id = 0
while True:                                           # keyset batches
    batch = list(Article.objects.filter(id__gt=last_id).order_by("id")[:1000])
    if not batch:
        break
    for a in batch:
        a.slug = slugify(a.title)
    Article.objects.bulk_update(batch, ["slug"])
    last_id = batch[-1].id
```

```knowledge-check
{ "questions": [
  { "id": "ip45-django-pitfall-q1", "type": "mcq",
    "prompt": "You need each user's count of completed orders, keeping users with zero. Which is correct?",
    "options": [
      {"id": "a", "text": "filter(orders__status='completed').annotate(n=Count('orders'))"},
      {"id": "b", "text": "annotate(n=Count('orders', filter=Q(orders__status='completed')))"},
      {"id": "c", "text": "annotate(n=Count('orders')).filter(status='completed')"},
      {"id": "d", "text": "exclude(orders__status='pending')"}
    ],
    "correct": "b",
    "explanation": "The filter inside Count keeps all users and counts only matching orders; filtering first drops users with none." },
  { "id": "ip45-django-pitfall-q2", "type": "mcq",
    "prompt": "Why use the keyset batch loop with bulk_update instead of one big loop with save()?",
    "options": [
      {"id": "a", "text": "Bounded memory, no OFFSET cost, and one UPDATE batch per chunk"},
      {"id": "b", "text": "It triggers signals"},
      {"id": "c", "text": "It uses select_for_update"},
      {"id": "d", "text": "It avoids indexes"}
    ],
    "correct": "a",
    "explanation": "Chunks by id > last_id are index-seekable and cheap in memory, and bulk_update batches the writes (at the cost of skipping save())." }
] }
```

## Caching, pooling and replicas

```text
from django.core.cache import cache
stats = cache.get("site_stats")
if stats is None:
    stats = {"users": User.objects.count(), "orders": Order.objects.count()}
    cache.set("site_stats", stats, timeout=300)
```

```text
DATABASES = {"default": {"ENGINE": "django.db.backends.postgresql", "CONN_MAX_AGE": 600,  # persistent connections
                         "OPTIONS": {"connect_timeout": 10}},
             "replica": {...}}

class ReplicaRouter:
    def db_for_read(self, model, **hints): return "replica"
    def db_for_write(self, model, **hints): return "default"

User.objects.using("replica").all()
```

Beware replica lag for read-after-write; route those reads to `default`. For real pooling use PgBouncer or Django 5.1+ `OPTIONS: {"pool": True}` (psycopg 3).

```knowledge-check
{ "questions": [
  { "id": "ip45-django-pool-q1", "type": "mcq",
    "prompt": "What does CONN_MAX_AGE=600 do?",
    "options": [
      {"id": "a", "text": "Keeps database connections open and reused for up to 600 seconds instead of one per request"},
      {"id": "b", "text": "Caches queries for 600 seconds"},
      {"id": "c", "text": "Limits a query to 600 ms"},
      {"id": "d", "text": "Expires sessions"}
    ],
    "correct": "a",
    "explanation": "Persistent connections avoid reconnect cost per request; true pooling still needs PgBouncer or the built-in pool option." },
  { "id": "ip45-django-pool-q2", "type": "mcq",
    "prompt": "A user saves a record and the next page, served from a read replica, does not show it. This is:",
    "options": [
      {"id": "a", "text": "Replica lag; route read-after-write to the default database"},
      {"id": "b", "text": "A cache bug in Django"},
      {"id": "c", "text": "A missing index"},
      {"id": "d", "text": "Autocommit being off"}
    ],
    "correct": "a",
    "explanation": "Replication is asynchronous; reads that must see a just-made write should go to the primary." }
] }
```

## Key takeaways

- Pessimistic locking: `select_for_update` inside `atomic()` (`nowait`, `skip_locked`, `of`); optimistic: version column with a conditional `update()` where 0 rows means conflict.
- `atomic` nests as savepoints; use `on_commit` for side effects; keep blocks short with no external calls.
- Catch `IntegrityError` only around a nested `atomic()`, or the outer transaction is poisoned (`TransactionManagementError`).
- Postgres defaults to READ COMMITTED; SERIALIZABLE needs retries; deadlocks need an application retry; no distributed transactions (outbox).
- `TestCase` never fires `on_commit`; use `TransactionTestCase`.
- `save()` vs `bulk_*` vs `update()`: lower layers skip signals, `save()` logic and `auto_now`; there is no `bulk_save()` by design.
- Always parameterise raw SQL; use `Count(..., filter=Q())` for conditional counts; check `user_id` instead of loading `user`.
- `iterator(chunk_size)` and keyset batches for large datasets; `CONN_MAX_AGE`, PgBouncer or `pool: True` for connections; mind replica lag.
