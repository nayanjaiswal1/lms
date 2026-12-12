---
kind: lesson
stable_key: interview-prep-45/note-be-postgres-indexes-locks-vacuum
course: interview-prep-45
section: backend-databases
section_title: Databases (PostgreSQL)
section_position: 9
section_group: Backend
title: 'Notes: Postgres Index Choice, Plan Nodes, Row-Lock Modes and Vacuum Internals'
position: 120
estimated_minutes: 30
source:
  - learning/interview-prep-60days/day52-postgresql-deep-dive.md
---

"Indexing" and "Query Optimization" teach the B-tree, selectivity, `EXPLAIN ANALYZE` basics and the leftmost-prefix rule. "Notes: Index Types and the Low-Cardinality Problem" lists the index types. "Transactions and Isolation" covers the isolation levels. "Notes: Deadlocks in Depth" covers lock ordering. "Notes: Fixing a Slow Giant Table" covers `pg_stat_statements`, covering indexes and autovacuum tuning. This note goes one level deeper into the parts those lessons only name. It shows how to choose between GIN, GiST and BRIN with real queries, the checklist for "why isn't Postgres using my index?", the plan nodes the basic lesson skips (bitmap scans, `loops`, buffers), the four row-lock modes and which one Postgres takes for you, how to find the session that is blocking everyone, and what vacuum does that keeps the database from stopping.

## GIN, GiST and BRIN: pick by the shape of the data

A B-tree stores one scalar value per row in sorted order. The other three index types exist because some data is not a single sortable value.

**GIN (inverted index) for "contains" questions.** GIN maps each *element* (a JSONB key or value, an array item, a word) to the rows that contain it, like the index at the back of a book.

```sql
-- Default JSONB operator class: supports @>, ?, ?|, ?&
CREATE INDEX products_attrs_gin ON products USING GIN (attrs);

-- Smaller and faster: supports @> (and the jsonpath operators @?, @@), not the key-exists operators ?, ?|, ?&
CREATE INDEX products_attrs_gin_path ON products USING GIN (attrs jsonb_path_ops);

SELECT * FROM products WHERE attrs @> '{"category": "hardware"}';   -- uses either index
SELECT * FROM products WHERE attrs ? 'discontinued';                -- default opclass only

-- One hot path queried with equality? An expression B-tree is smaller still
CREATE INDEX products_category ON products ((attrs->>'category'));
SELECT * FROM products WHERE attrs->>'category' = 'hardware';       -- uses the expression index
```

The trade-off: GIN is fast to read and slow to write, because one inserted row may add dozens of index entries. Postgres softens this with a "pending list" that batches new entries (`fastupdate`), so reads can slow down a little until the list is merged.

**GiST for "overlaps" and "near" questions.** GiST is a framework for indexes over ranges, geometry, IP networks and tree paths. Its most useful party trick in a backend interview is the **exclusion constraint**, which the database enforces even under concurrency:

```sql
CREATE EXTENSION IF NOT EXISTS btree_gist;   -- lets GiST handle the plain "=" on room_id

CREATE TABLE bookings (
    room_id int,
    during  tstzrange,
    EXCLUDE USING gist (room_id WITH =, during WITH &&)   -- no two overlapping bookings per room
);
```

Two concurrent inserts for the same room and an overlapping time range cannot both commit. Doing this in application code needs locking. Here the index does it.

**BRIN for huge, naturally ordered tables.** BRIN stores only the minimum and maximum value for each range of table blocks (128 pages by default). On an append-only event or audit table, where `created_at` rises with physical position, a BRIN index is a few hundred kilobytes where a B-tree would be gigabytes. Postgres skips every block range whose min/max cannot match.

```sql
CREATE INDEX events_created_brin ON events USING BRIN (created_at);

-- Check that physical order really follows the column before relying on BRIN
SELECT attname, correlation FROM pg_stats
WHERE tablename = 'events' AND attname = 'created_at';   -- close to 1.0 or -1.0 is good
```

If rows arrive out of order, or old rows are updated so new versions land anywhere in the table, the correlation drops and every block range covers almost every value. Then BRIN prunes nothing.

| Question the query asks | Index |
|---|---|
| `=`, `<`, `BETWEEN`, `ORDER BY`, `LIKE 'abc%'` | B-tree |
| Does this JSONB/array/document contain X? Full-text match? | GIN |
| Do these ranges or shapes overlap? What is nearest? No-overlap rule? | GiST |
| Range filter on a giant append-only table, index must be tiny | BRIN |
| Equality only, and you have measured a benefit | Hash (rarely worth it) |

```knowledge-check
{ "questions": [
  { "id": "ip45-be-pg-idx-q1", "type": "mcq",
    "prompt": "A 2 TB append-only audit table is always queried by a created_at range. Index size matters. Which index fits best?",
    "options": [
      {"id":"a","text":"GIN on created_at"},
      {"id":"b","text":"BRIN on created_at, after checking the column's correlation with physical order is close to 1"},
      {"id":"c","text":"Hash on created_at"},
      {"id":"d","text":"GiST on created_at"}],
    "correct": "b",
    "explanation": "BRIN keeps only min/max per block range, so it is tiny, and it prunes well when physical order follows the column, which is true for append-only time data." },
  { "id": "ip45-be-pg-idx-q2", "type": "mcq",
    "prompt": "Which rule can a GiST exclusion constraint enforce that a UNIQUE index cannot?",
    "options": [
      {"id":"a","text":"No two rows with the same email"},
      {"id":"b","text":"No two bookings for the same room whose time ranges overlap"},
      {"id":"c","text":"A non-null foreign key"},
      {"id":"d","text":"A maximum row count"}],
    "correct": "b",
    "explanation": "UNIQUE compares values for equality. EXCLUDE can use any operator the index supports, such as && (overlaps) on ranges." }
] }
```

## "Why isn't Postgres using my index?"

Work through these causes in order before you add another index.

1. **Statistics are stale.** The planner estimates 50 matching rows, the real number is 2 million, or the other way round. Run `ANALYZE orders;` and compare estimated and actual rows again.
2. **The predicate is not sargable** (the planner can't turn it into an index search). The column is wrapped in something the index does not store:
   - a function: `WHERE lower(email) = $1` needs `CREATE INDEX ON users (lower(email))`;
   - arithmetic: `WHERE created_at + interval '1 day' > now()` should be rewritten as `created_at > now() - interval '1 day'`;
   - a type mismatch: comparing a `bigint` column to a `numeric` parameter, or a `text` column to an `int`, adds a cast on the column side;
   - a leading wildcard: `LIKE '%gmail.com'` cannot use a B-tree at all (a trigram GIN index from `pg_trgm` can).
3. **`LIKE 'abc%'` with a non-C collation.** A plain B-tree on `text` under a locale such as `en_US.UTF-8` cannot serve prefix `LIKE`. Create it with `text_pattern_ops`: `CREATE INDEX ON users (email text_pattern_ops);`.
4. **The filter is not selective.** If `status = 'done'` matches 80% of rows, a sequential scan really is cheaper than millions of random heap reads. The fix is a partial index on the rare values, not forcing the index.
5. **The table is small.** Reading a few pages sequentially beats walking an index. A seq scan on a 4,000-row lookup table is correct.

A diagnostic trick, for your own session only, never as a fix:

```sql
SET enable_seqscan = off;     -- make seq scans look extremely expensive to the planner
EXPLAIN ANALYZE SELECT * FROM orders WHERE customer_id = 42 AND status = 'pending';
RESET enable_seqscan;
```

If the forced index plan is much faster, the planner's estimates are wrong (stats, or cost settings such as `random_page_cost` still tuned for spinning disks). If it is slower, the planner was right and the index is the wrong one.

## Plan nodes the basic lesson skips

```text
Hash Join  (actual time=8.4..89.2 rows=1187 loops=1)
  Hash Cond: (o.customer_id = c.id)
  ->  Bitmap Heap Scan on orders o  (actual time=0.9..71.3 rows=1187 loops=1)
        Recheck Cond: ((status = 'pending') AND (created_at > (now() - '7 days'::interval)))
        Heap Blocks: exact=935
        Buffers: shared hit=892 read=43
        ->  Bitmap Index Scan on orders_status_created  (rows=1187 loops=1)
  ->  Hash  (actual time=8.1..8.1 rows=4000 loops=1)
        ->  Seq Scan on customers c  (rows=4000 loops=1)
```

- **Bitmap Index Scan + Bitmap Heap Scan.** Used when "too many rows for one-by-one index lookups, too few for a full scan". Postgres first collects every matching row location into an in-memory bitmap, then reads the heap pages in physical order, once each. It can also combine two indexes with `BitmapAnd` / `BitmapOr`. `Recheck Cond` is always listed, but it only does real work when the bitmap grew too large for `work_mem` and degraded to whole pages (`Heap Blocks: lossy=...`). Then every row on those pages must be re-checked against the condition.
- **Hash Join.** Postgres builds a hash table from the smaller input (here `customers`, 4,000 rows) and probes it with each row of the larger one. A seq scan on the small side is normal. If you see `Batches: 4` or more under the `Hash` node, the hash table spilled to disk, so raise `work_mem` for that query or reduce the input.
- **`loops`.** The `actual time` and `rows` shown on a node are *per loop*. In a nested loop whose inner index scan shows `actual time=0.05 rows=1 loops=20000`, that node costs about 1 second in total, not 0.05 ms.
- **`Buffers: shared hit / read`** (only with `EXPLAIN (ANALYZE, BUFFERS)`). `hit` pages came from Postgres's cache. `read` pages came from the OS (page cache or disk). A query that is fast on its second run and slow on its first is a buffer story, not a plan story.

```knowledge-check
{ "questions": [
  { "id": "ip45-be-pg-plan-q1", "type": "mcq",
    "prompt": "An inner Index Scan node shows actual time=0.040..0.050 rows=1 loops=50000. Roughly how much time does this node account for?",
    "options": [
      {"id":"a","text":"0.05 ms"},
      {"id":"b","text":"About 2.5 seconds, because the per-loop time is multiplied by 50,000 loops"},
      {"id":"c","text":"50 ms"},
      {"id":"d","text":"It cannot be estimated"}],
    "correct": "b",
    "explanation": "EXPLAIN shows per-loop figures. 0.05 ms x 50,000 is 2,500 ms, which is why a nested loop with a huge outer side is often the real bottleneck." },
  { "id": "ip45-be-pg-plan-q2", "type": "mcq",
    "prompt": "WHERE lower(email) = 'a@b.com' does a sequential scan despite an index on email. The fix is:",
    "options": [
      {"id":"a","text":"Run VACUUM FULL"},
      {"id":"b","text":"Create an expression index on lower(email)"},
      {"id":"c","text":"Set enable_seqscan = off in postgresql.conf"},
      {"id":"d","text":"Switch to a hash index on email"}],
    "correct": "b",
    "explanation": "The index stores email, not lower(email), so the predicate is not sargable. An expression index stores exactly what the query compares." }
] }
```

## The four row-lock modes, and which one you already take

Plain `SELECT` never takes a row lock and is never blocked by one. MVCC readers just see the last committed version. Row locks only conflict with *other row locks and writes*.

| Mode | Taken explicitly by | Taken automatically by | Blocks |
|---|---|---|---|
| `FOR UPDATE` | read-then-modify where you may change the key or delete | `DELETE`, `UPDATE` of a key column | every other row-lock mode |
| `FOR NO KEY UPDATE` | read-then-modify of non-key columns | `UPDATE` that does not touch a key column | `FOR UPDATE`, `FOR NO KEY UPDATE`, `FOR SHARE` |
| `FOR SHARE` | "nobody may change this row while I work" | nothing | `FOR UPDATE`, `FOR NO KEY UPDATE` |
| `FOR KEY SHARE` | rarely by hand | inserting a child row: the foreign-key check locks the parent row | only `FOR UPDATE` |

Two interview points come out of this table.

- **You do not need `SELECT ... FOR SHARE` on a parent before inserting a child.** The foreign-key check already takes `FOR KEY SHARE` on the parent row, so the parent cannot be deleted under you. And because an ordinary `UPDATE` of the parent's non-key columns only takes `FOR NO KEY UPDATE`, it does not block child inserts.
- **Prefer `FOR NO KEY UPDATE` for balance-style updates.** `FOR UPDATE` on an `accounts` row also blocks every concurrent insert of a row that references it, such as a new `transactions` row. In Django: `select_for_update(no_key=True)`.

How long to wait for a lock is a separate choice:

```sql
SELECT * FROM accounts WHERE id = 1 FOR UPDATE NOWAIT;   -- error at once if locked
SET LOCAL lock_timeout = '2s';                           -- wait up to 2 s, then error
SELECT * FROM jobs WHERE status = 'pending'
ORDER BY created_at LIMIT 10 FOR UPDATE SKIP LOCKED;     -- take what is free, skip the rest
```

`NOWAIT` suits "fail fast and tell the user". `lock_timeout` suits "a short wait is fine, a stuck transaction is not". `SKIP LOCKED` is only for work queues, where any free row is as good as another. Never use it where the caller needs a specific row.

**The Django ordering trap.** `Account.objects.select_for_update().filter(id__in=[a, b])` locks rows in whatever order the plan returns them, and that order can differ between two transfers. Add `.order_by("id")`. With `ORDER BY`, Postgres locks rows in the sorted order, so every transaction acquires them in the same sequence and the circular wait cannot form.

```python
with transaction.atomic():
    accounts = list(
        Account.objects.select_for_update(no_key=True)
        .filter(id__in=[from_id, to_id])
        .order_by("id")                  # same lock order for every transfer
    )
```

```knowledge-check
{ "questions": [
  { "id": "ip45-be-pg-lock-q1", "type": "mcq",
    "prompt": "Transaction A holds SELECT ... FOR UPDATE on customer 42. Transaction B runs a plain SELECT on customer 42. What happens to B?",
    "options": [
      {"id":"a","text":"B blocks until A commits"},
      {"id":"b","text":"B reads the last committed version immediately; plain SELECT takes no row lock"},
      {"id":"c","text":"B gets a deadlock error"},
      {"id":"d","text":"B reads A's uncommitted changes"}],
    "correct": "b",
    "explanation": "Under MVCC, readers never block on writers. Only other row-lock requests and writes conflict with FOR UPDATE." },
  { "id": "ip45-be-pg-lock-q2", "type": "mcq",
    "prompt": "Why can SELECT ... FOR UPDATE on an accounts row slow down inserts into a transactions table that references it, while FOR NO KEY UPDATE does not?",
    "options": [
      {"id":"a","text":"The child insert takes FOR KEY SHARE on the parent row, which conflicts only with FOR UPDATE"},
      {"id":"b","text":"FOR NO KEY UPDATE does not lock anything"},
      {"id":"c","text":"Inserts always wait for every lock on every table"},
      {"id":"d","text":"FOR UPDATE locks the whole transactions table"}],
    "correct": "a",
    "explanation": "The foreign-key check locks the referenced parent row in FOR KEY SHARE mode. That mode conflicts with FOR UPDATE but not with FOR NO KEY UPDATE." }
] }
```

## Finding the session that is blocking everyone

When requests pile up, find the head of the lock chain instead of guessing:

```sql
SELECT blocked.pid               AS blocked_pid,
       blocked.query             AS blocked_query,
       blocking.pid              AS blocking_pid,
       blocking.state            AS blocking_state,
       now() - blocking.xact_start AS blocking_tx_age,
       blocking.query            AS blocking_last_query
FROM pg_stat_activity AS blocked
JOIN pg_stat_activity AS blocking
  ON blocking.pid = ANY (pg_blocking_pids(blocked.pid));
```

The usual culprit has `state = 'idle in transaction'`: an application opened a transaction, took locks, then went off to call an external API or crashed without rolling back. `blocking_last_query` shows the *last* statement it ran, not necessarily the one that took the lock.

- `SELECT pg_cancel_backend(pid);` cancels the running statement.
- `SELECT pg_terminate_backend(pid);` ends the whole session and rolls back its transaction, which releases its locks.
- Prevent the problem with `idle_in_transaction_session_timeout` (for example `'60s'`) and a `statement_timeout` for web traffic, and never hold a transaction open across a network call.

## What vacuum really protects you from

The slow-table note covers dead tuples and per-table autovacuum thresholds. Three more points come up in deeper rounds.

**`VACUUM` vs `VACUUM FULL`.** Plain `VACUUM` marks dead-tuple space as reusable and runs alongside normal reads and writes. It usually does not shrink the file. `VACUUM FULL` rewrites the whole table into a new file and holds an `ACCESS EXCLUSIVE` lock the entire time, so even `SELECT` waits. On a busy production table, use `pg_repack` (or `pg_squeeze`), which rebuilds online and takes the heavy lock only briefly at the end.

**A long transaction stops vacuum everywhere.** Vacuum can only remove a dead version once no running transaction could still need to see it. One transaction open for six hours holds back that horizon for every table in its database. A replica running a long query with `hot_standby_feedback = on`, or an abandoned replication slot, holds it back for the whole cluster. Dead tuples then pile up on every affected table, however aggressive autovacuum is. Check `backend_xmin` and `xact_start` in `pg_stat_activity` and `pg_replication_slots`.

**Transaction ID wraparound.** Transaction IDs are 32-bit, so they wrap around after about 4 billion, and a row can only be compared safely against IDs within about 2 billion of its own. Vacuum *freezes* old rows, marking them as visible to everyone forever, so their IDs no longer matter. If freezing falls too far behind, Postgres first logs warnings, then **refuses to start any transaction that would assign a new ID** (so all writes stop) until a vacuum catches up. The server is not shut down, but the application is effectively down. Monitor it:

```sql
SELECT datname, age(datfrozenxid) AS xid_age
FROM pg_database ORDER BY xid_age DESC;
-- autovacuum forces an anti-wraparound vacuum at 200 million by default;
-- alert well before 1 billion
```

The usual root causes are the same as for bloat: long-running transactions, abandoned replication slots, or autovacuum throttled so hard it never finishes on the largest table.

```knowledge-check
{ "questions": [
  { "id": "ip45-be-pg-vac-q1", "type": "mcq",
    "prompt": "Autovacuum runs constantly, yet dead tuples keep growing on every table. What is the most likely cause?",
    "options": [
      {"id":"a","text":"The tables have too many indexes"},
      {"id":"b","text":"A long-running or idle-in-transaction session (or an abandoned replication slot) is holding back the xmin horizon, so vacuum cannot remove anything newer"},
      {"id":"c","text":"autovacuum_vacuum_scale_factor is too low"},
      {"id":"d","text":"The tables use BRIN indexes"}],
    "correct": "b",
    "explanation": "Vacuum may only remove versions that no open snapshot can see. One old transaction pins that horizon for every table in its database; a stale replication slot or standby feedback pins it cluster-wide." },
  { "id": "ip45-be-pg-vac-q2", "type": "mcq",
    "prompt": "You need to shrink a bloated, busy production table. Why not VACUUM FULL?",
    "options": [
      {"id":"a","text":"It does not reclaim space"},
      {"id":"b","text":"It holds an ACCESS EXCLUSIVE lock for the whole rewrite, blocking even reads; pg_repack rebuilds online instead"},
      {"id":"c","text":"It drops the indexes permanently"},
      {"id":"d","text":"It only works on partitioned tables"}],
    "correct": "b",
    "explanation": "VACUUM FULL rewrites the table under the strongest lock. pg_repack copies the table while it is still in use and takes the heavy lock only for a short swap at the end." }
] }
```

## Key takeaways

- GIN answers "contains" (JSONB, arrays, full text), GiST answers "overlaps/nearest" and powers exclusion constraints, BRIN is a tiny index for physically ordered giant tables. Use `jsonb_path_ops` or an expression index when only one access pattern matters.
- Index not used? Check stale stats, non-sargable predicates (functions, arithmetic, casts, leading wildcards), `text_pattern_ops` for prefix `LIKE`, low selectivity and tiny tables. `enable_seqscan = off` is a diagnostic only.
- Plan reading: bitmap scans sit between index and seq scans, hash joins build on the smaller side, figures are per loop, buffers separate cache from disk.
- Plain reads never block. FK child inserts take `FOR KEY SHARE` on the parent, so prefer `FOR NO KEY UPDATE` (`no_key=True`) for non-key updates. Lock in a fixed order (`order_by("id")`), and choose `NOWAIT`, `lock_timeout` or `SKIP LOCKED` on purpose.
- Find blockers with `pg_blocking_pids`, kill idle-in-transaction sessions, and set `idle_in_transaction_session_timeout`.
- Use `pg_repack`, not `VACUUM FULL`, on live tables. Long transactions block vacuum database-wide, stale replication slots cluster-wide. Watch `age(datfrozenxid)`: if wraparound protection triggers, Postgres refuses new writes.
