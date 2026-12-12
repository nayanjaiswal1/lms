---
kind: lesson
stable_key: engineering-playbook/db-scaling/changing-the-schema-without-downtime
course: engineering-playbook
section: db-scaling
section_title: Database Scaling (Postgres)
section_position: 3
title: 'DB Scaling 11: Changing the Schema Without Downtime'
position: 11
estimated_minutes: 15
source:
  - knowledge/System Design/DB Scaling/11 - Changing the Schema Without Downtime.md
---


# 11 · Changing the Schema Without Downtime

> **Where we are:** ShopKart's `users` table has 200 million rows and serves thousands of queries per second. The product team wants a new column, a renamed field, and the `orders.id` column is running out of integer space. In development, each change is one line of SQL that runs in a millisecond. In production, the same line can freeze the whole site. This module explains why, and the patterns that make schema changes safe.

---

## Part A — Why a "simple" ALTER can take the site down
Two reasons.

**1. Locks.** Most `ALTER TABLE` commands need the strongest lock Postgres has: **ACCESS EXCLUSIVE**. While it's held, nobody can read or write the table — not even a SELECT.

**2. Table rewrites.** Some changes force Postgres to rewrite every row into a new copy of the table (changing a column's type, for example). On 200 million rows, that's many minutes — with the ACCESS EXCLUSIVE lock held the entire time.

And a third, deployment-level reason: during a rolling deploy, **old and new versions of the app run at the same time**. If you rename a column, the old version (still serving traffic) breaks instantly.

---

## Part B — The lock queue trap (the one that surprises everyone)
Even an ALTER that would take 1 millisecond can cause an outage. Here's how:

1. At 14:00:00, an analyst's report is running a 5-minute SELECT on `users`. It holds a weak lock (that's normal; reads lock tables lightly).
2. At 14:00:10, the migration runs `ALTER TABLE users ADD COLUMN nickname text`. It needs ACCESS EXCLUSIVE, which conflicts with the report's lock. So it **waits**.
3. At 14:00:11, a normal user request does `SELECT * FROM users WHERE id = 5`. Postgres grants locks **in order**, and there's an ALTER waiting ahead of it. So this SELECT **waits behind the ALTER**.
4. Every request touching `users` now queues. The connection pool fills in seconds. The site is down — and the ALTER hasn't even started.

```
report (running, weak lock) ◀── ALTER (waiting for exclusive) ◀── every new query (waiting)
```

The fix is simple and should be on **every** migration:
```sql
SET lock_timeout = '3s';          -- give up if we can't get the lock quickly
SET statement_timeout = '15min';
ALTER TABLE users ADD COLUMN nickname text;
```
If the lock isn't available within 3 seconds, the ALTER fails harmlessly instead of blocking everybody; the tool retries a bit later with backoff. Also set `idle_in_transaction_session_timeout` globally so a forgotten open transaction can't hold locks for hours.

---

## Part C — Which changes are cheap and which are dangerous
Knowing this table saves you from most incidents:

| Change | What actually happens |
|---|---|
| ADD COLUMN, nullable | Instant — only the catalog changes |
| ADD COLUMN with a constant DEFAULT (PG 11+) | Instant — default is stored in the catalog |
| ADD COLUMN with a volatile DEFAULT (`now()`, `random()`) | Rewrites the whole table |
| DROP COLUMN | Instant — the column is just hidden |
| RENAME COLUMN | Instant — but breaks app code still using the old name |
| ALTER COLUMN TYPE (most changes, e.g. int → bigint) | Rewrites the table and its indexes |
| SET NOT NULL | Scans the whole table under ACCESS EXCLUSIVE (unless a validated CHECK exists, PG 12+) |
| ADD FOREIGN KEY / CHECK | Scans the whole table — unless added `NOT VALID` |
| CREATE INDEX | Blocks writes the whole time — use CONCURRENTLY (module 04) |

---

## Part D — The core pattern: expand → migrate → contract
The safe way to make any breaking change is to never break anything in a single step. Every step must work with **both** the old and new app code.

- **Expand** — add the new structure alongside the old one.
- **Migrate** — make the app write to both, copy old data over, switch reads.
- **Contract** — remove the old structure once nothing uses it.

### Example: rename `fullname` to `display_name`
1. **Add** `display_name` (nullable — instant).
2. **Deploy code that dual-writes**: every save writes both `fullname` and `display_name`. (Or a database trigger copies one to the other.)
3. **Backfill**: copy `fullname` into `display_name` for all existing rows, in batches (Part E).
4. **Deploy code that reads `display_name`** — ideally behind a feature flag so you can flip back instantly.
5. **Deploy code that stops writing `fullname`.**
6. **Drop `fullname`** — after a safe waiting period.

Six steps and several deploys for a "rename". That's the price of zero downtime — and why teams think hard before renaming things.

---

## Part E — Backfilling 100 million rows safely
The tempting version:
```sql
UPDATE users SET display_name = fullname;   -- don't
```
This is one giant transaction. It writes 100 million new row versions (module 01), generates an enormous amount of WAL (replicas fall far behind — module 08), creates 100 million dead tuples (bloat), holds row locks for its whole duration, and if it fails at 99% it rolls back everything.

Instead, do it in small pieces:
```sql
UPDATE users
SET display_name = fullname
WHERE id > :last_id AND id <= :last_id + 5000
  AND display_name IS NULL;
```
A small script loops over this:
- **Batches by primary key range** (fast with the PK index; never OFFSET).
- **Commits each batch** — short transactions, short locks.
- **Sleeps between batches** and **slows down if replication lag or CPU rises**.
- **Saves `last_id`** so it can resume after a crash (**resumable**), and the `IS NULL` check makes re-running harmless (**idempotent**).
- Lets autovacuum keep up, or runs VACUUM between phases.

---

## Part F — Adding constraints without long locks
Adding `NOT NULL` normally scans the whole table while holding ACCESS EXCLUSIVE. Split it into a cheap step and a non-blocking step:
```sql
-- 1. Add the rule for NEW rows only — instant
ALTER TABLE users ADD CONSTRAINT display_name_nn CHECK (display_name IS NOT NULL) NOT VALID;

-- 2. Check existing rows — scans, but with a weak lock; reads and writes continue
ALTER TABLE users VALIDATE CONSTRAINT display_name_nn;

-- 3. (PG 12+) Real NOT NULL — Postgres sees the validated CHECK and skips the scan
ALTER TABLE users ALTER COLUMN display_name SET NOT NULL;
ALTER TABLE users DROP CONSTRAINT display_name_nn;
```
Foreign keys use the same trick: `ADD CONSTRAINT ... FOREIGN KEY ... NOT VALID`, then `VALIDATE CONSTRAINT`.

---

## Part G — Changing a column's type: int → bigint on a live table
`orders.id` is `int` (max ~2.1 billion) and will overflow soon (module 12). `ALTER COLUMN id TYPE bigint` would rewrite the whole table under an exclusive lock — hours of downtime. Instead, apply expand-contract:
1. `ALTER TABLE orders ADD COLUMN id_new bigint;` — instant.
2. A **trigger** sets `id_new = id` on every insert and update, so new data is always covered.
3. **Backfill** existing rows in batches (Part E).
4. `CREATE UNIQUE INDEX CONCURRENTLY orders_id_new_idx ON orders (id_new);`
5. Make it NOT NULL with the CHECK `NOT VALID` → `VALIDATE` trick (Part F).
6. In **one short transaction** with `lock_timeout`: drop the old primary key, `ADD PRIMARY KEY USING INDEX orders_id_new_idx`, rename `id` → `id_old` and `id_new` → `id`, point the sequence at the new column, drop the trigger.
7. Repeat for every foreign key column that references `orders.id`.
8. Later, drop `id_old`.

---

## Part H — Tools and process
- **Online schema change tools**: gh-ost (MySQL), pg-osc and similar — create a shadow copy of the table with the new schema, keep it in sync, then swap names in an instant.
- **Migration linters** in CI (squawk, django-migration-linter) reject dangerous operations like non-concurrent index creation or volatile defaults.
- **Feature flags** let you switch reads and writes between old and new columns without a deploy, and roll back instantly.
- Separate "schema migration" deploys from "code that uses it" deploys; schema always goes first when expanding and last when contracting.

---

## Recap in plain words
- ALTER takes the strongest lock; some ALTERs rewrite the table; old and new code run together during deploys.
- The lock queue trap: a waiting ALTER blocks everyone behind it — always set `lock_timeout` and retry.
- Know which operations are instant and which rewrite or scan.
- Expand → migrate → contract makes breaking changes safe, one compatible step at a time.
- Backfill in small, resumable, throttled batches.
- NOT VALID + VALIDATE adds constraints without long locks.
- int → bigint: new column, trigger, backfill, concurrent index, quick swap.

**Next:** some tables don't just need new columns — they're simply too big. Old orders, logs, events pile up forever. How do you delete, archive, and manage giant tables? → **12. Old Data and Huge Tables**

---

## Interview questions
> [!question]- How do you add a column to a high-traffic table in production?
> Add it nullable or with a constant default (instant on PG11+), with lock_timeout and retries. Create any index CONCURRENTLY separately. Deploy the schema before code that uses it. (Parts B, C)

> [!question]- How do you rename a column without downtime?
> Expand–contract: add the new column, dual-write, backfill, switch reads (with a flag), stop writing the old column, drop it. (Part D)

> [!question]- How do you backfill 100M rows without hurting production?
> Primary-key range batches, commit each, sleep and throttle on lag and CPU, resumable and idempotent, keep VACUUM up. (Part E)

> [!question]- A migration took a lock and the whole API stalled. What happened, and how do you prevent it?
> The ALTER waited for ACCESS EXCLUSIVE behind a long transaction and every new query queued behind it, or the ALTER rewrote the table. Prevent with lock_timeout plus retry, idle-in-transaction timeouts, migration linting, and non-blocking steps. (Parts A, B)

> [!question]- How do you change a column's type (int → bigint) on a live table?
> New bigint column, sync trigger, batched backfill, concurrent unique index, NOT VALID/VALIDATE, a short swap transaction, and the same for FKs. (Part G)

## Self-check
- [ ] I can explain the lock queue trap as a story.
- [ ] I can say which operations are instant vs rewrite.
- [ ] I can list the six steps for a rename.
- [ ] I can write a batched backfill and say why it's safe.
- [ ] I can do int → bigint step by step.
