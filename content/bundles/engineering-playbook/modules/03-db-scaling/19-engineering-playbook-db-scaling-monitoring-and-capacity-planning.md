---
kind: lesson
stable_key: engineering-playbook/db-scaling/monitoring-and-capacity-planning
course: engineering-playbook
section: db-scaling
section_title: Database Scaling (Postgres)
section_position: 3
title: 'DB Scaling 19: Monitoring and Capacity Planning'
position: 19
estimated_minutes: 15
source:
  - knowledge/System Design/DB Scaling/19 - Monitoring and Capacity Planning.md
---


# 19 · Monitoring and Capacity Planning

> **Where we are:** Looking back at the incidents in module 17, every one of them showed warning signs hours or days before it became an outage: a slot retaining more WAL, a transaction age climbing, disk growing faster than usual. This module is about seeing those signs — **monitoring** — and about predicting what the database will need months ahead — **capacity planning**. It ends with the question that ties the course together: *when is it time to shard?*

---

## Part A — The vocabulary of database health
**Throughput — QPS / TPS.** Queries (or transactions) per second. Split reads and writes; they scale differently (module 08).

**Latency — p50, p95, p99.** Percentiles, not averages. p99 = 200 ms means 1% of requests are slower than 200 ms. Why not the average? If 99 requests take 10 ms and one takes 5 seconds, the average looks fine (~60 ms) while one user in a hundred is having a terrible time — and on a page that makes 20 queries, about 1 page load in 5 hits at least one slow query (1 − 0.99²⁰ ≈ 18%). Users feel the tail.

**Cache hit ratio.** How often Postgres finds the page it needs in memory (module 01) instead of going to disk:
```sql
SELECT round(sum(blks_hit) * 100.0 / nullif(sum(blks_hit) + sum(blks_read), 0), 2) AS hit_pct
FROM pg_stat_database;
```
For transactional workloads, expect **99%+**. A falling ratio often means the working set has outgrown RAM.

**Replication lag** — seconds and bytes (module 08).

**Connections** — active, idle, idle in transaction, compared with `max_connections` (module 06).

**Disk** — percent used, **growth per day**, IOPS and throughput compared with what the disk can deliver, I/O wait.

**WAL generation rate** and **checkpoint frequency** — a sudden rise in WAL means a change in write patterns (or a runaway backfill).

**VACUUM health** — dead tuples per table, time since last autovacuum, and `age(datfrozenxid)` (modules 01, 17).

**Locks** — number of waiting sessions; deadlocks per hour.

**Top queries** — pg_stat_statements by total time (module 17).

Tools: **postgres_exporter → Prometheus → Grafana** for metrics and dashboards; **pganalyze** or **pgwatch** for Postgres-specific insight; logs with `log_min_duration_statement` and `auto_explain`.

---

## Part B — What to alert on
A good rule: **alert on things that need a human to act; put everything else on dashboards.** Too many alerts and people stop reading them.

| Alert | Why | Example threshold |
|---|---|---|
| Database down / failover happened | Obvious | Immediately |
| Replication lag | Stale reads, data loss on failover | > 30 s or > 1 GB |
| Disk usage | A full disk crashes Postgres | 75% warn, 85% page, or "full within 24 h" forecast |
| Connections | Near the limit means imminent refusals | > 80% of max_connections |
| Long / idle-in-transaction sessions | Bloat, blocking | > 5–15 min |
| Transaction ID age | Wraparound shutdown | > 500M |
| Inactive replication slot / WAL retained | Disk will fill | > N GB retained |
| Backup or WAL archive failure | Silent loss of recoverability | Any failure |
| p99 latency or error rate above SLO | Users are suffering | Per your SLO |
| Lock waits / deadlocks spike | Contention problem | Sudden increase |
| CPU / IOPS saturation | No headroom | Sustained > 80–90% |

Notice how each alert maps to an incident from module 17. That's the point: alerts are incidents caught early.

---

## Part C — Back-of-the-envelope estimation
Capacity planning starts with quick, rough maths — and interviewers love asking for it. The method:
1. **Write down your assumptions** out loud (number of users, actions per user, size of a record).
2. **Rows** = users × actions × time.
3. **Storage** = rows × row size, then add **indexes** (often +50–100%), multiply by the number of **copies** (primary + replicas), and add **backups**.
4. **Throughput** = operations per day ÷ 86,400 seconds; **peak ≈ 2–5× average** (sales, evenings).
5. **Round aggressively** — the goal is the order of magnitude, not decimals.

Handy numbers:
- 1 day ≈ 86,400 s ≈ **10⁵ seconds**.
- 1 year ≈ **3 × 10⁷ seconds**.
- 1 billion rows × 1 KB = **1 TB**.

---

## Part D — Worked example: 100M users × 50 orders/year × 5 years
**Rows:** 100M × 50 × 5 = **25 billion orders**.

**Row size:** IDs, timestamps, amount, status, a few small columns, plus ~24 bytes of tuple overhead → say **~200 bytes**.

**Table size:** 25 × 10⁹ × 200 B = **5 TB**.

**With indexes** (primary key, `user_id`, `created_at`, `status`...): +50–100% → **~8–10 TB**.

**Order items** (say 3 per order × ~100 B): another ~7.5 TB raw → **~11–15 TB** with indexes.

**Total for one copy:** ~8–10 TB + ~11–15 TB ≈ **~20–25 TB**.

**Copies:** primary + 2 replicas → **3×** → ~**60–75 TB** of disk across the cluster, plus backups.

**Write rate:** 100M × 50 = 5 billion orders/year ÷ 3 × 10⁷ s ≈ **~160 orders/second** on average; peaks of maybe **1,000–2,000/s** during sales.

**What the numbers tell us:**
- The write rate is comfortably within what one well-tuned Postgres primary can handle.
- The **size** is the problem: 20+ TB on one node makes VACUUM, backups, restores (RTO!), and index builds painful.
- So: **partition by time** and archive old years (module 12) to keep the hot set small, and plan **sharding by user_id** for when hot data or peak writes outgrow one machine (module 13).

That last step — turning numbers into a decision — is what the interviewer is really looking for.

---

## Part E — When is it time to shard?
Sharding is the most expensive step (module 13), so you want evidence, not fear. Signals:
1. **Write throughput is saturated on the primary** (CPU, WAL rate, disk IOPS) *after* query optimization, batching, and the biggest practical machine.
2. **The working set no longer fits in RAM** — cache hit ratio falling, queries increasingly I/O-bound, and you can't add more memory.
3. **Data size makes operations unmanageable** — restoring a backup takes longer than your RTO, VACUUM can't keep up, index builds take a day.
4. **Your capacity forecast crosses those limits soon** — sharding takes months to build safely (often 6–12), so start when the forecast says you'll hit the wall in a year, not when you've hit it.
5. **A good shard key exists** — most queries are scoped to one tenant or user. If most queries are global, sharding will hurt more than help — consider other options (read models, warehouse, distributed SQL, module 16).

---

## Part F — The capacity planning loop
Capacity planning isn't a one-time spreadsheet; it's a habit:
1. **Measure** current usage (Part A metrics).
2. **Project** growth — the historical trend plus known events (a marketing campaign, a big customer onboarding, festival sales).
3. **Find the first resource to run out** — disk, IOPS, CPU, connections, RAM.
4. **Plan the fix with enough lead time** — ordering hardware, building partitioning, preparing sharding.
5. **Review regularly** (monthly/quarterly), and **load-test** before big events.

---

## Recap in plain words
- Watch throughput, tail latency (p99), cache hit ratio, lag, connections, disk growth, WAL, VACUUM health, locks and top queries.
- Alert only on what needs action; each alert is an incident caught early.
- Estimate with stated assumptions: rows → size → indexes → copies; ops/day ÷ 10⁵ → QPS; peak is several times the average.
- 100M users × 50 orders × 5 years ≈ 25B rows ≈ 10 TB with indexes (~20–25 TB with order items, ×3 for replicas); writes are fine, size drives partitioning and eventual sharding.
- Shard when evidence shows one node can't keep up and the forecast says you'll hit the wall within the build time.

**Next:** you've now seen every piece. The final module puts them in order — the answer to the most common opening question in DB interviews. → **20. Putting It Together - The Scaling Path**

---

## Interview questions
> [!question]- Which metrics would you alert on for a production DB?
> Availability/failover, replication lag, disk usage and forecast, connections, long/idle-in-transaction sessions, transaction ID age, slots/WAL retained, backup/archive failures, latency/error SLOs, lock spikes, sustained saturation. (Part B)

> [!question]- Estimate the storage for 100M users × 50 orders/year over 5 years.
> 25B rows × ~200 B ≈ 5 TB, ~10 TB with indexes, ~20–25 TB with order items, ~3× that with replicas, plus backups. About 160 writes/s on average with peaks in the thousands, so partition by time and plan sharding by user_id. (Part D)

> [!question]- How do you know when it's time to shard?
> Write saturation after optimization and vertical scaling, working set beyond RAM, operations (restore, VACUUM, index builds) too slow for the size, a forecast crossing limits within the build lead time, and a good shard key. (Part E)

## Self-check
- [ ] I can explain why p99 matters more than the average.
- [ ] I can write the cache hit ratio query.
- [ ] I can map five alerts to the incidents they prevent.
- [ ] I can redo the 100M-user estimate without notes and state the conclusion.
- [ ] I can list five signals that it's time to shard.
