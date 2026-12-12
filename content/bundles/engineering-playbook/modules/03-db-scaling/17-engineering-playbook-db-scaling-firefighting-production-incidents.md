---
kind: lesson
stable_key: engineering-playbook/db-scaling/firefighting-production-incidents
course: engineering-playbook
section: db-scaling
section_title: Database Scaling (Postgres)
section_position: 3
title: 'DB Scaling 17: Firefighting Production Incidents'
position: 17
estimated_minutes: 15
source:
  - knowledge/System Design/DB Scaling/17 - Firefighting Production Incidents.md
---


# 17 · Firefighting Production Incidents

> **Where we are:** Everything we've built works — until it doesn't. This module is a set of real incident stories from ShopKart's on-call rotation. Each one reuses ideas from earlier modules (MVCC, VACUUM, locks, WAL, replication slots). The goal is to have a calm, repeatable process for each, so that at 2 AM you're following steps rather than guessing.

---

## Part A — Your two flashlights
Almost every investigation starts with two views.

**`pg_stat_activity` — what is happening right now.** One row per connection:
```sql
SELECT pid, usename, application_name, state,
       wait_event_type, wait_event,
       now() - xact_start  AS txn_age,
       now() - query_start AS query_age,
       left(query, 80)     AS query
FROM pg_stat_activity
WHERE state <> 'idle'
ORDER BY query_age DESC;
```
States to recognize:
- `active` — running a query.
- `idle` — connected, doing nothing (fine).
- `idle in transaction` — opened a transaction and then went quiet. It holds its locks and its old snapshot (blocking VACUUM, module 01). Almost always an application bug.
- `wait_event` — what an active query is waiting for (a lock, disk I/O, a client).

**`pg_stat_statements` — what has been expensive over time.** Aggregates every query shape:
```sql
SELECT calls, round(total_exec_time) AS total_ms, round(mean_exec_time, 1) AS mean_ms,
       rows, left(query, 80) AS query
FROM pg_stat_statements
ORDER BY total_exec_time DESC
LIMIT 10;
```
Add slow-query logging (`log_min_duration_statement = 500ms`) and `auto_explain` (logs the plan of slow queries automatically) so you can see plans after the fact.

---

## Part B — Incident 1: "Database CPU is at 100%"
**The story:** checkout latency jumps from 80 ms to 3 s; DB CPU is pegged.

**The process:**
1. **What's running right now?** pg_stat_activity: many copies of the same query? One monster query running for 20 minutes?
2. **What dominates over time?** pg_stat_statements ordered by total time. Usually one query shape is eating the CPU.
3. **Stop the bleeding first, investigate second.** Cancel runaway queries (`pg_cancel_backend(pid)`), turn off the feature flag or cron job, pause the report, rate-limit the endpoint.
4. **Ask "what changed?"**
   - A new deploy → a new query, or an N+1 loop (module 05).
   - A plan change → statistics shifted, the planner switched from an index to a seq scan (module 04). Compare EXPLAIN plans.
   - A traffic spike → is it legitimate, or a bot?
5. **Fix the root cause** — add the index, rewrite, cache, move reports to a replica.
6. Also check the less obvious: hundreds of active connections fighting for cores (module 06), or autovacuum workers on a huge table.

---

## Part C — Incident 2: "Everything is waiting" — blocking locks
**The story:** requests aren't using CPU — they're just stuck. pg_stat_activity shows many sessions with `wait_event_type = Lock`.

**Find the blocker:**
```sql
SELECT pid, pg_blocking_pids(pid) AS blocked_by, state,
       now() - xact_start AS txn_age, left(query, 80) AS query
FROM pg_stat_activity
WHERE cardinality(pg_blocking_pids(pid)) > 0;
```
Follow `blocked_by` to the root — the session that blocks others but isn't blocked itself. Very often it's an **idle in transaction** session that updated a row and never committed, or a migration waiting for an exclusive lock (the lock queue trap, module 11). For full detail, look at `pg_locks`.

**Resolve:**
- `SELECT pg_cancel_backend(pid);` — cancels the current query; the session survives. Try this first.
- `SELECT pg_terminate_backend(pid);` — kills the whole session and rolls back its transaction. Needed for idle-in-transaction sessions (they have no running query to cancel).

**Prevent:**
- `idle_in_transaction_session_timeout` (e.g. 60 s), `statement_timeout`, `lock_timeout` for migrations.
- Keep transactions short; **never call external APIs inside a DB transaction**.
- `log_lock_waits = on` so long waits get logged.

---

## Part D — Incident 3: "deadlock detected"
**The story:** occasional errors in the logs: `ERROR: deadlock detected`.

What happened (module 03): transaction 1 locked row A and wanted B; transaction 2 locked B and wanted A. Postgres noticed after `deadlock_timeout` (1 s), killed one, and logged both statements.

**Debug:** read the log entry — it names both processes, both queries, and which locks they held and wanted. Find the two code paths. Typical causes: two endpoints updating the same pair of rows in opposite order; batch jobs updating rows in arbitrary order; foreign-key checks combined with updates.

**Fix:** lock rows in a consistent order (sort IDs before `SELECT ... FOR UPDATE`), keep transactions short, and **retry** the failed transaction — occasional deadlocks are expected under concurrency; retries are the normal handling.

---

## Part E — Incident 4: "The table is 400 GB but holds 50 GB of data" — bloat
**The story:** queries on `orders` slowly got worse over weeks. The table and its indexes are many times bigger than the live data.

Background (module 01): every UPDATE/DELETE leaves a dead tuple; VACUUM makes the space reusable. Bloat means VACUUM can't keep up.

**Diagnose:**
- `pg_stat_user_tables`: `n_dead_tup`, `last_autovacuum` — is autovacuum running on this table at all? Is it finishing?
- **What's holding back cleanup?** VACUUM can't remove rows that any snapshot might still need. Look for:
  - long-running transactions or idle-in-transaction sessions (Part A),
  - an inactive or lagging replication slot (module 08),
  - a replica with `hot_standby_feedback = on` running long queries,
  - forgotten prepared transactions (`pg_prepared_xacts`).

**Fix:**
- Remove the blocker (kill the old transaction, drop the dead slot).
- Make autovacuum aggressive for this table: `ALTER TABLE orders SET (autovacuum_vacuum_scale_factor = 0.01);` and raise `autovacuum_vacuum_cost_limit`.
- Reclaim space online with **pg_repack** — not `VACUUM FULL`, which locks the table for the whole rewrite.
- Bloated indexes: `REINDEX INDEX CONCURRENTLY`.

---

## Part F — Incident 5: transaction ID wraparound warnings
**The story:** the logs start saying `WARNING: database "shop" must be vacuumed within 10000000 transactions`.

Background (module 01): transaction IDs are 32-bit; VACUUM must freeze old rows before the counter wraps, or Postgres will **stop accepting writes** to protect the data.

**Respond:**
1. Find the oldest databases and tables:
   ```sql
   SELECT datname, age(datfrozenxid) FROM pg_database ORDER BY 2 DESC;
   SELECT relname, age(relfrozenxid) FROM pg_class WHERE relkind = 'r' ORDER BY 2 DESC LIMIT 10;
   ```
2. Remove whatever blocks VACUUM (same list as bloat: long transactions, stale slots, prepared transactions).
3. Run `VACUUM (FREEZE, VERBOSE)` on the oldest tables; give it resources (`maintenance_work_mem`, cost limits).
4. Prevent: alert when `age(datfrozenxid)` passes ~500 million, so this never becomes urgent.

---

## Part G — Incident 6: "The primary's disk is 95% full"
**The story:** a disk alert fires. If the disk fills completely, Postgres can't write WAL and will **crash**. Act quickly but carefully.

1. **Find what's growing**: the `pg_wal` directory vs. table data vs. log files.
2. **If `pg_wal` is huge**, WAL isn't being recycled. Two usual causes:
   - **An inactive replication slot** (a dead replica, a stopped Debezium — modules 08, 14):
     ```sql
     SELECT slot_name, active,
            pg_size_pretty(pg_wal_lsn_diff(pg_current_wal_lsn(), restart_lsn)) AS retained
     FROM pg_replication_slots;
     ```
     Drop the slot if its consumer is gone (`SELECT pg_drop_replication_slot('name');`).
   - **Failing WAL archiving** (`pg_stat_archiver.failed_count` rising; module 10) → fix the archive destination/credentials so WAL can be archived and recycled.
   - **Never delete files from pg_wal by hand** — that can corrupt the database.
3. **Free other space**: old server logs, local backup copies, temp files from huge sorts.
4. **Grow the volume** (LVM / cloud disk resize) — usually the fastest safe fix.
5. **Afterwards**: drop or archive old partitions (module 12), pg_repack bloated tables, set `max_slot_wal_keep_size` to cap what slots can retain, and alert at 75% / 85% plus a "full within 24 h" forecast (module 19).

---

## Part H — A general incident mindset
1. **Stabilize before you understand.** Cancel, disable, rate-limit, fail over — then investigate.
2. **Ask what changed** — deploys, migrations, traffic, data volume, config.
3. **Use evidence**: pg_stat_activity, pg_stat_statements, logs, metrics — not guesses.
4. **Fix the root cause, then add the guardrail** (timeout, alert, linter rule) that would have prevented it.
5. **Write a short post-mortem** — and update the runbook (module 18).

---

## Recap in plain words
- pg_stat_activity shows now; pg_stat_statements shows history.
- CPU 100%: find the dominant query, stop the bleeding, ask what changed, fix.
- Blocking: follow pg_blocking_pids to the root; cancel, then terminate; add timeouts.
- Deadlocks: consistent lock order plus retries.
- Bloat and wraparound share a cause: something prevents VACUUM from cleaning up — usually old transactions or stale slots.
- Disk full: check slots and archiving first; never delete WAL by hand; grow the volume.

**Next:** besides firefighting, databases need planned work: version upgrades and moving to new hardware or clouds — without downtime. → **18. Upgrades and Moving Databases**

---

## Interview questions
> [!question]- CPU on the DB is at 100%. What do you do first?
> pg_stat_activity for what's running now and pg_stat_statements for what dominates; stop the bleeding (cancel, disable, rate-limit); find what changed (deploy, plan, traffic); fix the root cause. (Part B)

> [!question]- A table is 400 GB but holds 50 GB of live data. How do you investigate and fix it?
> Check n_dead_tup and last_autovacuum, then find what blocks cleanup: long or idle-in-transaction sessions, stale replication slots, hot_standby_feedback on a busy replica, or forgotten prepared transactions. Remove the blocker, make autovacuum aggressive for that table, reclaim space with pg_repack, and REINDEX CONCURRENTLY bloated indexes. (Part E)

> [!question]- The logs say "database must be vacuumed within N transactions". What do you do?
> Find the oldest databases and tables by age(datfrozenxid / relfrozenxid), remove whatever blocks VACUUM, run VACUUM (FREEZE) on the oldest tables with more resources, and alert at ~500M from then on. (Part F)

> [!question]- How do you find and kill a blocking query?
> Use pg_blocking_pids in pg_stat_activity to find the root blocker, then pg_cancel_backend, or pg_terminate_backend for idle-in-transaction sessions. Prevent with timeouts. (Part C)

> [!question]- "deadlock detected" errors appear a few times an hour after a release. Walk through it.
> Read the log entry (both processes, queries, held and wanted locks), map them to the two code paths, usually opposite update order or an unsorted batch job. Sort IDs before locking, keep transactions short, and make sure the app retries. (Part D)

> [!question]- The disk is 95% full on the primary. What are your next steps?
> Find what's growing. For pg_wal, drop inactive slots or fix archiving (never delete WAL by hand). Clear logs and temp files, grow the volume, then prevent with partition drops, pg_repack, max_slot_wal_keep_size and alerts. (Part G)

## Self-check
- [ ] I can write the pg_stat_activity and blocking queries from memory.
- [ ] I can explain cancel vs terminate and when each is needed.
- [ ] I can list four things that block VACUUM.
- [ ] I can walk through the disk-full runbook.
- [ ] I can state the five-step incident mindset.
