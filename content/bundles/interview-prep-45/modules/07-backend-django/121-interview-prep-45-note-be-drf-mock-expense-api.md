---
kind: lesson
stable_key: interview-prep-45/note-be-drf-mock-expense-api
course: interview-prep-45
section: backend-django
section_title: Django
section_position: 7
section_group: Backend
title: 'Notes: Mock Round, an Expense API in DRF with Follow-ups and SQL'
position: 121
estimated_minutes: 30
source:
  - learning/interview-prep-60days/day55-backend-mock.md
---

The "Backend Mock Round" lesson in the APIs module walks through the round format, rapid-fire fundamentals and a small task API in FastAPI. This note is a second full mock in Django REST Framework: a per-user expense tracker with filtering and a monthly summary, written the way an interviewer expects, followed by the follow-up questions (race conditions, multi-currency, testing ownership) and the 15-minute SQL block that often closes the round. Try each part yourself before opening the answer.

## The prompt and the clarifying questions

> Build an expense API. Users create, read, update and delete their own expenses. An expense has amount, category (food, transport, entertainment, other), date and description. Filter by category and date range. A monthly summary endpoint returns total spent per category. Authenticated users only; nobody sees anyone else's expenses.

Ask before coding, and say why each question matters:

- Can a user ever touch another user's expense? (authorization model)
- Hard or soft delete? (data retention)
- Pagination on the list? (response size)
- Which auth: session, token or JWT? (CSRF and client type)
- Is amount strictly positive, and can a date be in the future? (validation rules)

Then sketch the model and the four endpoints before typing.

## Model

```python
from decimal import Decimal
from django.conf import settings
from django.core.validators import MinValueValidator
from django.db import models

class Expense(models.Model):
    class Category(models.TextChoices):
        FOOD = "food", "Food"
        TRANSPORT = "transport", "Transport"
        ENTERTAINMENT = "entertainment", "Entertainment"
        OTHER = "other", "Other"

    user = models.ForeignKey(settings.AUTH_USER_MODEL, on_delete=models.CASCADE,
                             related_name="expenses")
    amount = models.DecimalField(max_digits=10, decimal_places=2,
                                 validators=[MinValueValidator(Decimal("0.01"))])
    category = models.CharField(max_length=20, choices=Category.choices)
    date = models.DateField()
    description = models.TextField(blank=True, default="")
    created_at = models.DateTimeField(auto_now_add=True)
    updated_at = models.DateTimeField(auto_now=True)

    class Meta:
        ordering = ["-date", "-created_at"]
        indexes = [
            models.Index(fields=["user", "date"]),       # every query starts with user, then a date range
            models.Index(fields=["user", "category"]),
        ]
```

Choices worth narrating: `DecimalField` for money (never float); `settings.AUTH_USER_MODEL`, not `auth.User`; composite indexes led by `user` because every query is per user, which makes separate single-column indexes on `category` and `date` redundant.

## Serializer

```python
from django.utils import timezone
from rest_framework import serializers

class ExpenseSerializer(serializers.ModelSerializer):
    class Meta:
        model = Expense
        fields = ["id", "amount", "category", "date", "description", "created_at", "updated_at"]
        read_only_fields = ["id", "created_at", "updated_at"]

    def validate_date(self, value):
        if value > timezone.localdate():
            raise serializers.ValidationError("Expense date cannot be in the future.")
        return value
```

`user` is not a writable field at all; the view injects it. `ModelSerializer` already builds a `ChoiceField` for `category` and applies the model's `MinValueValidator` to `amount`, so re-validating those by hand is redundant code an interviewer may ask you to delete.

## Views

```python
from datetime import date
from django.db.models import Count, Sum
from django.utils.dateparse import parse_date
from rest_framework import generics, status
from rest_framework.response import Response
from rest_framework.views import APIView

class ExpenseListCreateView(generics.ListCreateAPIView):
    serializer_class = ExpenseSerializer

    def get_queryset(self):
        qs = Expense.objects.filter(user=self.request.user)
        params = self.request.query_params
        if category := params.get("category"):
            qs = qs.filter(category=category)
        if (d := parse_date(params.get("date_from", ""))) is not None:
            qs = qs.filter(date__gte=d)
        if (d := parse_date(params.get("date_to", ""))) is not None:
            qs = qs.filter(date__lte=d)
        return qs

    def perform_create(self, serializer):
        serializer.save(user=self.request.user)

class ExpenseDetailView(generics.RetrieveUpdateDestroyAPIView):
    serializer_class = ExpenseSerializer

    def get_queryset(self):
        return Expense.objects.filter(user=self.request.user)   # someone else's id -> 404

class MonthlySummaryView(APIView):
    def get(self, request):
        today = timezone.localdate()
        try:
            year = int(request.query_params.get("year", today.year))
            month = int(request.query_params.get("month", today.month))
            start = date(year, month, 1)                      # raises ValueError for month 13
        except ValueError:
            return Response({"detail": "Invalid year or month."}, status=status.HTTP_400_BAD_REQUEST)
        end = date(year + (month == 12), month % 12 + 1, 1)

        rows = (Expense.objects
                .filter(user=request.user, date__gte=start, date__lt=end)   # index-friendly range
                .values("category")
                .annotate(total=Sum("amount"), count=Count("id"))
                .order_by("-total"))
        return Response({"year": year, "month": month, "summary": list(rows)})
```

```python
urlpatterns = [
    path("", ExpenseListCreateView.as_view()),
    path("summary/", MonthlySummaryView.as_view()),
    path("<int:pk>/", ExpenseDetailView.as_view()),
]
```

Global settings set `IsAuthenticated` and pagination, so the views do not repeat them. Details to point out:

- `.values("category").annotate(...)` is the ORM's `GROUP BY category`.
- The summary filters on a half-open date range rather than `date__month=`, which compiles to `EXTRACT(MONTH ...)` and cannot use the `(user, date)` index.
- An unparseable `date_from` is ignored here; say whether you would rather return 400. For larger filter sets, `django-filter` with a `FilterSet` replaces the hand-written parsing.

## Follow-up questions with model answers

**Why filter by user in `get_queryset()` rather than only an `IsOwner` permission?** Another user's id returns 404, which does not confirm the row exists, and the list endpoint is protected too, because object permissions never run on `list`. An object-level permission can remain as defence in depth.

**Is there a race condition?** Not for independent inserts. Add a rule like "reject an expense if this month's total would exceed the budget" and you have a check-then-act (TOCTOU) race: two requests both read 450 of 500 and both insert 40. Fix it by serialising per user inside `transaction.atomic()`: lock the user's budget row with `select_for_update()`, re-check, then insert. Locking only the existing expense rows is not enough, because a lock on existing rows does not block a concurrent insert of a new one.

**How would you rate-limit creation?** A `ScopedRateThrottle` with `throttle_scope = "expense-create"` on the view and a rate in `DEFAULT_THROTTLE_RATES`, with the cache backend on Redis so every worker shares one counter.

**How would multi-currency change the design?** Store `currency` (ISO 4217) next to `amount`, plus the converted `amount_base` and the rate used, fixed at the expense date. The summary aggregates `amount_base`. Rates come from a scheduled job, and a stored conversion never changes when today's rate moves.

**How do you test ownership?**

```python
from rest_framework.test import APITestCase

class ExpenseOwnershipTests(APITestCase):
    def setUp(self):
        self.alice = User.objects.create_user("alice", password="x")
        self.bob = User.objects.create_user("bob", password="x")
        self.expense = Expense.objects.create(user=self.alice, amount="50.00",
                                              category="food", date=date.today())

    def test_owner_can_read(self):
        self.client.force_authenticate(self.alice)
        self.assertEqual(self.client.get(f"/api/expenses/{self.expense.id}/").status_code, 200)

    def test_other_user_gets_404(self):
        self.client.force_authenticate(self.bob)
        self.assertEqual(self.client.get(f"/api/expenses/{self.expense.id}/").status_code, 404)

    def test_list_shows_only_own_rows(self):
        self.client.force_authenticate(self.bob)
        self.assertEqual(self.client.get("/api/expenses/").data["count"], 0)
```

```knowledge-check
{ "questions": [
  { "id": "ip45-be-dj-mock-q1", "type": "mcq", "prompt": "Why filter the monthly summary with date__gte/date__lt instead of date__year and date__month?",
    "options": [
      {"id":"a","text":"date__month is not supported on PostgreSQL"},
      {"id":"b","text":"A plain range on the column can use the (user, date) index; EXTRACT(MONTH ...) on the column cannot"},
      {"id":"c","text":"It returns more rows"},
      {"id":"d","text":"It avoids timezone conversion"}],
    "correct": "b",
    "explanation": "Wrapping the column in a function makes the predicate non-sargable for a normal B-tree index." },
  { "id": "ip45-be-dj-mock-q2", "type": "mcq", "prompt": "A monthly budget cap is checked before inserting an expense. Which approach actually prevents two concurrent requests from both passing the check?",
    "options": [
      {"id":"a","text":"select_for_update() on the user's existing expenses"},
      {"id":"b","text":"Lock one per-user row (a budget row) with select_for_update() inside atomic(), then re-check and insert"},
      {"id":"c","text":"Cache the monthly total in Redis"},
      {"id":"d","text":"Validate in the serializer"}],
    "correct": "b",
    "explanation": "Row locks on existing expenses do not block a new insert. Serialising on a single per-user row does." }
] }
```

## The SQL block

**Top 3 spending categories per user.**

```sql
WITH totals AS (
    SELECT user_id, category, SUM(amount) AS total,
           ROW_NUMBER() OVER (PARTITION BY user_id ORDER BY SUM(amount) DESC) AS rn
    FROM expenses_expense
    GROUP BY user_id, category
)
SELECT user_id, category, total
FROM totals
WHERE rn <= 3
ORDER BY user_id, rn;
```

A window function can wrap an aggregate because windows are evaluated after `GROUP BY`. Say which ranking function you chose: `ROW_NUMBER` guarantees exactly three rows, `DENSE_RANK` returns every category tied for a place.

**Users with no expense in the last 30 days, including users with none at all.**

```sql
SELECT u.id, u.username, MAX(e.date) AS last_expense
FROM auth_user u
LEFT JOIN expenses_expense e ON e.user_id = u.id
GROUP BY u.id, u.username
HAVING MAX(e.date) IS NULL OR MAX(e.date) < CURRENT_DATE - INTERVAL '30 days'
ORDER BY last_expense NULLS FIRST;
```

The `LEFT JOIN` keeps users with no expenses (their `MAX` is `NULL`). The `NOT EXISTS (... AND e.date >= CURRENT_DATE - INTERVAL '30 days')` form returns the same users, can stop at the first recent row, and is the version to offer when the last date is not needed.

**Speed up a monthly aggregate that does a sequential scan.**

```sql
SELECT user_id, category, SUM(amount)
FROM expenses_expense
WHERE date >= '2026-01-01' AND date < '2026-02-01'
GROUP BY user_id, category;
-- plan: Seq Scan ... Rows Removed by Filter: 487500
```

The filter keeps about 2.5% of rows, so an index on `date` pays off. A covering index lets Postgres answer from the index alone:

```sql
CREATE INDEX CONCURRENTLY idx_expense_date_cover
    ON expenses_expense (date) INCLUDE (user_id, category, amount);
```

Mention `CONCURRENTLY` (no write lock while it builds), then verify with `EXPLAIN (ANALYZE, BUFFERS)`: expect an Index Only Scan or a Bitmap Heap Scan instead of the Seq Scan. If the table grows to hundreds of millions of rows, range-partition it by month (`PARTITION BY RANGE (date)`) so the planner prunes to one partition and old months can be detached cheaply.

## Key takeaways

- Clarify the authorization, deletion, pagination, auth and validation rules before writing code.
- Owner from `request.user` in `perform_create`; ownership enforced in `get_queryset()`.
- `values().annotate()` for group-by summaries, with index-friendly date ranges.
- Budget caps are check-then-act races: serialise on one locked row per user.
- SQL block: window function over an aggregate for top-N, `LEFT JOIN` plus `HAVING` or `NOT EXISTS` for inactivity, covering index plus `CONCURRENTLY` for the slow scan.
