---
kind: lesson
stable_key: interview-prep-45/note-besys-slow-table-wal-backups
course: interview-prep-45
section: backend-databases
section_title: Databases (PostgreSQL)
section_position: 9
section_group: Backend
title: 'Notes: Fixing a Slow Giant Table, WAL, and Why Replicas Are Not Backups'
position: 100
estimated_minutes: 25
source:
  - learning/interview-prep-60days/day28-database-design.md
---

The Indexing and Query Optimization lessons teach B-trees, composite indexes, selectivity and `EXPLAIN ANALYZE`. The Transactions and Isolation lesson covers ACID. This note adds what those lessons leave out. You get a full answer to "this table has 500 million rows and queries are slow", built on Postgres's statistics views. It also covers covering indexes with `INCLUDE`, declarative partitioning, dead tuples, how the write-ahead log (WAL) makes a commit durable, the replication-versus-backup trap, and a Django router that sends a user's reads to the primary right after that user writes.

## The diagnosis runbook: measure before you index

Interviewers want to see you diagnose before you fix. Saying "add an index" straight away is a weak answer. Work through these steps in order.

**1. Find the queries that actually cost the most.** The `pg_stat_statements` extension keeps running totals for each normalized query.

```sql
-- Top offenders by TOTAL time: a 2 ms query called 5 million times beats a 3 s report run twice
SELECT query, calls, mean_exec_time, total_exec_time
FROM pg_stat_statements
ORDER BY total_exec_time DESC
LIMIT 20;
```

Sort by `total_exec_time` to find where the server spends its time. Sort by `mean_exec_time` to find the queries that make individual users wait.

**2. Look at one plan with buffers.** `EXPLAIN (ANALYZE, BUFFERS) <query>` shows the real plan. Watch for three things: a `Seq Scan` on a large table, estimated rows that are far from actual rows (stale statistics, so run `ANALYZE`), and high `shared read` counts (pages that came from disk instead of cache).

**3. Check how tables and indexes are actually used.**

```sql
-- Tables read mostly by sequential scans: candidates for an index
SELECT relname, seq_scan, idx_scan, n_live_tup, n_dead_tup
FROM pg_stat_user_tables
ORDER BY seq_scan DESC;

-- Indexes never used since stats were last reset: candidates to drop
SELECT s.relname, s.indexrelname, s.idx_scan,
       pg_size_pretty(pg_relation_size(s.indexrelid)) AS size
FROM pg_stat_user_indexes s
JOIN pg_index i ON i.indexrelid = s.indexrelid
WHERE s.idx_scan = 0
  AND NOT i.indisunique;          -- unique/PK indexes enforce constraints even if never scanned
```

Two caveats come up as follow-up questions. These counters cover only the server you query, so an index used only by reports on a replica still shows `idx_scan = 0` on the primary. And the counters restart when statistics are reset. Check every replica before you drop anything.

**4. Fix with targeted indexes**, covered next.

**5. Partition** if the table is time-series data and queries hit a date range.

**6. Move reporting to a read replica** if read load is the bottleneck.

**7. Clean up dead tuples and archive cold rows.**

**8. Shard only when one primary truly cannot keep up.** On Postgres, that usually means Citus or moving hot tenants to separate instances.

## Covering indexes and index-only scans

A normal index lookup finds the key, then fetches the row from the table (the heap). A **covering index** stores the extra columns the query needs, so Postgres can skip the heap entirely.

```sql
CREATE INDEX orders_user_covering
  ON orders (user_id) INCLUDE (status, total_price);

-- Can now be an Index Only Scan:
SELECT status, total_price FROM orders WHERE user_id = 42;
```

`INCLUDE` columns are stored only in the leaf pages. They do not affect sort order or the leftmost-prefix rule, so put filter columns in the key part and add the columns you only select with `INCLUDE`.

The gotcha: an index-only scan still checks the **visibility map** to see whether each heap page is all-visible. On a table with heavy updates and lagging vacuum, the plan shows `Heap Fetches: 48210`, and you lose most of the benefit. Vacuum health and index-only scans go together.

## Partitioning a time-series table

For a 500M-row table where almost every query has a date range, declarative partitioning lets the planner skip whole partitions. This is called **partition pruning**.

```sql
CREATE TABLE events (
    id          bigserial,
    created_at  timestamptz NOT NULL,
    user_id     bigint,
    payload     jsonb,
    PRIMARY KEY (id, created_at)        -- the partition key must be part of every unique constraint
) PARTITION BY RANGE (created_at);

CREATE TABLE events_2026_11 PARTITION OF events
    FOR VALUES FROM ('2026-11-01') TO ('2026-12-01');
CREATE TABLE events_2026_12 PARTITION OF events
    FOR VALUES FROM ('2026-12-01') TO ('2027-01-01');

-- Retention becomes a metadata operation instead of a giant DELETE that bloats the table
ALTER TABLE events DETACH PARTITION events_2026_11;
DROP TABLE events_2026_11;              -- or archive it to cold storage first
```

Things to say in an interview:

- Pruning only happens when the query filters on the partition key. A query by `user_id` alone still touches every partition.
- Unique constraints must include the partition key. That is why the primary key above is `(id, created_at)`.
- Create future partitions ahead of time, with a scheduled job or `pg_partman`. An insert with no matching partition fails unless a `DEFAULT` partition exists.
- Partitioning does not replace indexing. Each partition still needs indexes for its own access paths.

## Dead tuples, VACUUM and archiving

Postgres uses MVCC. An `UPDATE` writes a new row version, and a `DELETE` only marks the old version dead. Those dead tuples stay in the table until vacuum reclaims them. A large table with heavy updates can carry millions of dead tuples, so scans read pages full of garbage.

```sql
SELECT relname, n_dead_tup, last_autovacuum
FROM pg_stat_user_tables
ORDER BY n_dead_tup DESC;

-- The default trigger (20% of rows changed) is far too lazy for a 500M-row table
ALTER TABLE orders SET (autovacuum_vacuum_scale_factor = 0.01,
                        autovacuum_analyze_scale_factor = 0.02);
```

Archive rows that are no longer read, such as orders older than two years, to an archive table or object storage. A smaller active table means smaller indexes, which means more of the table fits in memory.

## WAL: how a commit survives a crash

Postgres writes every change to the **write-ahead log** before it touches the data files. At `COMMIT`, it flushes the WAL record to disk with `fsync`, and only then reports success. The data pages themselves are written later, in the background and at checkpoints.

- **Why it is fast:** appending to the WAL is a sequential write. Updating data pages directly would mean random writes all over the disk.
- **Crash recovery:** on restart, Postgres replays the WAL from the last checkpoint. That rebuilds every committed change that had not reached the data files yet.
- **Replication:** streaming replicas receive this same WAL stream and replay it, which is why they are physically identical copies of the primary.
- **The tuning knob:** `synchronous_commit = off` returns from `COMMIT` before the WAL flush. You can lose the last few hundred milliseconds of commits in a crash, but you never get corruption. That is acceptable for analytics events and not acceptable for payments. You can set it per transaction.

## Replication is not a backup

Replication copies every change to the replicas within milliseconds, including your mistakes. If someone runs `DELETE FROM users;` on the primary, every replica is empty a moment later.

| Goal | Tool |
|---|---|
| High availability (survive a dead server) | Streaming replicas plus automatic failover (e.g. Patroni, managed RDS Multi-AZ) |
| Read scaling | Read replicas |
| Disaster recovery (undo a bad delete, recover from corruption) | Base backups plus continuous WAL archiving, which gives **point-in-time recovery (PITR)** |
| Logical export, moving data between versions | `pg_dump` / `pg_restore` |
| A fast "undo window" | A delayed replica (`recovery_min_apply_delay = '1h'`) that you can stop before it replays the bad statement |

With PITR you can say "restore to 14:31:59, one second before the bad migration". Keep this line ready: **replication protects availability, backups protect data.** An untested backup is not a backup, so schedule restore drills.

One more trap in the same area: CAP applies to *distributed* systems. A single Postgres node has nothing to partition, so calling it "CP" is meaningless. The CP-versus-AP question only comes up once you replicate, for example synchronous replication (writes block if the sync replica is unreachable) versus asynchronous replication (the primary keeps accepting writes and replicas fall behind).

## Read-your-own-writes with a Django router

A basic router sends every read to the replica. That breaks a common flow: the user saves their profile, gets redirected, and the next request reads from a replica that is 300 ms behind, so the old data comes back. The fix is to **pin reads to the primary for a short window after this user writes**. The window has to survive the redirect, so it travels in a cookie.

```python
# routers.py
import time
from contextvars import ContextVar

use_primary: ContextVar[bool] = ContextVar("use_primary", default=False)

class PrimaryReplicaRouter:
    def db_for_read(self, model, **hints):
        return "default" if use_primary.get() else "replica"

    def db_for_write(self, model, **hints):
        return "default"

    def allow_relation(self, obj1, obj2, **hints):
        return True  # both aliases point at the same logical data

    def allow_migrate(self, db, app_label, model_name=None, **hints):
        return db == "default"


# middleware.py
SAFE_METHODS = {"GET", "HEAD", "OPTIONS"}
PIN_SECONDS = 5  # comfortably above your observed p99 replica lag

class PinPrimaryAfterWriteMiddleware:
    def __init__(self, get_response):
        self.get_response = get_response

    def __call__(self, request):
        is_write = request.method not in SAFE_METHODS
        try:
            pinned_until = float(request.COOKIES.get("pin_primary", 0))
        except ValueError:
            pinned_until = 0.0
        token = use_primary.set(is_write or pinned_until > time.time())
        try:
            response = self.get_response(request)
        finally:
            use_primary.reset(token)  # never let a pooled worker carry the flag into the next request
        if is_write:
            response.set_cookie("pin_primary", str(time.time() + PIN_SECONDS),
                                max_age=PIN_SECONDS, httponly=True, samesite="Lax")
        return response
```

Why this design holds up:

- **Write requests read from the primary too.** Django routers know nothing about transactions. Without the pin, a `SELECT` inside `transaction.atomic()` during a write would go to the replica and miss rows the same transaction just wrote.
- **The `reset` in `finally` matters.** Gunicorn threads and ASGI workers are reused between requests, so a flag that is never reset leaks into the next request.
- **The cookie covers the redirect.** A purely in-process flag disappears when the request ends.

```knowledge-check
{ "questions": [
    { "id": "ip45-besys-db-q1", "type": "mcq", "prompt": "An engineer runs an accidental DELETE on the primary. Why do the streaming replicas not help?",
      "options": [
        {"id":"a","text":"Replicas replay the same WAL, so the delete reaches them within moments; recovery needs PITR backups or a delayed replica"},
        {"id":"b","text":"Replicas only store indexes, not table data"},
        {"id":"c","text":"Replicas reject DELETE statements"},
        {"id":"d","text":"Replicas are only updated once a day"}],
      "correct": "a",
      "explanation": "Replication is for availability and read scaling. Recovering from a bad statement needs base backups plus WAL archiving, or a deliberately delayed replica." },
    { "id": "ip45-besys-db-q2", "type": "mcq", "prompt": "A query on orders(user_id) INCLUDE (status) still shows many 'Heap Fetches' in its Index Only Scan. What is the likely cause?",
      "options": [
        {"id":"a","text":"The visibility map is stale because vacuum is falling behind on a heavily updated table"},
        {"id":"b","text":"INCLUDE columns are ignored by the planner"},
        {"id":"c","text":"Index-only scans always visit the heap"},
        {"id":"d","text":"The index needs to be a hash index"}],
      "correct": "a",
      "explanation": "Index-only scans skip the heap only for pages marked all-visible, and vacuum maintains that map." },
    { "id": "ip45-besys-db-q3", "type": "mcq", "prompt": "Why is sorting pg_stat_statements by total_exec_time often more useful than mean_exec_time?",
      "options": [
        {"id":"a","text":"It reveals cheap queries called so often that they dominate server time"},
        {"id":"b","text":"mean_exec_time is always zero"},
        {"id":"c","text":"total_exec_time includes network time to the client"},
        {"id":"d","text":"It only lists queries that use indexes"}],
      "correct": "a",
      "explanation": "Total time shows where the server's capacity goes. Mean time shows which queries hurt individual users the most." }
] }
```

## Key takeaways

- Diagnose first: `pg_stat_statements` for the expensive queries, `EXPLAIN (ANALYZE, BUFFERS)` for one plan, `pg_stat_user_tables` and `pg_stat_user_indexes` for scan patterns and unused indexes. Check replicas before dropping an index.
- `INCLUDE` builds covering indexes. Index-only scans depend on a healthy visibility map.
- Range-partition large time-series tables. Pruning needs the partition key in the `WHERE` clause, and dropping a partition replaces a huge `DELETE`.
- Watch `n_dead_tup` and tighten autovacuum per table on large tables.
- WAL plus `fsync` at commit is what makes data durable. The same WAL stream drives replication.
- Replication is for availability, backups (PITR) are for recovery. Pin a user's reads to the primary after they write.
