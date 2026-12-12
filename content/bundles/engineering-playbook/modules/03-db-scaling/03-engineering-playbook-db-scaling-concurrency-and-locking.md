---
kind: lesson
stable_key: engineering-playbook/db-scaling/concurrency-and-locking
course: engineering-playbook
section: db-scaling
section_title: Database Scaling (Postgres)
section_position: 3
title: 'DB Scaling 3: Concurrency and Locking'
position: 3
estimated_minutes: 15
source:
  - knowledge/System Design/DB Scaling/03 - Concurrency and Locking.md
---


# 03 · Concurrency and Locking

> **Where we are:** ShopKart runs a flash sale: 1 phone left, 5,000 people click "Buy" in the same second. Module 02 showed that the default isolation level won't stop two of them from buying the same phone. This module is about the tools that do: locks, version checks, and a few patterns built on them — booking, job queues, and counters that everyone updates.

---

## Part A — Seeing the race clearly
Here is the naive checkout code:
```python
stock = db.query("SELECT stock FROM products WHERE id = 7")   # both see 1
if stock > 0:
    db.execute("UPDATE products SET stock = stock - 1 WHERE id = 7")
    db.execute("INSERT INTO orders ...")
```
Two requests run it at the same time. Both read `stock = 1`, both pass the `if`, both create an order. We sold one phone twice. The bug is the gap between **checking** and **acting**. Every fix in this module closes that gap in some way.

---

## Part B — Fix 1: let the database check and act in one step
The simplest and often best fix: put the condition inside the UPDATE.
```sql
UPDATE products SET stock = stock - 1
WHERE id = 7 AND stock > 0
RETURNING stock;
```
When two transactions run this, the second one waits for the first one's row lock, then **re-checks the WHERE clause on the latest version**. It sees `stock = 0`, updates zero rows, and your code says "sold out". No gap, no explicit locking.

Add a safety net in the schema so even a buggy code path can't break the rule:
```sql
ALTER TABLE products ADD CONSTRAINT stock_non_negative CHECK (stock >= 0);
-- or for seats: UNIQUE (show_id, seat_no) on bookings
```
Constraints are the last line of defence — the database refuses bad data no matter which code wrote it.

---

## Part C — Fix 2: pessimistic locking ("lock it before you touch it")
Sometimes the logic is too complex for one UPDATE — you need to read several things, call some business rules, then write. Then you lock the row while you work:
```sql
BEGIN;
SELECT * FROM seats WHERE show_id = 9 AND seat_no = 'A1' FOR UPDATE;
-- other transactions trying to lock this row now WAIT here
-- ... check status, apply rules ...
UPDATE seats SET status = 'booked', user_id = 42 WHERE ...;
COMMIT;   -- lock released
```
It's called *pessimistic* because you assume a conflict will happen and prevent it up front.

Variants:
- `FOR UPDATE` — exclusive; others wait.
- `FOR SHARE` — others can also share-lock, but nobody can modify.
- `FOR UPDATE NOWAIT` — don't wait; fail immediately (show "someone else is booking this").
- `FOR UPDATE SKIP LOCKED` — don't wait; just skip rows others have locked (Part F).

Costs: transactions wait for each other, and if you hold the lock while doing something slow (an HTTP call to a payment gateway!), everyone queues behind you. **Never hold a DB lock across a network call.** Locking in different orders also causes deadlocks (Part H).

---

## Part D — Fix 3: optimistic locking ("check nobody changed it when you save")
Think of editing a shared Google Doc offline: you don't lock the doc while you edit; when you save, you check whether someone else saved in the meantime.

Add a `version` column:
```sql
-- read
SELECT id, title, body, version FROM articles WHERE id = 5;   -- version = 7

-- user edits for 3 minutes ...

-- save, only if nobody else saved
UPDATE articles SET body = :new_body, version = version + 1
WHERE id = 5 AND version = 7;
-- 1 row updated  → success
-- 0 rows updated → someone saved first: reload, merge, or show a conflict
```
No locks are held while the user is thinking, which is essential when the "transaction" spans several HTTP requests — you can't keep a DB lock open for 3 minutes. (Django: packages like django-concurrency; or just do it manually.)

### Optimistic or pessimistic?
| Situation | Pick |
|---|---|
| Conflicts are rare, user "think time" is long (forms, documents, profiles) | Optimistic |
| Spans multiple HTTP requests | Optimistic |
| Many people fight for the same row (last seat, flash sale) | Pessimistic or atomic UPDATE |
| Short critical section inside one request | Pessimistic |

Under heavy contention, optimistic locking turns into a storm of retries — that's when you switch.

---

## Part E — Booking the last seat, end to end
Putting it together for "two users book the last seat at the same moment":
1. Claim it atomically: `UPDATE seats SET status='held', user_id=:u, held_until=now()+'10 min' WHERE id=:s AND status='free'` — exactly one wins.
2. The loser gets 0 rows → "seat just taken".
3. Backstop: `UNIQUE (show_id, seat_no)` on bookings.
4. Payment happens **after** the claim, outside the DB transaction; on payment failure or timeout, release the hold.

---

## Part F — Building a job queue on Postgres with SKIP LOCKED
ShopKart needs background jobs: send emails, generate invoices. Several worker processes pull jobs from a `jobs` table. Two problems:
- Two workers must never take the same job.
- Workers shouldn't wait on each other.

`FOR UPDATE` alone solves the first but not the second (worker 2 waits for worker 1's lock on the oldest job). `SKIP LOCKED` solves both: a worker locks the first job nobody else has locked, skipping locked ones.
```sql
WITH next_job AS (
  SELECT id FROM jobs
  WHERE status = 'pending'
  ORDER BY created_at
  LIMIT 1
  FOR UPDATE SKIP LOCKED
)
UPDATE jobs SET status = 'running', started_at = now()
FROM next_job WHERE jobs.id = next_job.id
RETURNING jobs.*;
```
Details that make it production-ready:
- A **partial index** keeps finding pending jobs fast: `CREATE INDEX ON jobs (created_at) WHERE status = 'pending';`
- **Crashed workers**: a job stuck in `running` with an old `started_at` is put back to `pending` by a sweeper (a "visibility timeout").
- Jobs should be **idempotent** — a job may run twice after a crash.
- Delete or archive finished jobs, or the table bloats (module 01).

This comfortably handles hundreds to thousands of jobs per second. Beyond that, or when many consumers need the same event, use a real broker (Kafka, RabbitMQ, SQS).

---

## Part G — The hot row problem: counters everybody updates
A viral post gets 10,000 likes per second, all doing `UPDATE posts SET likes = likes + 1 WHERE id = 1`. Every update needs the same row lock, so they run **one at a time**. Each also creates a dead tuple (module 01). The row becomes a bottleneck no matter how big the server is.

Fixes, from simple to sophisticated:
1. **Buffer in Redis**: `INCR likes:post:1` (in-memory, very fast); a job flushes the total to Postgres every few seconds in a single UPDATE.
2. **Sharded counter**: keep 16 rows for the counter (`post_id, shard 0..15`). Each like increments a random shard, so lock contention spreads 16 ways. Reading = `SUM` of 16 rows.
3. **Append, aggregate later**: insert one row per like (inserts don't fight over one row), and a periodic job rolls them up into a count.
4. Accept approximate counts in the UI ("10K likes").

The same idea applies to hot inventory rows, global sequence counters, rate-limit counters.

---

## Part H — Deadlocks
Transaction 1 locks row A and then wants row B. Transaction 2 has locked row B and wants row A. Each waits for the other forever. Postgres detects this after `deadlock_timeout` (1 second), kills one of them with a "deadlock detected" error, and logs both queries.

Prevent and handle:
- **Always lock in the same order** — e.g. when transferring money between two accounts, lock the lower account ID first.
- Keep transactions short so lock windows are small.
- **Retry** the transaction that was killed — deadlocks under load are normal; retry logic is expected.

---

## Part I — Advisory locks: locks on ideas, not rows
Sometimes you want to lock something that isn't a row: "only one server should run the nightly invoice cron", "process one tenant's imports at a time". Postgres **advisory locks** lock an arbitrary number you choose:
```sql
SELECT pg_try_advisory_lock(42);                       -- true if you got it
SELECT pg_advisory_xact_lock(hashtext('tenant:17'));   -- held until COMMIT
```
Prefer the `_xact_` (transaction-level) versions: session-level ones break when a connection pooler hands your connection to someone else between transactions (module 06).

---

## Recap in plain words
- Races happen in the gap between checking and acting.
- Best fix: let one UPDATE check and act, plus a constraint as backstop.
- Pessimistic locking (`FOR UPDATE`) for short, contended work; optimistic (version column) for long, rarely-conflicting edits.
- `SKIP LOCKED` turns a table into a safe, parallel job queue.
- Hot rows can't be fixed with hardware — spread or buffer the writes.
- Lock in a consistent order and retry on deadlock.

**Next:** our data is correct now. But as tables grow, pages load slowly. Why is a query slow, and how do indexes fix it? → **4. Indexes and Slow Queries**

---

## Interview questions
> [!question]- Two users book the last seat at the same moment. How do you prevent overbooking?
> An atomic conditional UPDATE (`... WHERE status='free'`), so exactly one claim succeeds, or `SELECT ... FOR UPDATE` around the logic, with a UNIQUE constraint as a backstop. Payment happens after the hold. (Parts B, C, E)

> [!question]- How do you build a job queue on Postgres?
> Claim with `FOR UPDATE SKIP LOCKED`, keep a partial index on pending jobs, requeue stuck jobs with a visibility timeout, make jobs idempotent and clean up finished ones. (Part F)

> [!question]- A "likes" counter row is a write hotspot. How do you scale it?
> Redis INCR with a periodic flush, sharded counter rows summed on read, or append-only events aggregated later. (Part G)

> [!question]- When do you choose optimistic locking over pessimistic locking?
> Optimistic for rare conflicts, long think time, or work spanning several requests. Pessimistic for high contention on the same rows and short critical sections. (Part D)

> [!question]- How do you debug a deadlock?
> Read the "deadlock detected" log entry with both queries, find the inconsistent lock order, enforce a consistent order, keep transactions short and retry. (Part H)

## Self-check
- [ ] I can explain the check-then-act gap with the phone example.
- [ ] I can write the atomic UPDATE and the optimistic-locking UPDATE.
- [ ] I can write the SKIP LOCKED job claim from memory.
- [ ] I can give three hot-counter fixes.
- [ ] I can explain why session advisory locks break behind a pooler.
