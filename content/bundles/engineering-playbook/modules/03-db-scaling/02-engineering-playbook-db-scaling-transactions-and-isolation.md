---
kind: lesson
stable_key: engineering-playbook/db-scaling/transactions-and-isolation
course: engineering-playbook
section: db-scaling
section_title: Database Scaling (Postgres)
section_position: 3
title: 'DB Scaling 2: Transactions and Isolation'
position: 2
estimated_minutes: 15
source:
  - knowledge/System Design/DB Scaling/02 - Transactions and Isolation.md
---


# 02 · Transactions and Isolation

> **Where we are:** ShopKart now has real traffic. Many users hit the database at the same moment. In module 01 we saw that MVCC gives each transaction a *snapshot*. This module answers: what exactly can go wrong when transactions overlap, and how much protection does Postgres give you by default? Then we zoom out to the big theories — CAP and PACELC — that you'll need once we add more servers.

---

## Part A — What a transaction promises: ACID

A transaction is a group of statements that should behave like one unit. "Move ₹100 from Alice to Bob" is two UPDATEs that must succeed or fail together.

- **Atomicity** — all or nothing. If the second UPDATE fails, the first is rolled back.
- **Consistency** — constraints (foreign keys, CHECKs, UNIQUE) always hold after a commit.
- **Isolation** — transactions running at the same time don't see each other's half-done work.
- **Durability** — once committed, it survives a crash (that's the WAL from module 01).

Atomicity, consistency and durability are fairly black-and-white. **Isolation is not** — it comes in levels, and the default level is weaker than most people assume. That's where real bugs live.

---

## Part B — The things that can go wrong (anomalies)

Let's meet the bugs one at a time, with ShopKart examples.

**1. Dirty read** — you see another transaction's change before it commits, and then it rolls back. You acted on data that never existed. *(Postgres never allows this.)*

**2. Non-repeatable read** — you read a row twice in the same transaction and get different values, because someone committed an update in between.
> You read the product price (₹500), do some calculation, read it again — now ₹450.

**3. Phantom read** — you run the same `WHERE` query twice and new rows appear.
> "Count orders today" returns 100, then 101 a moment later inside the same transaction.

**4. Lost update** — two transactions read a value, both compute a new value, both write; one write silently overwrites the other.
```
Stock = 10
T1: SELECT stock → 10           T2: SELECT stock → 10
T1: UPDATE stock = 9            T2: UPDATE stock = 9      ← should be 8
```
One sale disappeared. This is the most common real-world concurrency bug.

**5. Write skew** — two transactions read the same data, each makes a decision based on it, and each writes something *different*. Neither overwrote the other, but together they broke a rule.
> Rule: at least one doctor must be on call. Alice and Bob are both on call. Both open the app at the same time; each sees "2 doctors on call", so each clicks "go off call". Both commit. Now nobody is on call.

---

## Part C — Isolation levels: how much protection you get

The SQL standard defines four levels. Each one blocks more of the anomalies above, at the cost of more waiting or more retries.

| Level | What a transaction sees | Prevents (in Postgres) |
|---|---|---|
| Read Uncommitted | Treated as Read Committed in Postgres | Dirty reads |
| **Read Committed** ← default | A fresh snapshot for **every statement** | Dirty reads |
| Repeatable Read | One snapshot for the **whole transaction** | + non-repeatable reads, phantoms, lost updates (one transaction gets an error) |
| Serializable | Snapshot + Postgres watches for dangerous patterns | + write skew — result is as if transactions ran one after another |

### Read Committed (the default) in practice
Each statement sees everything committed before *that statement* started. Nice and fresh, but within one transaction, two statements can see different worlds. So by default Postgres **allows** non-repeatable reads, phantoms, **lost updates**, and write skew.

### How to fix lost updates (you'll use this constantly)
1. **Do the math inside the UPDATE** — Postgres locks the row and re-reads the latest value:
   ```sql
   UPDATE products SET stock = stock - 1 WHERE id = 7 AND stock > 0;
   ```
2. **Lock the row before reading it**: `SELECT ... FOR UPDATE` (module 03).
3. **Use Repeatable Read or Serializable** — the second transaction gets a serialization error (SQLSTATE `40001`) and **your code must retry it**.

### Repeatable Read and Serializable in Postgres
Postgres's Repeatable Read is really **snapshot isolation**: the whole transaction sees one frozen snapshot, so phantoms don't appear either. Serializable adds **SSI (Serializable Snapshot Isolation)** — Postgres tracks what each transaction read and wrote, and aborts one if the combination could produce a non-serial result (it catches the doctors' write skew). The price: more aborted transactions under contention, so retries are mandatory.

Rule of thumb: stay on Read Committed, use atomic UPDATEs and row locks where money/stock is involved, and use Serializable only for the small number of flows with complex invariants — always with a retry loop.

---

## Part D — Zooming out: consistency across servers

Everything above is about one server. Soon (module 08) ShopKart will copy its data to other servers. Then "consistent" gets a second meaning: **do all copies agree?** Two theories frame the trade-offs.

### CAP theorem
In a distributed system, a **network partition** (servers can't talk to each other) will eventually happen. When it does, you must choose:
- **Consistency** — refuse requests on the side that can't confirm it has the latest data. Correct but partly unavailable.
- **Availability** — keep answering everywhere, even if some answers are stale or conflicting.

You can't have both *during a partition*. Since partitions are unavoidable, CAP really says: "when the network breaks, do you prefer correct or up?"

### PACELC — the more useful version
CAP only talks about failures. PACELC adds normal times:
- **If Partition**: choose **A**vailability or **C**onsistency.
- **Else** (everything healthy): choose **L**atency or **C**onsistency.

Why this matters: even with no failures, if you copy data to another server, you either **wait** for the copy before saying "done" (consistent but slower) or **don't wait** (fast but the copy is briefly behind). You'll see exactly this choice as "sync vs async replication" in module 08.

Examples:
- Postgres with async replicas — PC/EL: one primary decides writes, but replicas may be slightly stale for speed.
- Postgres with sync replicas — PC/EC: wait for the replica every commit.
- Cassandra / DynamoDB (defaults) — PA/EL: always available and fast, eventually consistent.

### Eventual consistency and quorums
**Eventual consistency**: if writes stop, all copies will eventually match. In the meantime, a read might return old data.

Leaderless databases (Cassandra, Dynamo) tune this with quorums. With **N** copies of each item, a write waits for **W** copies to confirm, and a read asks **R** copies. If **R + W > N**, the read set and write set must overlap in at least one copy, so a read always sees the latest write. Example: N = 3, W = 2, R = 2.

### ACID vs BASE
NoSQL systems often describe themselves as **BASE** — Basically Available, Soft state, Eventually consistent — the opposite end of the spectrum from ACID: availability and scale first, consistency later.

---

## Part E — SQL or NoSQL for a write-heavy system?
This is a judgement question; answer it from the data, not from hype.
- **Need transactions, joins, constraints, flexible queries?** Postgres. Scale writes with batching (module 05), partitioning and sharding (module 13), or Citus.
- **Huge append-only write volume, simple key lookups, eventual consistency is fine, need many-node writes built in?** An LSM-based store: Cassandra, ScyllaDB, DynamoDB (module 01, Part G).
- **Time-series / analytics?** TimescaleDB, ClickHouse.
- Also count the cost of running it and what your team already knows.

A strong answer: *"I'd start with Postgres until I've measured a write limit I can't fix cheaply, then move that specific workload — say event logs — to a write-optimized store."*

---

## Recap in plain words
- ACID's "I" comes in levels; Postgres defaults to Read Committed, which still allows lost updates and write skew.
- Lost updates are fixed with atomic UPDATEs, row locks, or stricter isolation plus retries.
- Serializable catches write skew but needs retry logic.
- Across servers: CAP is about partitions; PACELC adds the everyday latency-vs-consistency choice.
- R + W > N gives consistent reads in quorum systems.
- Pick SQL vs NoSQL from access patterns and consistency needs.

**Next:** we keep meeting "lock the row" as the fix. How do locks really work, and how do you build things like seat booking and job queues safely? → **3. Concurrency and Locking**

---

## Interview questions
> [!question]- Which isolation level does Postgres use by default, and what anomaly does it allow?
> Read Committed — a new snapshot per statement. It allows non-repeatable reads, phantoms, lost updates and write skew. (Part C)

> [!question]- What does CAP mean in practice for a replicated Postgres setup?
> With one primary chosen by quorum, writes are CP: the cut-off side refuses writes. Async replicas serve possibly stale reads, and async failover can lose acknowledged writes. PACELC: async picks latency, sync picks consistency. (Part D; the full picture comes in modules 08–09.)

> [!question]- SQL vs NoSQL for a write-heavy system: how do you decide?
> By access patterns and consistency needs: Postgres if you need transactions, joins and constraints; an LSM store for massive append-only key-value writes where eventual consistency is acceptable. Start with Postgres and move a specific workload once you've measured a limit. (Part E)

## Self-check
- [ ] I can explain all five anomalies with an example each.
- [ ] I can show a lost update and three ways to prevent it.
- [ ] I can explain the doctors write-skew example.
- [ ] I can explain CAP vs PACELC and classify Postgres sync/async.
- [ ] I can explain why R + W > N works.
