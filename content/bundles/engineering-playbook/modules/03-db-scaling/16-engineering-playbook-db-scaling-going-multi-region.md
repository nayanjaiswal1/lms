---
kind: lesson
stable_key: engineering-playbook/db-scaling/going-multi-region
course: engineering-playbook
section: db-scaling
section_title: Database Scaling (Postgres)
section_position: 3
title: 'DB Scaling 16: Going Multi-Region'
position: 16
estimated_minutes: 15
source:
  - knowledge/System Design/DB Scaling/16 - Going Multi-Region.md
---


# 16 · Going Multi-Region

> **Where we are:** ShopKart launches in the US. All databases sit in Mumbai. An American user's checkout needs several round trips to the database, and each Mumbai ↔ US trip takes ~200+ ms — the checkout feels sluggish no matter how fast the queries are. Meanwhile, a new Indian regulation requires certain customer data to stay in India, and the board asks: "what happens if the whole Mumbai data centre goes down?" This module is about running a database across regions.

---

## Part A — Why go multi-region at all
Three separate motivations — know which one you're solving, because the designs differ:
1. **Latency** — physics. Light in fibre crosses the planet in ~100+ ms each way. You can't optimize that away; you can only put data closer to users.
2. **Disaster recovery** — surviving the loss of an entire region (power, network, natural disaster).
3. **Data residency** — laws (GDPR in Europe, India's DPDP Act, RBI rules for payment data) that require some data to stay in a specific country.

---

## Part B — Step 1: one primary, replicas in other regions
The simplest setup reuses module 08: keep the primary in Mumbai and add async replicas in the US (cascading, so one cross-ocean stream feeds several local replicas).
- ✅ US **reads** become local and fast.
- ✅ Disaster recovery: if Mumbai dies, promote the US replica (RPO = replication lag, module 09).
- ❌ US **writes** still travel to Mumbai.
- ❌ US users may read slightly stale data (read-your-writes rules from module 08 apply).

If most traffic is reads (browsing, search) and a slower checkout is acceptable, this is enough — and by far the easiest to operate.

---

## Part C — The tempting idea: let every region accept writes
"Just make both regions primaries" — **multi-primary** or **active-active** replication. Each region writes locally and replicates to the other. It sounds perfect. Here's what goes wrong:

- **Write conflicts.** A user updates their address from their phone (routed to US) and from their laptop (routed to India) at the same moment. Both commits succeed locally. When they replicate, which one wins?
- **Global rules break.** A unique email constraint is checked locally — so the same email can be registered in both regions simultaneously. Stock can be sold twice (module 03 all over again, but across oceans).
- **Ordering.** Events arrive in different orders in different regions, so regions can disagree about what happened.
- **Operations.** Debugging divergence and running schema changes across regions is hard.

Postgres has no built-in active-active; add-ons (BDR/pgEdge, pglogical) provide it with conflict handling.

### How conflicts get resolved
- **Last-Write-Wins (LWW)** — the write with the latest timestamp wins. Simple, but it **silently throws away** the other write, and clocks on different servers are never perfectly in sync, so "latest" may be wrong.
- **Application-level merge** — custom logic per data type (e.g. merge two shopping carts by union).
- **CRDTs (Conflict-free Replicated Data Types)** — data structures designed so concurrent updates always merge to the same result: counters that only add per-region totals, sets that track adds and removes. Great for counters, likes, collaborative editing; not for "account balance must never go negative".
- **Avoid conflicts by design** — almost always the best answer. That's Part D.

---

## Part D — The practical design: give every user a home region
Instead of letting anyone write anything anywhere, **partition by geography** (this is sharding, module 13, with region as part of the key):
- Each user/tenant gets a **home region** (where they signed up or where the law says their data lives).
- Indian users' data lives and is written in Mumbai; US users' data in Virginia. Each region is the **primary for its own users**.
- Requests are routed to the user's home region — by geo-DNS / latency-based routing, and by looking up the home region at login.
- Each region **async-replicates to the other** for disaster recovery and for occasional global reads.

```
India users ──▶ Mumbai (primary for IN users) ⇄ async DR copy ⇄ Virginia (primary for US users) ◀── US users
```
Results:
- Local, fast writes for everyone in their home region.
- **No write conflicts**, because each row has exactly one region that can write it.
- **Residency satisfied** — Indian personal data is primarily stored in India (make sure the DR copy's location is also allowed).

What's left:
- **Truly global data** (product catalog, configuration): one primary somewhere, replicas everywhere — it changes rarely, so slower writes are fine.
- **Cross-region interactions** (an Indian buyer purchasing from a US seller): coordinate with asynchronous events and Sagas (modules 13, 14), not cross-ocean transactions.
- **Users who travel**: they're still served from their home region (slower, but correct).

---

## Part E — Distributed SQL (NewSQL): let the database handle it
Some systems really need any-region writes to the same rows with strong consistency (global inventory, financial ledgers). A new class of databases does that automatically:
- **Google Spanner** (uses TrueTime — GPS and atomic clocks — to order transactions globally),
- **CockroachDB** and **YugabyteDB** (Postgres-compatible-ish),
- TiDB (MySQL-compatible).

How they work, in short:
- Data is automatically split into small ranges (automatic sharding).
- Each range is replicated to several nodes — possibly in different regions — and kept consistent with **Raft** (the same consensus idea as etcd in module 09).
- They support distributed ACID transactions, automatic rebalancing and automatic failover.
- You can pin data to regions (e.g. CockroachDB `REGIONAL BY ROW`) for latency and residency.

The price:
- **Every write needs a majority of replicas to agree.** If those replicas span continents, every write pays cross-region latency. Physics hasn't changed — it's just hidden inside the database.
- Not all Postgres features and extensions are supported; performance tuning is different; cost and licensing.

Related: **Vitess** brings sharding, routing and resharding to MySQL — you still think in shards, but the tooling does the heavy lifting.

### When to move from sharded Postgres to distributed SQL
- Running sharding yourself (resharding, routing, cross-shard transactions) has become the team's main workload.
- You need multi-region strong consistency or multi-region writes with automatic failover.
- Cross-shard transactions are frequent, not rare.

Stay on Postgres when you're in one region, rely on Postgres extensions, need the lowest per-query latency, or Citus already covers your scaling.

---

## Recap in plain words
- Know your goal: latency, disaster recovery, or residency.
- Start with one primary and remote replicas: local reads, remote writes, easy DR.
- Active-active brings conflicts, broken global constraints and ordering issues; LWW loses data.
- The practical answer: home regions — each user's data is written in one region; replicate for DR.
- Distributed SQL (Spanner, CockroachDB) automates it with Raft, but every write pays consensus latency.

**Next:** Part 5 is done. ShopKart's architecture is in place. Now comes the part every engineer lives through: things breaking in production. → **17. Firefighting Production Incidents**

---

## Interview questions
> [!question]- Users in India and the US both need low-latency writes. How do you design for that?
> Geo-partition by home region: each region is the primary for its own users, requests route to the home region, regions async-replicate for DR, global data uses a single primary with replicas everywhere, and cross-region flows run on async events. Use distributed SQL only if the same rows need any-region writes. (Part D)

> [!question]- What problems does active-active replication cause?
> Write conflicts, no global uniqueness or invariants, ordering differences, LWW silently losing data (worse with clock skew), and operational complexity. (Part C)

> [!question]- When would you move from sharded Postgres to CockroachDB or Spanner?
> When manual sharding operations dominate the team's work, or you need multi-region strong consistency or writes and frequent distributed transactions — accepting consensus write latency and feature differences. (Part E)

## Self-check
- [ ] I can name the three reasons for multi-region and how each changes the design.
- [ ] I can explain why LWW loses data and why clocks make it worse.
- [ ] I can draw the home-region design for India and the US.
- [ ] I can explain how CockroachDB uses Raft and what that costs.
