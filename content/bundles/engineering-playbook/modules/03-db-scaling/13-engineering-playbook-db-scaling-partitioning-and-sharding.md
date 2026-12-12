---
kind: lesson
stable_key: engineering-playbook/db-scaling/partitioning-and-sharding
course: engineering-playbook
section: db-scaling
section_title: Database Scaling (Postgres)
section_position: 3
title: 'DB Scaling 13: Partitioning and Sharding'
position: 13
estimated_minutes: 15
source:
  - knowledge/System Design/DB Scaling/13 - Partitioning and Sharding.md
---


# 13 · Partitioning and Sharding

> **Where we are:** ShopKart has become a platform: thousands of sellers (tenants) run their stores on it. We've optimized queries, added caches and replicas, bought the biggest server we can. But **writes** keep growing, and replicas don't help with writes (module 08). The data is also approaching what one machine's disks can hold. There's only one direction left: split the data itself. This module starts with splitting inside one server (partitioning) and then across servers (sharding).

---

## Part A — Two ways to grow
- **Vertical scaling (scale up)**: buy a bigger machine — more cores, more RAM, faster NVMe disks. No code changes, often the cheapest move in the short term. But there's a ceiling, and the price grows faster than the power.
- **Horizontal scaling (scale out)**: use more machines, each holding part of the data. No hard ceiling — but now you have a distributed system, with all the problems that brings.

Always squeeze vertical scaling first (module 20). This module is what comes after.

---

## Part B — Partitioning: splitting a table on the same server
**Partitioning** splits one big table into smaller child tables that live **on the same server**. You still query the parent; Postgres sends each query to the right children.
```sql
CREATE TABLE orders (
  id bigint, seller_id bigint, created_at timestamptz, amount numeric
) PARTITION BY RANGE (created_at);

CREATE TABLE orders_2026_10 PARTITION OF orders
  FOR VALUES FROM ('2026-10-01') TO ('2026-11-01');
```
Three ways to decide which child a row goes to:
- **Range** — by value ranges, usually dates. The most common.
- **List** — by specific values: `region IN ('IN')`, `region IN ('US')`.
- **Hash** — by `hash(key) mod N`, to spread rows evenly.

What partitioning gives you:
- **Partition pruning**: a query for October scans only the October partition.
- **Smaller indexes per partition**, which fit in memory better.
- **Instant deletion** of old data by dropping a partition (module 12).
- VACUUM and maintenance per partition instead of one giant table.

What it does **not** give you: more CPU, more RAM, more disk. It's still one server. That's the key difference from sharding.

---

## Part C — Sharding: splitting across servers
**Sharding** splits the data across **separate database servers**. Each server — a **shard** — owns a subset of the rows and handles all reads and writes for them.
```
              ┌──────── router ────────┐
              ▼            ▼           ▼
          Shard 1      Shard 2     Shard 3
       sellers A–H   sellers I–P  sellers Q–Z
```
Now writes, storage and memory all scale with the number of shards. This is the only real way to scale writes beyond one machine.

The price:
- Queries that need data from several shards (cross-shard joins, global reports) become slow and complicated.
- Transactions across shards need special protocols (Part H).
- Moving data between shards (resharding) is a project.
- Backups, migrations, monitoring — everything is multiplied by N.

That's why sharding comes last on the scaling path.

---

## Part D — The most important decision: the shard key
The **shard key** is the column that decides which shard a row lives on. Choose well and most queries touch one shard; choose badly and every query touches all of them.

A good shard key:
1. **Appears in almost every query**, so the router knows which single shard to ask.
2. **Keeps related data together** — an order, its items and its payments on the same shard, so joins and transactions stay local.
3. **Spreads data and traffic evenly** — no shard gets most of the load.
4. **Has many distinct values** (high cardinality).
5. **Never changes** — moving a row between shards on update is painful.

### For a multi-tenant SaaS: tenant_id
For ShopKart's seller platform, the natural key is **`seller_id`** (`tenant_id` in general):
- Nearly every query is "within this seller's store".
- All of one seller's tables share the key, so their joins and transactions stay on one shard (**co-location**).
- One seller's data can be moved as a unit.

Bad choices, and why:
- `created_at` — every new write goes to the "latest" shard: a permanent hotspot.
- `country` — India alone would dwarf most other shards.
- A random `order_id` alone — spreads evenly, but "show seller 42's orders" now has to ask every shard.

The known risk of tenant_id: one giant tenant (Part F).

---

## Part E — How the router finds the shard
Given a shard key, how do you pick the shard?

- **Hash-based**: `shard = hash(seller_id) mod N`. Even spread. Problem: change N from 4 to 5, and almost every key maps to a different shard — massive data movement.
- **Consistent hashing**: place shards and keys on a hash ring; each key belongs to the next shard clockwise. Adding a shard moves only about 1/N of the keys. Virtual nodes smooth the distribution.
- **Range-based**: seller IDs 1–1M on shard 1, 1M–2M on shard 2. Simple, good for range scans; prone to hotspots (newest IDs are often most active).
- **Directory-based**: a lookup table `seller_id → shard`. The most flexible — you can put any seller anywhere and move them individually. The directory must be fast and highly available (cache it in the router).

### The logical-shards trick
Create many more **logical** shards than you have servers — say 1,024 logical shards spread over 4 physical servers (256 each). Keys map to logical shards with a fixed hash that never changes. To grow, move some logical shards to new servers and update a small mapping. No rehashing of keys, ever. Most large sharded systems work this way.

---

## Part F — Hot shards
One shard gets 80% of the traffic. First find out **why**:
- **One huge tenant** (a mega-seller during a sale) → move them to their **own dedicated shard** (easy with a directory); if even that's too much, split them further with a compound key like `(seller_id, customer_id)`.
- **Read-heavy hotness** → add replicas or caching for that shard.
- **One hot row** (a counter) → the techniques from module 03: salting the key (`key#0 … key#9`), buffering in Redis.
- **Uneven distribution overall** → better hashing, more virtual nodes, or reshard.

---

## Part G — Resharding without downtime
Moving a logical shard (or a tenant) from server A to server B while it's live:
1. **Copy a snapshot** of its data to B.
2. **Stream ongoing changes** from A to B using logical replication or CDC (modules 08, 14) until B is caught up.
3. **Briefly pause writes for that shard only** — seconds — and confirm B has everything (row counts, checksums).
4. **Flip the routing** (directory/mapping) to B and resume writes.
5. Keep A's copy read-only for a while as a rollback option, then delete it.

---

## Part H — Transactions that span shards
"Move ₹500 from seller A's wallet (shard 1) to seller B's wallet (shard 3)." There's no single database transaction covering both shards.

**First answer: avoid it by design.** A good shard key keeps most transactions on one shard. Make cross-shard operations rare.

When you can't avoid it:

**Two-Phase Commit (2PC)** — a coordinator runs it in two rounds:
1. *Prepare*: ask every shard "can you commit?" Each does the work, locks the rows, and promises yes or no (Postgres: `PREPARE TRANSACTION`).
2. *Commit*: if everyone said yes, tell all to commit (`COMMIT PREPARED`); otherwise tell all to roll back.
It's truly atomic, but slow (two round trips, locks held throughout), and if the coordinator dies between the phases, shards sit holding locks, waiting.

**Saga** — split the operation into a sequence of local transactions, each with a **compensating action** that undoes it:
1. Debit A on shard 1 (compensation: refund A).
2. Credit B on shard 3.
If step 2 fails, run the compensation for step 1. No global locks; the system is briefly inconsistent (money "in flight") but becomes consistent. Steps are coordinated by a central orchestrator or by services reacting to each other's events, and each step publishes its event reliably with the **outbox pattern** (module 14).

Rule of thumb: 2PC for small, rare, must-be-atomic operations inside one system; Sagas for business workflows across services.

---

## Part I — Unique IDs across shards
Each shard has its own auto-increment sequence → shard 1 and shard 2 both create order #1001. Options:

| Option | How | Trade-off |
|---|---|---|
| UUIDv4 | 128-bit random | No coordination; random order causes index page splits; 16 bytes |
| **UUIDv7** | 128-bit, starts with a timestamp | No coordination, roughly time-ordered so index-friendly |
| **Snowflake** | 64-bit: 41 bits time + 10 bits machine ID + 12 bits sequence | Compact, sortable; machine IDs must be assigned; careful with clock skew |
| Offset sequences | Shard 1: 1, 5, 9…; shard 2: 2, 6, 10… | Simple; awkward to add shards |
| Central ticket server | One service hands out IDs | Simple; bottleneck and single point of failure |

Default answer: **Snowflake-style bigint or UUIDv7**.

---

## Part J — Tools so you don't build it all yourself
- **Citus** (Postgres extension): declare a distribution column and Citus shards tables across worker nodes, co-locates tables with the same key, routes single-tenant queries to one node and runs multi-shard queries in parallel.
- **Vitess**: the same idea for MySQL (used by YouTube, Slack).
- Distributed SQL databases (module 16) do sharding automatically underneath.

---

## Recap in plain words
- Scale up first; scale out when you must.
- Partitioning splits a table within one server: pruning, smaller indexes, cheap deletes — no extra capacity.
- Sharding splits data across servers: scales writes and storage, at the cost of cross-shard complexity.
- The shard key decides everything: in every query, co-locating, even, stable. For SaaS: tenant_id.
- Route with hashing, consistent hashing, ranges or a directory; use many logical shards.
- Fix hot shards by isolating big tenants; reshard with copy + stream + brief per-shard pause.
- Avoid cross-shard transactions; otherwise 2PC or Saga.
- Use Snowflake or UUIDv7 for global IDs.

**Next:** ShopKart's data now lives in several shards — and other systems (search, analytics, emails, other services) need to know when it changes. Keeping all of them in sync is its own problem. → **14. Keeping Other Systems in Sync**

---

## Interview questions
> [!question]- How do you choose a shard key for a multi-tenant SaaS app?
> tenant_id: it's in almost every query, co-locates a tenant's data for local joins and transactions, and spreads reasonably. Give giant tenants dedicated shards via a directory. Avoid created_at, country, or a random id alone. (Part D)

> [!question]- One shard gets 80% of the traffic. What do you do?
> Diagnose first. A big tenant gets its own shard or a compound key; read hotness gets replicas or cache; a hot row gets salting or buffering; bad distribution gets rehashing or a reshard. (Part F)

> [!question]- How do you reshard with zero downtime?
> Many logical shards; snapshot copy plus logical replication/CDC catch-up; a brief per-shard write pause with verification; flip the routing; keep a rollback copy. (Parts E, G)

> [!question]- What's the difference between partitioning and sharding?
> Partitioning splits a table within one server (manageability, pruning). Sharding splits data across servers (capacity for writes and storage). (Parts B, C)

> [!question]- How do you handle a transaction that spans two shards?
> Avoid it with the shard key. Otherwise use 2PC (atomic but blocking and slow) or a Saga (local steps with compensations, eventually consistent, using the outbox). (Part H)

> [!question]- How do you generate unique IDs across shards?
> Snowflake (64-bit time + machine + sequence) or UUIDv7. Avoid random UUIDv4 for index locality, and avoid central ticket servers for availability. (Part I)

## Self-check
- [ ] I can explain partitioning vs sharding in one sentence each.
- [ ] I can list five properties of a good shard key and apply them to SaaS.
- [ ] I can explain the logical-shards trick.
- [ ] I can walk through a zero-downtime shard move.
- [ ] I can compare 2PC and Saga with the wallet example.
- [ ] I can draw the Snowflake ID layout.
