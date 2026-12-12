---
kind: lesson
stable_key: engineering-playbook/db-scaling/putting-it-together-the-scaling-path
course: engineering-playbook
section: db-scaling
section_title: Database Scaling (Postgres)
section_position: 3
title: 'DB Scaling 20: Putting It Together - The Scaling Path'
position: 20
estimated_minutes: 15
source:
  - knowledge/System Design/DB Scaling/20 - Putting It Together - The Scaling Path.md
---


# 20 · Putting It Together — The Scaling Path

> **The question:** *"Your database is slowing down as the company grows. Walk me through how you'd scale it."*
>
> This is the most common opening question in database and system-design interviews. You now know every piece of the answer. This module puts the pieces in the right order, explains **why** that order, and gives you a model answer to say out loud.

---

## Part A — The principle behind the order
Every scaling technique adds **complexity**: more servers, more failure modes, more things to keep consistent, more to explain to the next engineer. So the rule is:

> **Use the cheapest, least complex fix first, and move to the next step only when you've measured that the current one is exhausted.**

Sharding is last not because it's bad, but because it's the most expensive to build and to live with. A team that shards before fixing a missing index has paid a fortune to avoid a one-line fix.

---

## Part B — The path, step by step
Think of it as ShopKart's whole journey through this course, in order.

**Step 0 — Measure first.** "Slow" means nothing until you know where the time goes. Is it CPU, disk I/O, memory, connections, lock waits? Reads or writes? A few queries or everything? Tools: pg_stat_statements, EXPLAIN ANALYZE, host metrics. → **19. Monitoring and Capacity Planning**

**Step 1 — Fix queries and indexes.** This is where most problems actually are, and it costs nothing in infrastructure. Missing or wrong indexes, bad plans, N+1 queries, OFFSET pagination, SELECT *. Often a 10–100× improvement. → **4. Indexes and Slow Queries**, **5. How the App Talks to the DB**

**Step 2 — Connection pooling.** pgBouncer, so thousands of app connections share a few dozen Postgres processes. Cheap, big stability win. → **6. Connections and Caching**

**Step 3 — Caching and precomputing.** Redis cache-aside for hot reads (with stampede protection); summary tables or materialized views for heavy aggregates. The database stops answering the same question repeatedly. → **6. Connections and Caching**, **7. Precomputing Expensive Reads**

**Step 4 — Read replicas.** Copies of the database to spread reads, with read-your-writes handling for lag. Move reports and analytics off the primary. Replicas also give you failover. → **8. Replication**, **9. Failover**

**Step 5 — Vertical scaling.** A bigger machine: more RAM so the working set fits in memory, more cores, faster NVMe. Plus config tuning. It's unglamorous, but often cheaper than weeks of engineering — and it buys time to do the next steps properly. → **1. How Postgres Stores and Changes Data**

**Step 6 — Partitioning.** Split huge tables (usually by time) on the same server: partition pruning, smaller indexes, instant deletion of old data, archiving. → **13. Partitioning and Sharding**, **12. Old Data and Huge Tables**

**Step 7 — Functional split.** Move whole domains to their own stores: analytics to a warehouse, search to Elasticsearch, logs/events to a write-optimized store, a separate service database. Kept in sync with outbox/CDC. → **14. Keeping Other Systems in Sync**

**Step 8 — Sharding.** Only when one primary can't handle the write volume or data size. Choose a shard key (tenant_id/user_id) that keeps most queries and transactions on one shard; use logical shards; plan resharding and global IDs. Or adopt Citus or distributed SQL. → **13. Partitioning and Sharding**, **16. Going Multi-Region**

```
Measure → Queries/Indexes → Pooling → Cache/Precompute → Replicas → Bigger box → Partition → Split out → Shard
 cheap, simple ─────────────────────────────────────────────────────────────────────▶ expensive, complex
```

---

## Part C — Reads vs writes: tailor the path
A strong candidate notices that the steps don't all help the same thing:

| Step | Helps reads | Helps writes |
|---|---|---|
| Query & index fixes | ✅ | ✅ (also removing unused indexes) |
| Connection pooling | ✅ | ✅ |
| Caching / precomputing | ✅ | ❌ |
| Read replicas | ✅ | ❌ |
| Vertical scaling | ✅ | ✅ |
| Partitioning | ✅ (pruning) | Partly (smaller indexes, cheap deletes) |
| Batching / queues (module 06) | — | ✅ |
| Sharding | ✅ | ✅ |

So if the interviewer says *"reads are fine, writes are the bottleneck"*, skip replicas and caching and go: reduce write cost (unused indexes, HOT updates, hot rows — modules 01, 03) → batch writes and absorb spikes with a queue → vertical scaling (faster disks) → partitioning → sharding or a write-optimized store for that workload.

---

## Part D — Knowing when to move to the next step
Each step has a signal that it's exhausted:
- Queries are already efficient, but CPU is still high → pooling, caching, replicas.
- Cache hit rate is high and replicas are healthy, but the **primary's writes** (CPU, WAL rate, IOPS) are saturated → vertical, then partition/shard.
- You're already on the biggest practical machine.
- The data is so large that VACUUM, backups, restores and index builds are unmanageable.
(Full list in **19. Monitoring and Capacity Planning**, Part E.)

---

## Part E — The model answer (practise saying this in ~2 minutes)
> "First I'd measure, to find the real bottleneck — is it read load, write load, connections, or a handful of expensive queries? In my experience it's usually queries, so I'd start with pg_stat_statements and EXPLAIN ANALYZE to fix missing indexes, bad plans and N+1 patterns.
>
> Next, I'd make sure we have connection pooling with pgBouncer, so we're not running thousands of Postgres processes.
>
> Then I'd take load off the database: cache hot reads in Redis with cache-aside and stampede protection, and precompute heavy aggregates into summary tables.
>
> If reads still dominate, I'd add read replicas and route reads to them, keeping read-your-writes for user-facing flows, and move reporting to its own replica. Replicas also give us failover with Patroni.
>
> If we're CPU- or memory-bound on writes, I'd scale vertically — it's cheap and buys time.
>
> For very large tables, I'd partition by time, so queries prune and old data can be dropped or archived instantly.
>
> I'd split out workloads that don't belong in the OLTP database — analytics into a warehouse, search into Elasticsearch — synced through an outbox or CDC.
>
> Only when a single primary can't handle the write volume or data size would I shard, choosing a key like tenant_id so most queries and transactions stay on one shard, with many logical shards to make resharding easy and Snowflake or UUIDv7 IDs."

---

## Part F — Likely follow-ups and where the answers live
| Follow-up | Module |
|---|---|
| "How do replicas handle stale reads?" | 08 |
| "The primary dies — what happens?" | 09 |
| "How do you choose the shard key?" | 13 |
| "How do you add an index / column on a huge table?" | 04, 11 |
| "How do you handle a transaction across shards?" | 13 |
| "Cache stampede?" | 06 |
| "How do you keep search in sync?" | 14 |
| "Estimate the storage." | 19 |
| "What if writes spike 10×?" | 06 |
| "What about multiple regions?" | 16 |

---

## Recap in plain words
- Cheapest and simplest first; move on only with evidence.
- Measure → queries/indexes → pooling → cache/precompute → replicas → bigger machine → partition → split out → shard.
- Know which steps help reads and which help writes, and adapt the path to the bottleneck.
- Have the two-minute answer ready, and know which module answers each follow-up.

**You've finished the course.** Go back to **0. Start Here** and tick off your progress — then revise the modules whose interview questions you couldn't answer cold.

---

## Interview questions
> [!question]- Your DB is slowing down as you grow. Walk me through how you'd scale it.
> Measure → queries/indexes → pooling → cache/precompute → replicas (plus failover) → vertical → partition → functional split → shard, moving on only with evidence. (Parts B, E)

> [!question]- Reads are fine but writes are the bottleneck. Which steps change?
> Replicas and caches don't help. Reduce write cost, batch and queue, scale vertically, partition, then shard or move the workload to a write-optimized store. (Part C)

> [!question]- How do you know it's time for the next step?
> Measured exhaustion signals: CPU high despite efficient queries, primary write saturation, biggest machine reached, operations unmanageable at the current size. (Part D)

## Self-check
- [ ] I can recite the path in order and explain why that order.
- [ ] I can say the model answer out loud in about 2 minutes without notes.
- [ ] I can say which steps help reads vs writes.
- [ ] For each follow-up in Part F, I can answer it or know which module to revise.
