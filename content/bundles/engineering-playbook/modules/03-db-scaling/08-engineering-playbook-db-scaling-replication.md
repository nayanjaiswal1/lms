---
kind: lesson
stable_key: engineering-playbook/db-scaling/replication
course: engineering-playbook
section: db-scaling
section_title: Database Scaling (Postgres)
section_position: 3
title: 'DB Scaling 8: Replication'
position: 8
estimated_minutes: 15
source:
  - knowledge/System Design/DB Scaling/08 - Replication.md
---


# 08 · Replication

> **Where we are:** ShopKart's single Postgres server is fast, but two worries keep the team up at night. First, reads keep growing — browsing, search, order history — and one machine can only serve so many. Second, if that machine's disk dies, the whole company is down. Both problems have the same first answer: **keep copies of the database on other servers.** This module explains how copying works, and the new problem it creates: copies that are slightly behind.

---

## Part A — The basic setup: one primary, many replicas
- The **primary** is the only server that accepts writes.
- **Replicas** (also called standbys, or historically "slaves") keep a copy of the primary's data and answer **read-only** queries.

```
              writes + critical reads
   App ─────────────────────────────▶ Primary
    │                                    │  (changes flow out)
    │  normal reads              ┌───────┴────────┐
    └──────────────────────────▶ Replica 1    Replica 2
```

Be clear about what this buys you: replicas multiply **read** capacity. They do **nothing for writes** — every replica must still apply every single write. Writes only scale with sharding (module 13).

---

## Part B — How changes get copied: shipping the WAL
Remember from module 01: every change Postgres makes is first written to the **WAL**, a complete ordered log of changes, which Postgres can replay after a crash.

Replication reuses exactly that. The primary **streams its WAL** to each replica over the network, and each replica **replays** it — as if it were permanently recovering from a crash that never ends. This is **streaming replication** (also called physical replication, because it copies low-level page changes).

Setting one up, in outline:
1. Take a copy of the primary's data files: `pg_basebackup`.
2. Start that copy as a standby, with `primary_conninfo` pointing at the primary.
3. It connects, catches up on WAL since the copy, and from then on receives WAL continuously.

Every point in the WAL has an address called the **LSN (Log Sequence Number)** — think of it as a byte offset into the diary, always increasing. "How far behind is a replica?" is just "primary's current LSN minus the LSN the replica has replayed". You'll see LSNs in the queries below and again in modules 09, 10 and 14.

A **replication slot** on the primary remembers how far each replica has read, so the primary doesn't throw away WAL a replica still needs. Useful — but dangerous: if a replica is deleted and its slot isn't, the primary keeps WAL **forever** and its disk fills up. Cap it with `max_slot_wal_keep_size` and alert on inactive slots.

---

## Part C — Sync vs async: the PACELC choice in real life
When a user places an order, when should the primary say "committed"?

**Asynchronous replication (default)** — the primary commits locally, replies "OK" immediately, and sends the WAL to replicas a moment later.
- ✅ No added latency; replicas being slow or down doesn't affect the primary.
- ❌ Replicas are always slightly behind (**replication lag**).
- ❌ If the primary dies, the last few commits that hadn't reached a replica are **lost** when we promote that replica (module 09).

**Synchronous replication** — the primary waits until at least one replica confirms it has the WAL before replying "OK".
- ✅ A confirmed commit exists on two machines: failover loses nothing.
- ❌ Every commit waits for a network round trip.
- ❌ If the synchronous replica goes down, writes **stop** — unless another replica can take over the sync role.

This is exactly the PACELC trade-off from module 02: even with no failure, you choose latency (async) or consistency (sync).

Configuration knobs:
- `synchronous_standby_names` — which replicas count. `'ANY 1 (r1, r2)'` means "wait for whichever of r1 or r2 answers first" (**quorum sync**) — you get no-data-loss while tolerating one replica failing.
- `synchronous_commit` — how far to wait: `on` (replica has written it to disk), `remote_apply` (replica has applied it, so reads there see it), `off`/`local` (don't wait).

Most systems run async (with lag monitored), or quorum-sync for money-critical data.

---

## Part D — Replication lag
**Lag** is how far a replica is behind, measured in bytes of WAL or in seconds. Normally milliseconds. It grows when:
- the network is slow or saturated,
- the replica is overloaded with reads, or has a slower disk,
- a huge transaction runs on the primary (a 10 GB UPDATE must be shipped and replayed),
- long queries on the replica conflict with replay and replay pauses (`max_standby_streaming_delay`).

Measure it:
```sql
-- on the primary: one row per replica
SELECT client_addr, state,
       pg_wal_lsn_diff(pg_current_wal_lsn(), replay_lsn) AS lag_bytes,
       replay_lag
FROM pg_stat_replication;

-- on a replica
SELECT now() - pg_last_xact_replay_timestamp() AS lag;
```
(The replica-side number is misleading when the primary is idle — no new transactions means the "last replayed" time gets old even though nothing is missing.)

Export these with postgres_exporter to Prometheus and alert on both seconds and bytes (module 19).

---

## Part E — The bug that lag causes: "I saved it, but it's gone!"
A user edits their address and clicks Save. The write goes to the primary. The page reloads and reads the profile — from a replica that's 300 ms behind. The old address appears. The user saves again, confused, or files a bug.

First, how does the app choose where each query goes? In Django it's a **database router**:
```python
DATABASES = {"default": {...primary...}, "replica": {...replica...}}
DATABASE_ROUTERS = ["core.routers.PrimaryReplicaRouter"]

class PrimaryReplicaRouter:
    def db_for_read(self, model, **hints):
        return "default" if wrote_recently() else "replica"
    def db_for_write(self, model, **hints):
        return "default"
    def allow_relation(self, obj1, obj2, **hints):
        return True
```
Writes always go to the primary; reads go to a replica unless `wrote_recently()` says otherwise. Anything inside `transaction.atomic()` should stay on the primary, and `.using("default")` forces a fresh read when it matters.

The guarantee we want is **read-your-writes**: *a user always sees their own changes.* (Other users seeing it a moment later is fine.) Ways to get it:
1. **Stick to the primary after writing.** When a user writes, set a flag (session or short-lived cookie); for the next few seconds, their reads go to the primary. That's what `wrote_recently()` checks in the router above. Simple and the most common.
2. **Track the WAL position.** After the write, record the primary's position: `pg_current_wal_lsn()`. Before reading from a replica, check its `pg_last_wal_replay_lsn()` has reached that position; if not, use the primary (or wait briefly). Precise, more work.
3. **Critical reads always go to the primary** — the user's own profile, balances, checkout, anything right after a write in the same flow.
4. **Synchronous `remote_apply`** — makes replicas never lag behind a confirmed commit, at the cost of slower writes everywhere. Rarely worth it.

---

## Part F — Two kinds of replication: physical and logical
Everything so far is **physical** replication — copying page-level WAL changes. It's an exact clone of the whole server.

**Logical replication** copies **row changes** instead: "insert this row into `orders`", "update row 7 in `products`". You choose which tables to send with a **publication** on the source and a **subscription** on the target.
```sql
-- source
CREATE PUBLICATION shop_pub FOR TABLE orders, products;
-- target
CREATE SUBSCRIPTION shop_sub CONNECTION 'host=old dbname=shop' PUBLICATION shop_pub;
```

| | Physical | Logical |
|---|---|---|
| Copies | Raw WAL / pages | Row-level changes |
| Scope | Entire cluster, all databases | Chosen tables |
| Versions | Must be the same major version | Can differ (13 → 16) |
| Target | Read-only exact clone | Normal writable DB; can have extra indexes/tables |
| Not copied | — | Schema changes (DDL), sequence values; tables need a primary key |

Use logical replication when you need:
- a **major version upgrade** with almost no downtime (module 18),
- only **some tables** sent somewhere (e.g. an analytics database),
- a **writable** target or different indexes,
- to feed **Change Data Capture** tools like Debezium (module 14), which read the same logical change stream.

---

## Part G — Many replicas: cascading
With 10 replicas, the primary streams every WAL byte ten times — CPU and network the primary would rather spend on writes. **Cascading replication**: the primary feeds two replicas, and those replicas feed the rest.
```
Primary ──▶ Replica A ──▶ Replica C, D, E
        └─▶ Replica B ──▶ Replica F, G, H
```
Downstream replicas lag a little more, but the primary's load stays constant as you add replicas. Also handy for a replica in another region feeding local replicas there (module 16).

---

## Part H — The complete answer: "How do you scale reads in Postgres?"
1. First make reads cheap: indexes, query fixes (module 04), caching (module 06), precomputation (module 07).
2. Add streaming read replicas; route reads there and writes to the primary (DB router or a proxy like HAProxy / pgpool).
3. Put pgBouncer in front of each node.
4. Handle lag: read-your-writes routing; critical reads on the primary.
5. Give analytics/reporting its own replica so it doesn't disturb user traffic.
6. Many replicas → cascade.

---

## Recap in plain words
- Replicas are copies that serve reads; they don't help writes.
- Streaming replication ships the WAL and replays it; slots prevent WAL loss but can fill the disk.
- Async = fast but laggy and can lose the last commits on failover; sync = safe but slower and can block; quorum sync is the middle.
- Lag causes "I saved it but it's gone" — fix with read-your-writes routing.
- Logical replication copies row changes per table — for upgrades, partial copies and CDC.
- Cascade when you have many replicas.

**Next:** we now have a replica that's an almost-exact copy. So when the primary dies at 2 AM, can we just switch to it? Yes — but doing it automatically and *safely* is surprisingly hard. → **9. Failover**

---

## Interview questions
> [!question]- How do you scale reads in Postgres?
> Make reads cheap first (indexes, cache, precompute), then add streaming replicas with read/write routing, pgBouncer, read-your-writes handling, a dedicated analytics replica, and cascading for many replicas. (Part H)

> [!question]- A user updates their profile and the page still shows old data. Why, and how do you fix it?
> The read went to an async replica that hadn't replayed the write yet. Fix with read-your-writes: stick the user to the primary after a write, track LSN, or always read critical data from the primary. (Part E)

> [!question]- How do you route reads to replicas in Django while avoiding stale reads after a write?
> A DB router sends writes to the primary and reads to the replica. After a user writes, route their reads to the primary for a few seconds, keep atomic blocks on the primary, and use `.using("default")` for critical reads. (Part E)

> [!question]- Sync vs async replication: what do you trade off?
> Sync: no data loss on failover, but added commit latency and writes can block. Async: fast, but lag and possible loss of the last commits. Quorum sync is the middle ground. (Part C)

> [!question]- How would you detect and monitor replication lag?
> `pg_stat_replication` lag bytes and replay_lag on the primary, replay timestamp on replicas (careful when the primary is idle), exported to Prometheus with alerts. Also watch inactive slots. (Part D)

> [!question]- When would you use logical replication instead of physical?
> Cross-version upgrades, replicating selected tables, a writable or differently-indexed target, and CDC. (Part F)

## Self-check
- [ ] I can draw primary → replicas and explain what flows between them.
- [ ] I can explain why a forgotten replication slot can take down the primary.
- [ ] I can argue sync vs async and explain quorum sync.
- [ ] I can give three ways to achieve read-your-writes.
- [ ] I can list four differences between physical and logical replication.
