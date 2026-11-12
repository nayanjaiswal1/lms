---
kind: lesson
id_key: interview-prep-45/note-django-orm-queries
course: interview-prep-45
section: backend-django
section_title: "Django"
section_position: 7
section_group: "Backend"
title: "Notes: Django ORM Basics and Query Patterns"
position: 20
estimated_minutes: 25
source:
    - orm.md
---

This lesson fills the ORM gaps around the existing lessons: it covers model fields, CRUD semantics, lookups, delete rules, relations, and the expression toolkit (`Q`, `F`, `aggregate`, `annotate`, `Subquery`, `Exists`, `Case/When`). It builds on the lazy queryset, `select_related`/`prefetch_related`, manager and `bulk_create` material in the ORM and querysets lesson (position 3), and does not repeat it. The next lesson covers locking, transactions and bulk-write layering.

## Models and field options

```text
class Author(models.Model):
    name = models.CharField(max_length=100)
    email = models.EmailField(unique=True)
    bio = models.TextField(blank=True)
    born = models.DateField(null=True, blank=True)
    is_active = models.BooleanField(default=True)
    created_at = models.DateTimeField(auto_now_add=True)   # set once on insert
    updated_at = models.DateTimeField(auto_now=True)       # set on every save()

    class Meta:
        db_table = "authors"
        ordering = ["name"]

class Book(models.Model):
    title = models.CharField(max_length=200)
    price = models.DecimalField(max_digits=8, decimal_places=2)
    published = models.DateField()
    author = models.ForeignKey(Author, on_delete=models.CASCADE, related_name="books")
    tags = models.ManyToManyField("Tag", related_name="books", blank=True)

    class Meta:
        indexes = [models.Index(fields=["published", "title"])]

class Profile(models.Model):
    author = models.OneToOneField(Author, on_delete=models.CASCADE, related_name="profile")
    website = models.URLField(blank=True)
```

`null` is database-level (NULL allowed); `blank` is validation-level (a form or serializer may leave it empty). For string fields use `blank=True` alone, not `null=True`, so you do not get two different "empty" values (`""` and `NULL`).

```knowledge-check
{ "questions": [
  { "id": "ip45-django-orm-fields-q1", "type": "mcq",
    "prompt": "What is the difference between null=True and blank=True?",
    "options": [
      {"id": "a", "text": "null allows NULL in the database; blank lets validation (forms/serializers) accept an empty value"},
      {"id": "b", "text": "null is validation-level and blank is database-level"},
      {"id": "c", "text": "They are aliases"},
      {"id": "d", "text": "blank only applies to ForeignKeys"}
    ],
    "correct": "a",
    "explanation": "null is a column constraint; blank is checked by validation. Text fields normally use blank=True only, to avoid two empty representations." },
  { "id": "ip45-django-orm-fields-q2", "type": "mcq",
    "prompt": "Which field option sets a timestamp on every save() call?",
    "options": [
      {"id": "a", "text": "auto_now_add=True"},
      {"id": "b", "text": "auto_now=True"},
      {"id": "c", "text": "default=now"},
      {"id": "d", "text": "db_index=True"}
    ],
    "correct": "b",
    "explanation": "auto_now updates on every save(); auto_now_add is set only once on insert." }
] }
```

## Create, read and get_or_create

```text
Author.objects.create(name="Ann", email="ann@x.com")          # INSERT, returns the instance
a = Author(name="Bob", email="bob@x.com"); a.save()           # same, but you can set attrs first
Author.objects.bulk_create([Author(name=n, email=f"{n}@x.com") for n in names])  # 1 query, no save()/signals

obj, created = Author.objects.get_or_create(email="ann@x.com", defaults={"name": "Ann"})
obj, created = Author.objects.update_or_create(email="ann@x.com", defaults={"name": "Ann B"})  # upsert
```

`get_or_create` and `update_or_create` run in a transaction and handle the unique-constraint race, but only if the lookup kwargs are backed by a unique constraint.

```text
Author.objects.all()
Author.objects.get(pk=1)          # exactly one row, else raises
try:
    Author.objects.get(email=e)
except Author.DoesNotExist: ...
except Author.MultipleObjectsReturned: ...

Author.objects.first(); Author.objects.last()    # None if empty (no exception); orders by pk if unordered
Author.objects.values("id", "name")              # list of dicts
Author.objects.values_list("name", flat=True)    # flat list of values
Author.objects.all()[:10]                        # LIMIT 10
```

```knowledge-check
{ "questions": [
  { "id": "ip45-django-orm-crud-q1", "type": "mcq",
    "prompt": "When is get_or_create actually safe against concurrent duplicate inserts?",
    "options": [
      {"id": "a", "text": "Always, Django locks the table"},
      {"id": "b", "text": "Only when the lookup fields are backed by a unique constraint"},
      {"id": "c", "text": "Only when wrapped in select_for_update"},
      {"id": "d", "text": "Only with bulk_create"}
    ],
    "correct": "b",
    "explanation": "The method handles the race by catching the unique-constraint violation and re-fetching, so without a unique constraint two rows can be created." },
  { "id": "ip45-django-orm-crud-q2", "type": "mcq",
    "prompt": "What does Model.objects.first() return on an empty table?",
    "options": [
      {"id": "a", "text": "Raises DoesNotExist"},
      {"id": "b", "text": "An empty queryset"},
      {"id": "c", "text": "None"},
      {"id": "d", "text": "Raises IndexError"}
    ],
    "correct": "c",
    "explanation": "first()/last() return None for no rows, unlike get() which raises DoesNotExist or MultipleObjectsReturned." }
] }
```

## Filter lookups and chained filters

```text
Author.objects.filter(name__exact="Ann")          # = (default when no lookup given)
Author.objects.filter(name__iexact="ann")         # case-insensitive equality
Author.objects.filter(name__icontains="an")       # ILIKE %an%; also startswith / endswith
Book.objects.filter(price__gt=10, price__lte=50)  # gt, gte, lt, lte
Book.objects.filter(price__range=(10, 50))        # BETWEEN, inclusive
Book.objects.filter(published__year=2024, published__month=3)
Author.objects.filter(born__isnull=True)
Author.objects.filter(id__in=[1, 2, 3])
Author.objects.filter(name__regex=r"^A.*n$")
Author.objects.filter(is_active=True).exclude(email__endswith="@spam.com").order_by("-created_at", "name")
```

Chained `.filter()` calls on a multi-valued relation create separate joins; conditions inside a single `.filter(...)` apply to the same related row.

```knowledge-check
{ "questions": [
  { "id": "ip45-django-orm-lookups-q1", "type": "mcq",
    "prompt": "Author.objects.filter(books__price__gt=10).filter(books__title__icontains='x') differs from one filter(...) with both conditions because:",
    "options": [
      {"id": "a", "text": "Chaining on a multi-valued relation uses separate joins, so the two conditions can match different books"},
      {"id": "b", "text": "The second filter is ignored"},
      {"id": "c", "text": "Chaining forces evaluation of the first queryset"},
      {"id": "d", "text": "There is no difference"}
    ],
    "correct": "a",
    "explanation": "Within one filter() the conditions bind to the same related row; chained filters may each match a different related row." },
  { "id": "ip45-django-orm-lookups-q2", "type": "mcq",
    "prompt": "Which lookup gives an inclusive BETWEEN?",
    "options": [
      {"id": "a", "text": "__in"},
      {"id": "b", "text": "__gt"},
      {"id": "c", "text": "__range"},
      {"id": "d", "text": "__regex"}
    ],
    "correct": "c",
    "explanation": "__range=(lo, hi) compiles to BETWEEN, inclusive on both ends." }
] }
```

## Updates and auto_now

```text
a.name = "New"; a.save(update_fields=["name"])        # UPDATE only that column
Author.objects.filter(is_active=False).update(is_active=True)   # one UPDATE; no save()/signals
Book.objects.update(price=F("price") * 1.1)           # atomic, DB-side math
Book.objects.bulk_update(books, ["price"], batch_size=500)
```

`auto_now` fields are not refreshed by `.update()` or `bulk_update()` unless you include them explicitly.

```knowledge-check
{ "questions": [
  { "id": "ip45-django-orm-update-q1", "type": "mcq",
    "prompt": "You run Book.objects.filter(...).update(price=0). What happens to updated_at (auto_now=True)?",
    "options": [
      {"id": "a", "text": "It is refreshed automatically"},
      {"id": "b", "text": "It is not changed unless you pass it explicitly"},
      {"id": "c", "text": "It is set to NULL"},
      {"id": "d", "text": "Django raises an error"}
    ],
    "correct": "b",
    "explanation": "auto_now is applied in save(); .update() and bulk_update() bypass save(), so set the field yourself." }
] }
```

## Delete, on_delete and soft delete

```text
a.delete()                                        # single instance
Author.objects.filter(is_active=False).delete()   # bulk; returns (count, {label: count})
```

| `on_delete` | Effect when the referenced row is deleted |
|---|---|
| `CASCADE` | delete the referencing rows too |
| `PROTECT` | raise `ProtectedError`, which blocks the delete |
| `SET_NULL` | set the FK to NULL (needs `null=True`) |
| `SET_DEFAULT` | set the FK to its `default` |
| `DO_NOTHING` | do nothing in Django; a DB integrity error unless the DB handles it |

Soft delete: add `deleted_at = DateTimeField(null=True)` (or `is_deleted`), have the default manager filter `deleted_at__isnull=True`, and make `delete()` set the timestamp instead of removing the row. Keep an `all_objects` manager for admin and restore. Unique constraints must then account for deleted rows with a conditional `UniqueConstraint(condition=Q(deleted_at__isnull=True))`.

```knowledge-check
{ "questions": [
  { "id": "ip45-django-orm-delete-q1", "type": "mcq",
    "prompt": "Which on_delete makes deleting a referenced Author fail while Books still point to it?",
    "options": [
      {"id": "a", "text": "CASCADE"},
      {"id": "b", "text": "SET_NULL"},
      {"id": "c", "text": "PROTECT"},
      {"id": "d", "text": "DO_NOTHING"}
    ],
    "correct": "c",
    "explanation": "PROTECT raises ProtectedError. DO_NOTHING leaves it to the database, which may raise an integrity error." },
  { "id": "ip45-django-orm-delete-q2", "type": "mcq",
    "prompt": "Why does a soft-deleted model need a conditional UniqueConstraint?",
    "options": [
      {"id": "a", "text": "So deleted rows still block reuse of the unique value"},
      {"id": "b", "text": "So a new live row can reuse a value held only by a soft-deleted row"},
      {"id": "c", "text": "To speed up the default manager"},
      {"id": "d", "text": "Because soft deletes disable indexes"}
    ],
    "correct": "b",
    "explanation": "Without condition=Q(deleted_at__isnull=True), a soft-deleted row keeps occupying the unique value forever." }
] }
```

## Relations API

```text
book.author                 # forward FK (1 query, cached after first access)
author.books.all()          # reverse FK via related_name (default name: book_set)
author.profile              # reverse OneToOne (raises RelatedObjectDoesNotExist if missing)

book.tags.add(t1, t2)       # M2M API
book.tags.remove(t1)
book.tags.set([t2, t3])     # replace the whole set (diffs, minimal queries)
book.tags.clear()
```

Fix N+1 on these accesses with `select_related` / `prefetch_related` (see the ORM and querysets lesson).

```knowledge-check
{ "questions": [
  { "id": "ip45-django-orm-relations-q1", "type": "mcq",
    "prompt": "What does accessing a reverse OneToOne (author.profile) do when no Profile exists?",
    "options": [
      {"id": "a", "text": "Returns None"},
      {"id": "b", "text": "Raises RelatedObjectDoesNotExist"},
      {"id": "c", "text": "Returns an empty Profile"},
      {"id": "d", "text": "Creates a Profile"}
    ],
    "correct": "b",
    "explanation": "Reverse one-to-one access raises RelatedObjectDoesNotExist (a subclass of DoesNotExist) instead of returning None." },
  { "id": "ip45-django-orm-relations-q2", "type": "mcq",
    "prompt": "What does book.tags.set([t2, t3]) do?",
    "options": [
      {"id": "a", "text": "Adds t2 and t3 to the existing tags"},
      {"id": "b", "text": "Replaces the set, diffing against the current rows"},
      {"id": "c", "text": "Deletes the Tag rows"},
      {"id": "d", "text": "Raises if tags already exist"}
    ],
    "correct": "b",
    "explanation": "set() makes the relation equal to the given objects, adding and removing only what differs." }
] }
```

## Evaluation and caching rules

Beyond lazy evaluation (covered in the querysets lesson), these are the details interviewers probe:

```text
users = User.objects.all()
list(users)   # DB hit, result cached on the QuerySet
list(users)   # uses the cache

User.objects.all().count()   # hit 1 - new QuerySet each time
User.objects.all().count()   # hit 2

users[0]   # query (indexing an unevaluated QuerySet doesn't fill the cache)
users[1]   # another query
```

QuerySets are immutable: every chained call returns a new QuerySet.

| Action | Executes? | Notes |
|---|---|---|
| `.filter()`, `.exclude()` | no | returns a QuerySet |
| `list(qs)`, `for x in qs` | yes | evaluates and caches |
| `.count()` | yes | `SELECT COUNT(*)` |
| `.exists()` | yes | `SELECT 1 ... LIMIT 1` |
| slicing `[5:10]` | yes (when evaluated) | adds `LIMIT/OFFSET` |
| `if qs:` | yes | full evaluation |

```knowledge-check
{ "questions": [
  { "id": "ip45-django-orm-cache-q1", "type": "mcq",
    "prompt": "qs = User.objects.all(); qs[0]; qs[1] runs how many queries?",
    "options": [
      {"id": "a", "text": "1, the result is cached"},
      {"id": "b", "text": "2, indexing an unevaluated queryset does not fill the cache"},
      {"id": "c", "text": "0, it is lazy"},
      {"id": "d", "text": "3"}
    ],
    "correct": "b",
    "explanation": "Each index on an unevaluated queryset issues its own LIMIT query. Iterate or list() first to populate the cache." }
] }
```

## Q objects and F expressions

```text
User.objects.filter(is_active=True, role="admin")              # AND
User.objects.filter(Q(role="admin") | Q(is_superuser=True))    # OR
User.objects.filter((Q(role="admin") | Q(role="mod")) & Q(is_active=True))
User.objects.exclude(role="banned")                            # NOT

Product.objects.filter(stock__lt=F("reorder_level"))           # column vs column
Product.objects.update(stock=F("stock") - 1)                   # atomic, no race
Order.objects.update(total=F("quantity") * F("price"))
```

Why `F()`: the operation happens in the database atomically, with no read-modify-write race and no Python round trip.

```knowledge-check
{ "questions": [
  { "id": "ip45-django-orm-qf-q1", "type": "mcq",
    "prompt": "Why is Product.objects.update(stock=F('stock') - 1) safer than reading stock, subtracting in Python and saving?",
    "options": [
      {"id": "a", "text": "It runs the arithmetic atomically in the database, avoiding a read-modify-write race"},
      {"id": "b", "text": "It fires post_save signals"},
      {"id": "c", "text": "It validates the model"},
      {"id": "d", "text": "It is cached"}
    ],
    "correct": "a",
    "explanation": "The UPDATE ... SET stock = stock - 1 happens in one statement; two concurrent requests cannot overwrite each other's value." },
  { "id": "ip45-django-orm-qf-q2", "type": "mcq",
    "prompt": "How do you express an OR between two conditions in filter()?",
    "options": [
      {"id": "a", "text": "filter(a=1, b=2)"},
      {"id": "b", "text": "filter(Q(a=1) | Q(b=2))"},
      {"id": "c", "text": "filter(a=1).or_(b=2)"},
      {"id": "d", "text": "filter(F(a)=1 | F(b)=2)"}
    ],
    "correct": "b",
    "explanation": "Keyword arguments are ANDed; Q objects combine with | (OR), & (AND) and ~ (NOT)." }
] }
```

## aggregate vs annotate, and conditional aggregation

```text
from django.db.models import Count, Avg, Sum, Max, Min

Order.objects.aggregate(total=Count("id"), avg_amount=Avg("total"), revenue=Sum("total"))
# -> {'total': 150, 'avg_amount': 45.5, 'revenue': 6825}   dict, terminal

users = User.objects.annotate(order_count=Count("orders"))   # per-row value, chainable
for u in users:
    print(u.order_count)
```

Conditional aggregation computes several aggregates in one query:

```text
from django.db.models import Case, When, Sum
Order.objects.aggregate(
    completed=Sum(Case(When(status="completed", then="total"), default=0)),
    pending=Sum(Case(When(status="pending", then="total"), default=0)),
)
# Modern equivalent: Sum("total", filter=Q(status="completed"))
```

```knowledge-check
{ "questions": [
  { "id": "ip45-django-orm-agg-q1", "type": "mcq",
    "prompt": "What is the main difference between aggregate() and annotate()?",
    "options": [
      {"id": "a", "text": "aggregate returns one dict for the whole set (terminal); annotate adds a value to each row and stays chainable"},
      {"id": "b", "text": "annotate returns a dict; aggregate returns a queryset"},
      {"id": "c", "text": "They are identical"},
      {"id": "d", "text": "aggregate needs GROUP BY and annotate does not"}
    ],
    "correct": "a",
    "explanation": "aggregate collapses to a single result dict; annotate attaches per-row values (GROUP BY when aggregating over a relation)." },
  { "id": "ip45-django-orm-agg-q2", "type": "mcq",
    "prompt": "What is the modern replacement for Sum(Case(When(status='completed', then='total'), default=0))?",
    "options": [
      {"id": "a", "text": "Sum('total', filter=Q(status='completed'))"},
      {"id": "b", "text": "Sum('total').where(status='completed')"},
      {"id": "c", "text": "Filter(Sum('total'))"},
      {"id": "d", "text": "Sum('total', when='completed')"}
    ],
    "correct": "a",
    "explanation": "Aggregates accept a filter= argument taking a Q object, which compiles to a FILTER clause or equivalent CASE." }
] }
```

## Subquery, Exists and Case/When

```text
from django.db.models import Subquery, OuterRef, Exists, Value

latest = Order.objects.filter(user=OuterRef("pk")).order_by("-created_at").values("created_at")[:1]
User.objects.annotate(latest_order=Subquery(latest))        # one value from a related table, no JOIN bloat

has_orders = Order.objects.filter(user=OuterRef("pk"))
User.objects.annotate(has_purchased=Exists(has_orders))     # stops at first match, cheaper than COUNT

User.objects.annotate(
    tier=Case(
        When(order_count__gte=100, then=Value("Gold")),
        When(order_count__gte=50, then=Value("Silver")),
        default=Value("Bronze"),
    )
)
```

```knowledge-check
{ "questions": [
  { "id": "ip45-django-orm-subq-q1", "type": "mcq",
    "prompt": "Which tool is right for 'does this user have any orders?' as a boolean annotation?",
    "options": [
      {"id": "a", "text": "Count('orders') > 0 in Python"},
      {"id": "b", "text": "Exists(Order.objects.filter(user=OuterRef('pk')))"},
      {"id": "c", "text": "len(user.orders.all())"},
      {"id": "d", "text": "Subquery with no slice"}
    ],
    "correct": "b",
    "explanation": "Exists compiles to SQL EXISTS and stops at the first match, so it is cheaper than counting." },
  { "id": "ip45-django-orm-subq-q2", "type": "mcq",
    "prompt": "Why does the Subquery for 'latest order date' end with [:1]?",
    "options": [
      {"id": "a", "text": "A scalar subquery must return a single row and column"},
      {"id": "b", "text": "To disable caching"},
      {"id": "c", "text": "To force a JOIN"},
      {"id": "d", "text": "To skip the ORDER BY"}
    ],
    "correct": "a",
    "explanation": "The subquery is used as a value in SELECT, so it must yield one row; order_by + values + [:1] picks the latest." }
] }
```

## Custom Prefetch and field selection

```text
from django.db.models import Prefetch
users = User.objects.prefetch_related(
    Prefetch("orders", queryset=Order.objects.filter(status="completed"), to_attr="completed_orders")
)
for u in users:
    u.completed_orders   # filtered list
```

Fixes for the classic N+1 loop (`for u in users: u.orders.count()`): `annotate(order_count=Count("orders"))` (1 query), or `prefetch_related("orders")` then `len(u.orders.all())` (2 queries; `.count()` on a prefetched manager also uses the cache), or `select_related` for forward FKs.

```text
User.objects.only("id", "email")             # SELECT id, email - touching other fields triggers extra queries
User.objects.defer("bio", "profile_picture") # skip big columns
User.objects.values("id", "email")           # dicts, no model instances
User.objects.values_list("id", "email")      # tuples
User.objects.values_list("email", flat=True) # flat list
```

```knowledge-check
{ "questions": [
  { "id": "ip45-django-orm-prefetch-q1", "type": "mcq",
    "prompt": "What does to_attr in Prefetch('orders', queryset=..., to_attr='completed_orders') give you?",
    "options": [
      {"id": "a", "text": "A plain list of the filtered objects stored on each instance, leaving the normal manager untouched"},
      {"id": "b", "text": "A new database column"},
      {"id": "c", "text": "A cached queryset replacing user.orders"},
      {"id": "d", "text": "Nothing; it is cosmetic"}
    ],
    "correct": "a",
    "explanation": "to_attr stores the prefetched, filtered results under a separate attribute so the unfiltered relation is not clobbered." },
  { "id": "ip45-django-orm-prefetch-q2", "type": "mcq",
    "prompt": "What is the risk of only('id', 'email') followed by accessing user.bio?",
    "options": [
      {"id": "a", "text": "AttributeError"},
      {"id": "b", "text": "An extra query per instance to load the deferred field"},
      {"id": "c", "text": "It returns None"},
      {"id": "d", "text": "A silent cache hit"}
    ],
    "correct": "b",
    "explanation": "Deferred fields load lazily with one query per instance, which recreates an N+1 pattern." }
] }
```

## Pagination and existence checks

```text
from django.core.paginator import Paginator
page = Paginator(User.objects.all(), per_page=20).page(2)
# 2 queries: SELECT COUNT(*); SELECT ... LIMIT 20 OFFSET 20
```

`OFFSET 10000` still scans 10,000 rows (O(n)). Keyset (cursor) pagination keeps constant cost with an index but cannot jump to arbitrary pages:

```text
User.objects.filter(id__gt=last_id).order_by("id")[:20]
# WHERE id > :last_id ORDER BY id LIMIT 20
```

An expensive COUNT on annotated queries is avoided by paginating IDs first, then annotating:

```text
ids = list(User.objects.order_by("id").values_list("id", flat=True)[offset:offset + 20])
users = User.objects.filter(id__in=ids).annotate(order_count=Count("orders"))
```

Existence: `if User.objects.filter(email=email).exists()` runs `SELECT 1 ... LIMIT 1`; `count()` runs `SELECT COUNT(*)`; `len(qs)` or `if qs` loads every row.

```knowledge-check
{ "questions": [
  { "id": "ip45-django-orm-page-q1", "type": "mcq",
    "prompt": "Why is keyset pagination faster than OFFSET for deep pages?",
    "options": [
      {"id": "a", "text": "WHERE id > last_id uses the index and skips scanning the earlier rows"},
      {"id": "b", "text": "It caches all pages"},
      {"id": "c", "text": "It avoids ORDER BY"},
      {"id": "d", "text": "It uses COUNT(*)"}
    ],
    "correct": "a",
    "explanation": "OFFSET n must walk n rows; a keyset predicate seeks directly. The trade-off is no random page jumps." },
  { "id": "ip45-django-orm-page-q2", "type": "mcq",
    "prompt": "Which is the cheapest correct boolean 'is there a match'?",
    "options": [
      {"id": "a", "text": "len(qs) > 0"},
      {"id": "b", "text": "qs.count() > 0"},
      {"id": "c", "text": "qs.exists()"},
      {"id": "d", "text": "bool(list(qs))"}
    ],
    "correct": "c",
    "explanation": "exists() issues SELECT 1 ... LIMIT 1; the others count or load rows." }
] }
```

## Optimisation checklist and interview cheat sheet

Checklist: (1) find N+1 (Debug Toolbar, `len(connection.queries)`); (2) `select_related` for forward FK/O2O; (3) `prefetch_related` for reverse FK/M2M; (4) `annotate` instead of Python loops; (5) `only()`/`defer()` for large fields; (6) index FK and filter/order columns; (7) `exists()` over `count() > 0`; (8) `bulk_create` / `bulk_update`.

| Need | Solution | SQL |
|---|---|---|
| Filter rows | `.filter()` | `WHERE` |
| OR | `Q()` | `OR` |
| Column reference | `F()` | column |
| Aggregate all | `.aggregate()` | `COUNT/SUM/AVG` |
| Per-row aggregate | `.annotate()` | `GROUP BY` |
| Conditional | `Case/When` | `CASE WHEN` |
| One related value | `Subquery()` | `(SELECT ...)` |
| Boolean related check | `Exists()` | `EXISTS` |
| N+1 (FK) | `select_related()` | `JOIN` |
| N+1 (M2M/reverse) | `prefetch_related()` | separate query |

One-liners: select_related vs prefetch_related is a JOIN in one query (FK/O2O) versus a separate query stitched in Python (M2M/reverse FK). Debug a slow query: count queries (N+1?), `.explain(analyze=True)`, missing indexes or seq scans, rewrite with annotations, Debug Toolbar. Insert 100K rows: `bulk_create(objs, batch_size=1000)` (no `save()`/signals). Leaderboard for 10M users: a periodically recomputed indexed rank column or a Redis sorted set, cache the top 100, keyset pagination, a materialised view, and a background job for ranks.

Always ask: how many queries? full models or values? cached? could the DB compute it (annotate)? indexes on filter/order fields? can I batch? Do: think in SQL, measure first, compute in the DB, index, cache, test with production-like data. Don't: loop in Python when you can annotate, use `count() > 0`, touch deferred fields, evaluate QuerySets in conditionals, forget `select_related`/`prefetch_related`.

Real-world rewrite from 1 + 3N queries to 1:

```text
# Before: 1 + 3N queries
for user in User.objects.all():
    user.orders.count()
    user.orders.aggregate(Sum("total"))
    user.orders.order_by("-created_at").first()

# After: 1 query
last_order = Order.objects.filter(user=OuterRef("pk")).order_by("-created_at").values("created_at")[:1]
users = User.objects.annotate(
    order_count=Count("orders"),
    total_spent=Sum("orders__total"),
    last_order_date=Subquery(last_order),
)
```

```knowledge-check
{ "questions": [
  { "id": "ip45-django-orm-cheat-q1", "type": "mcq",
    "prompt": "A loop calls user.orders.count(), user.orders.aggregate(Sum('total')) and user.orders.first() for each user. The best fix is:",
    "options": [
      {"id": "a", "text": "One annotate() with Count, Sum and a Subquery for the latest order"},
      {"id": "b", "text": "Wrap the loop in transaction.atomic"},
      {"id": "c", "text": "Use iterator()"},
      {"id": "d", "text": "Add select_related('orders')"}
    ],
    "correct": "a",
    "explanation": "Compute everything in the database in a single query. select_related cannot follow a reverse FK, and atomic/iterator do not reduce query count." },
  { "id": "ip45-django-orm-cheat-q2", "type": "mcq",
    "prompt": "For a per-row aggregate over a relation you would use:",
    "options": [
      {"id": "a", "text": ".aggregate()"},
      {"id": "b", "text": ".annotate()"},
      {"id": "c", "text": ".extra()"},
      {"id": "d", "text": ".values_list(flat=True)"}
    ],
    "correct": "b",
    "explanation": "annotate attaches a value per row (GROUP BY); aggregate returns one dict for the whole queryset." }
] }
```

## Key takeaways

- `null` is a DB constraint and `blank` is validation; strings use `blank=True` alone.
- `get_or_create`/`update_or_create` are race-safe only with a unique constraint; `first()` returns None, `get()` raises.
- Chained `.filter()` on multi-valued relations means separate joins; one `.filter()` means the same related row.
- `.update()` and `bulk_update()` skip `save()` and `auto_now`; `update_fields` limits the columns written.
- `on_delete`: CASCADE, PROTECT (ProtectedError), SET_NULL, SET_DEFAULT, DO_NOTHING; soft delete needs a conditional unique constraint.
- Reverse OneToOne raises `RelatedObjectDoesNotExist`; M2M `set()` diffs.
- `F()` is atomic DB-side math; `Q` composes OR/NOT; `aggregate` is terminal, `annotate` is per-row; prefer `Sum(filter=Q())`.
- `Subquery`/`OuterRef` fetch one related value, `Exists` is the cheap boolean, `Case/When` is a conditional expression.
- `Prefetch(..., to_attr=...)` filters a prefetch; `only`/`defer` trade queries for columns; keyset beats OFFSET for deep pages.
- `exists()` over `count()` over `len()`.
