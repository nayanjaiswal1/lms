---
kind: lesson
stable_key: interview-prep-45/note-be-django-orm-drf-celery-gotchas
course: interview-prep-45
section: backend-django
section_title: Django
section_position: 7
section_group: Backend
title: 'Notes: ORM, DRF and Celery Traps Interviewers Plant'
position: 120
estimated_minutes: 20
source:
  - learning/interview-prep-60days/day46-django-orm.md
  - learning/interview-prep-60days/day47-django-rest-framework.md
  - learning/interview-prep-60days/day49-async-django-celery.md
  - learning/interview-prep-60days/day51-rest-day-backend-review.md
---

The ORM lessons ("ORM and Querysets", "Django ORM Basics and Query Patterns", "ORM Transactions and Bulk Writes") already teach lazy querysets, `select_related`/`prefetch_related`, `Prefetch(to_attr=...)`, `annotate`/`aggregate` and `assertNumQueries`. The DRF notes cover the view hierarchy, serializers, nested writes and permissions, and the Celery lessons cover retries, `acks_late`, routing and time limits. This note collects the specific traps those lessons do not spell out: counts inflated by joins, prefetch caches that get silently bypassed, `SerializerMethodField` N+1, object scoping that returns 404 instead of 403, serializer context outside a view, and the Celery mistakes that show up in code review.

## Count() across two joins inflates the numbers

```python
# Each author row is joined to every post AND every comment of every post.
Author.objects.annotate(
    post_count=Count("posts"),                 # WRONG once a second join is present
    comment_count=Count("posts__comments"),
)
```

An author with 2 posts and 3 comments on each produces 6 joined rows, so `post_count` comes back as 6. Add `distinct=True` to every `Count` that can be multiplied by another join:

```python
Author.objects.annotate(
    post_count=Count("posts", distinct=True),
    comment_count=Count("posts__comments", distinct=True),
)
```

`distinct=True` fixes `Count` but not `Sum`: summing `posts__amount` next to a join on comments still adds each amount several times, and `Sum(..., distinct=True)` would collapse genuinely equal amounts. For several sums over different relations, compute each one in its own `Subquery` instead.

```knowledge-check
{ "questions": [
  { "id": "ip45-be-dj-trap-q1", "type": "mcq", "prompt": "An author has 2 posts with 3 comments each. Without distinct=True, what does Count('posts') return when the same annotate also counts posts__comments?",
    "options": [
      {"id":"a","text":"2"},
      {"id":"b","text":"3"},
      {"id":"c","text":"6"},
      {"id":"d","text":"5"}],
    "correct": "c",
    "explanation": "The join produces one row per comment, 2 x 3 = 6, and Count counts rows unless told to count distinct ids." }
] }
```

## Three ways to bypass the cache you just built

```python
posts = Post.objects.prefetch_related("comments")

for post in posts:
    post.comments.all()                          # served from the prefetch cache
    post.comments.filter(approved=True)          # NEW query per post: filter() ignores the cache
    post.comments.order_by("-created_at")        # also a new query
```

Push the filtering into the prefetch, `Prefetch("comments", queryset=Comment.objects.filter(approved=True), to_attr="approved")`, or filter in Python over `.all()`.

```python
qs = Post.objects.filter(published=True)
if qs.exists():          # query 1: SELECT 1 ... LIMIT 1, caches nothing
    for p in qs:         # query 2: the real fetch
        ...

rows = list(qs)          # one query; reuse rows for the check and the loop
if rows:
    for p in rows: ...
```

`exists()` is the right call when you only need the yes/no answer. When you are going to iterate anyway, evaluate once.

## SerializerMethodField is where N+1 hides in DRF

```python
class OrderSerializer(serializers.ModelSerializer):
    item_count = serializers.SerializerMethodField()

    def get_item_count(self, obj):
        return obj.items.count()        # one COUNT query per order, even with prefetch_related
```

`count()` on a related manager runs `SELECT COUNT(*)` unless the relation was prefetched, and even then it is easy to break. Push the computation into the queryset and read the attribute:

```python
class OrderViewSet(viewsets.ModelViewSet):
    def get_queryset(self):
        return (Order.objects
                .filter(customer=self.request.user)
                .select_related("customer")
                .annotate(item_count=Count("items")))

class OrderSerializer(serializers.ModelSerializer):
    item_count = serializers.IntegerField(read_only=True)   # reads the annotation
```

Diagnosis order for a slow DRF list endpoint: count queries (debug toolbar, `connection.queries`, `assertNumQueries`), look for per-row queries in serializer methods and nested serializers, fix with `select_related`/`prefetch_related`/`annotate` in `get_queryset()`, then look at indexes.

## Scope by queryset so strangers get 404, not 403

```python
# IDOR: any logged-in user can edit any document by changing the id
class DocumentUpdateView(APIView):
    permission_classes = [IsAuthenticated]
    def put(self, request, doc_id):
        doc = Document.objects.get(id=doc_id)       # also a 500 on a bad id
        ...
```

Checking `doc.owner != request.user` and raising `PermissionDenied` fixes the hole but returns 403, which confirms that document `doc_id` exists. Scoping the lookup returns 404 for both "does not exist" and "not yours":

```python
from django.shortcuts import get_object_or_404

doc = get_object_or_404(Document, id=doc_id, owner=request.user)
```

In generic views and ViewSets the same idea is `get_queryset()` filtered by `request.user`; `get_object()` then 404s on other users' rows, and an object-level permission class stays as a second line of defence. Remember the rule from the permissions lesson: `has_object_permission` never runs on `list`, so the list must be scoped by the queryset regardless.

```knowledge-check
{ "questions": [
  { "id": "ip45-be-dj-trap-q2", "type": "mcq", "prompt": "Why scope get_queryset() by owner instead of relying only on an IsOwner object permission?",
    "options": [
      {"id":"a","text":"Object permissions are slower"},
      {"id":"b","text":"It returns 404 for other users' rows, not leaking existence, and it also protects list(), where object permissions never run"},
      {"id":"c","text":"DRF ignores object permissions on PUT"},
      {"id":"d","text":"It removes the need for authentication"}],
    "correct": "b",
    "explanation": "A queryset filter hides rows from both detail and list endpoints; a 403 would confirm the row exists." }
] }
```

## Serializer context outside a view

ViewSets pass `context={"request": ..., "view": ..., "format": ...}` automatically. In a Celery task, a management command or a service function you must pass it yourself, or any `self.context["request"]` raises `KeyError` and hyperlinked fields cannot build absolute URLs:

```python
serializer = ReportSerializer(report, context={"request": request})
```

When there is no request at all (a background task), design the serializer so it does not need one: pass the user explicitly through `context={"user": user}`.

Two more serializer rules worth saying out loud: inject server-owned fields in `perform_create` (`serializer.save(owner=self.request.user)`) so the client cannot set them, and wrap a nested create (parent plus children) in `transaction.atomic()` so a failing child does not leave an orphaned parent.

## Celery code-review traps

```python
# WRONG: model instance as an argument
send_welcome_email.delay(user=request.user)       # not JSON-serializable (EncodeError), and stale by run time

# RIGHT: pass the id, re-fetch inside the task
send_welcome_email.delay(user_id=request.user.id)

# RIGHT, and only after the row is committed
transaction.on_commit(lambda: send_welcome_email.delay(user_id=user.id))
```

Classify failures before retrying an external call:

| Response | Retry? | How |
|---|---|---|
| Timeout, connection error, 5xx | Yes | exponential backoff with jitter, capped |
| 429 Too Many Requests | Yes | wait for the `Retry-After` header value if present |
| Other 4xx (400, 401, 403, 404) | No | fail fast; retrying cannot fix a bad request |
| Retries exhausted | No | record the failure (a failed-jobs table or DLQ) so someone can replay it |

```python
if response.status_code == 429:
    raise self.retry(countdown=int(response.headers.get("Retry-After", 60)))
```

A stuck or "missing" task, worked from the outside in:

```bash
celery -A proj inspect active      # running right now, on which worker
celery -A proj inspect reserved    # prefetched by a worker but not started
celery -A proj inspect scheduled   # waiting on countdown / eta
celery -A proj status              # which workers are alive
```

Usual causes: an HTTP call with no `timeout`, a DB lock held by another transaction, a chord waiting on a member that never finished, a worker killed by the OOM killer. Always set request timeouts plus `soft_time_limit`/`time_limit`.

Prefer `@shared_task` in Django apps: it binds to whatever Celery app is configured at runtime, so reusable apps do not import the project's `celery.py`.

## Celery, async views or Channels

| Need | Tool |
|---|---|
| Work the user should not wait for (email, PDF, webhook fan-out) | Celery task |
| Recurring job | Celery Beat |
| Several slow I/O calls the response genuinely needs | `async def` view awaiting them concurrently (ASGI) |
| Server pushes to the browser over a persistent connection | Django Channels (WebSockets) |

An async view makes the user's wait shorter; Celery removes the wait. An async view gets no retries, no scheduling and dies with the request.

## Two cross-topic answers

**"A user double-clicks Submit and two identical tasks run."** Dedupe at dispatch with an atomic Redis `SET key NX EX <ttl>` keyed on user plus action (only the first caller wins), and make the task itself idempotent so a duplicate that slips through, or a redelivery after a crash, is harmless.

**"A task sending 10,000 emails fails at number 5,000 and retries."** Without design it re-sends the first 5,000. Record each send in a table with a unique constraint on `(campaign_id, recipient)` and skip recipients already recorded, or split the work into small per-batch tasks with `group()` so a failure retries one batch, not the whole campaign.

```knowledge-check
{ "questions": [
  { "id": "ip45-be-dj-trap-q3", "type": "mcq", "prompt": "An external API returns 404 for a record inside a Celery task. What should the task do?",
    "options": [
      {"id":"a","text":"Retry with exponential backoff"},
      {"id":"b","text":"Fail without retrying and record the failure"},
      {"id":"c","text":"Retry immediately"},
      {"id":"d","text":"Sleep 60 seconds and try again"}],
    "correct": "b",
    "explanation": "A 4xx (other than 429) is a permanent client error. Retrying wastes worker time and cannot succeed." }
] }
```

## Key takeaways

- `Count(..., distinct=True)` whenever a second join can multiply rows; use subqueries for multiple sums.
- `.filter()` or `.order_by()` on a prefetched relation re-queries; filter inside `Prefetch()`.
- Replace per-row `SerializerMethodField` queries with `annotate()` in `get_queryset()`.
- Scope querysets by owner: 404 for strangers, and lists are protected too.
- Celery: pass ids, enqueue on commit, retry only transient errors, honour `Retry-After`, make tasks idempotent.
