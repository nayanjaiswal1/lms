---
kind: lesson
stable_key: engineering-playbook/db-scaling/how-the-app-talks-to-the-db
course: engineering-playbook
section: db-scaling
section_title: Database Scaling (Postgres)
section_position: 3
title: 'DB Scaling 5: How the App Talks to the DB'
position: 5
estimated_minutes: 15
source:
  - knowledge/System Design/DB Scaling/05 - How the App Talks to the DB.md
---


# 05 · How the App Talks to the DB

> **Where we are:** We fixed ShopKart's worst queries with indexes. Yet some pages are still slow, and when we look closely there's no single bad query — the page fires **300 small queries**, or asks for page 50,000 of a list, or imports a 10-million-row file one row at a time. And one day a customer got charged twice because their phone retried a request. This module is about the habits of the application side. (Examples use Django, the same ideas apply to any ORM.)

---

## Part A — The N+1 query problem
Here's innocent-looking code for an "orders" page:
```python
orders = Order.objects.all()[:100]          # 1 query
for order in orders:
    print(order.customer.name)              # 1 query PER order → 100 more
```
One query to get the list, then **N** more queries, one per row: **N+1**. Each query is fast (1 ms), but 101 round trips plus 101 query parses add up — and on a list of 1,000 items it's a second of pure overhead. ORMs make this easy to write because `order.customer` *looks* like a field access.

The fix is to tell the ORM what you'll need up front:
- **`select_related("customer")`** — one query with a SQL JOIN. Use for "forward" single relations: ForeignKey, OneToOne.
- **`prefetch_related("items")`** — a second query `WHERE order_id IN (...)`, stitched together in Python. Use for "many" relations: reverse ForeignKey, ManyToMany.
- **`Prefetch("items", queryset=Item.objects.filter(active=True))`** — prefetch with a filter.

```python
orders = Order.objects.select_related("customer").prefetch_related("items")[:100]   # 2 queries total
```
How to catch it: django-debug-toolbar shows query counts per page; in tests, `assertNumQueries(2)` fails the build when someone reintroduces N+1.

---

## Part B — Pagination: why page 50,000 is slow
The usual pagination:
```sql
SELECT * FROM posts ORDER BY created_at DESC LIMIT 20 OFFSET 1000000;
```
OFFSET doesn't "jump" anywhere. Postgres must produce the first **1,000,020** rows in order and throw away the first million. Page 1 is fast; page 50,000 reads a million rows. It also gives wrong results when data changes: if a new post arrives while you're on page 3, everything shifts by one and you see a duplicate on page 4.

### Keyset (cursor) pagination
Instead of "skip N rows", say "**continue after the last row I saw**":
```sql
-- first page
SELECT * FROM posts ORDER BY created_at DESC, id DESC LIMIT 20;

-- next page: pass the last row's (created_at, id) as the cursor
SELECT * FROM posts
WHERE (created_at, id) < (:last_created_at, :last_id)
ORDER BY created_at DESC, id DESC
LIMIT 20;
```
With an index on `(created_at, id)`, Postgres jumps straight to the cursor position — page 50,000 is as fast as page 1. New inserts don't shift anything.
- The `id` is a **tiebreaker** so the order is unique even when two posts share a timestamp.
- Trade-off: no "jump to page 734" — just next/previous. That's fine for feeds, infinite scroll and APIs (DRF has `CursorPagination`). Admin pages that truly need page numbers can keep OFFSET with a cap.

---

## Part C — Inserting lots of rows fast
ShopKart imports a supplier catalog of 10 million rows. Row by row, with autocommit, that's 10 million round trips **and** 10 million commits (each commit waits for a WAL flush, module 01). Hours.

From fastest to slowest:
1. **`COPY`** — Postgres's bulk-load command; streams data in one go. Often 10–50× faster than INSERTs.
   ```python
   with conn.cursor() as cur, cur.copy("COPY products (sku, name, price) FROM STDIN") as copy:
       for row in rows:
           copy.write_row(row)
   ```
2. **Multi-row INSERT in batches** — `INSERT ... VALUES (...), (...), ...` with 1,000–10,000 rows per statement. Django: `Product.objects.bulk_create(objs, batch_size=5000)`.
3. **At least: many rows per transaction**, not one commit per row.

For a big one-off load into a table:
- Drop or delay non-essential indexes and foreign keys, load, then rebuild them (CONCURRENTLY if the table is live) — building an index once is cheaper than updating it 10 million times.
- Load into a staging table first, validate, then `INSERT ... SELECT` into the real one. If the staging data can be re-downloaded, make it `UNLOGGED` (no WAL, much faster, but lost on crash).
- Run `ANALYZE` afterwards so the planner knows the new data.

---

## Part D — Batching everything else
The same principle — fewer, bigger operations — applies everywhere:
- Fetch many by ID in one query: `WHERE id = ANY(:ids)` instead of a loop.
- Update in chunks, delete in chunks (module 12).
- Aggregate counters before writing them (module 03, hot rows).
Every round trip has fixed overhead; batching amortizes it.

---

## Part E — Safe retries with idempotency keys
### The problem
A customer taps "Pay". ShopKart's server charges the card and saves the payment — but the response is lost on a flaky mobile network. The app, seeing a timeout, **retries**. The server happily charges again. The customer paid twice.

The server can't tell "a retry of the same payment" from "a new payment for the same amount" — unless the client tells it.

### The idea
The client generates a unique **idempotency key** (a UUID) for each *logical* action and sends it with every attempt:
```
POST /payments
Idempotency-Key: 3f2a9c1e-...
```
The server:
1. Tries to insert the key into an `idempotency_keys` table with a **UNIQUE** constraint, status `in_progress`.
2. If the insert succeeds → this is the first attempt: do the work, store the response with the key, mark `done` (in the same transaction as the business write where possible).
3. If the key already exists:
   - status `done` → return the **stored response** (no second charge).
   - status `in_progress` → the first attempt is still running → return 409 "try again shortly".
   - same key but a different request body → 422, the client is misusing the key.
4. Expire keys after ~24 hours.

### Make operations naturally idempotent too
Where you can, design writes so repeating them is harmless:
- Unique business keys: `UNIQUE (order_id)` on payments — a second insert fails instead of double-charging.
- Upserts: `INSERT ... ON CONFLICT (sku) DO UPDATE ...`.
- "Set status to paid" is idempotent; "add ₹100" is not.

This idea returns in module 14: messages in event systems are delivered *at least once*, so consumers must be idempotent too.

---

## Recap in plain words
- N+1 = one query per row; fix with select_related / prefetch_related and guard with query-count tests.
- OFFSET reads and discards everything before the page; keyset pagination continues from a cursor in constant time.
- Bulk-load with COPY or batched inserts; build indexes after big loads.
- Batch round trips everywhere.
- Idempotency keys make retries safe; unique constraints make writes naturally idempotent.

**Next:** each request also needs a *connection* to Postgres — and at scale, connections themselves become the bottleneck. Then we'll use a cache to avoid the DB entirely for hot reads. → **6. Connections and Caching**

---

## Interview questions
> [!question]- Why does OFFSET 1000000 get slow, and what do you use instead?
> Postgres has to produce and throw away every skipped row. Use keyset (cursor) pagination on an indexed (created_at, id) — constant time and stable when new rows arrive. (Part B)

> [!question]- How do you insert 10M rows quickly?
> COPY (or batched multi-row INSERT / bulk_create), with indexes and FKs dropped during one-off loads and rebuilt after, a staging table, then ANALYZE. (Part C)

> [!question]- How do you make a payment API safe to retry?
> An idempotency key with a unique constraint that stores the response (handling in-progress and mismatched-payload cases), plus natural idempotency through unique business keys. (Part E)

## Self-check
- [ ] I can spot N+1 in code and say which of select_related / prefetch_related fixes it.
- [ ] I can explain why OFFSET is slow and write a keyset query with a tiebreaker.
- [ ] I can rank COPY / batched insert / row-by-row.
- [ ] I can walk through the idempotency-key flow including the in-progress case.
