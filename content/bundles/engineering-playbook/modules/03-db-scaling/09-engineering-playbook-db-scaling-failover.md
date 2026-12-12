---
kind: lesson
stable_key: engineering-playbook/db-scaling/failover
course: engineering-playbook
section: db-scaling
section_title: Database Scaling (Postgres)
section_position: 3
title: 'DB Scaling 9: Failover'
position: 9
estimated_minutes: 15
source:
  - knowledge/System Design/DB Scaling/09 - Failover.md
---


# 09 · Failover

> **Where we are:** ShopKart has a primary and two replicas. At 2:07 AM the primary's motherboard dies. The replicas have (almost) all the data — but they're read-only, the app is still pointing at a dead server, and nobody is awake. This module is about **failover**: turning a replica into the new primary, automatically and safely. The word "safely" is where all the difficulty lives.

---

## Part A — What failover has to do
Four jobs, in order:
1. **Detect** that the primary is really dead — not just slow or briefly unreachable.
2. **Choose exactly one** replica to become primary — ideally the most up-to-date.
3. **Redirect** the application to the new primary.
4. **Make sure the old primary never accepts writes again**, even if it comes back.

Done manually, this is 15–60 minutes of a sleepy engineer reading runbooks. Automated, it's 30–60 seconds.

---

## Part B — Measuring it: RPO and RTO
Two numbers describe any recovery plan:
- **RPO — Recovery Point Objective**: how much data may be lost, expressed as time. "We can lose at most 5 seconds of orders."
- **RTO — Recovery Time Objective**: how long the system may be down. "Back within 1 minute."

How our choices map:
- Async replication → RPO = the replication lag at the moment of failure (usually milliseconds, sometimes seconds).
- Sync replication → RPO = 0.
- Manual failover → RTO = however long the human takes.
- Automatic failover → RTO ≈ 30–60 s.

Keep these two words ready — every HA and backup question (module 10) is really asking about them.

---

## Part C — The real danger: split-brain
"Detect the primary is dead" sounds easy: if the replicas can't reach it, promote one. Here's why that's dangerous.

Suppose the network between the primary and the replicas breaks, but the primary is perfectly healthy and some app servers can still reach it. The replicas can't see the primary, so one promotes itself. Now there are **two primaries**:
```
  [ App servers group 1 ] ──▶ Old primary   (still accepting writes)
         ✕ network partition ✕
  [ App servers group 2 ] ──▶ New primary   (also accepting writes)
```
Both accept orders. Order #5001 exists twice with different contents. When the network heals, there are two diverging histories and no automatic way to merge them. This is **split-brain**, and it is **worse than downtime** — downtime loses minutes; split-brain corrupts data.

So the core rule of failover: **it is better to have no primary for a minute than two primaries for a second.**

---

## Part D — Agreeing on one leader: quorum and consensus
How can servers agree on a single leader when the network itself is unreliable? By **majority vote**.

With 3 voting members, a **quorum** (majority) is 2. In any network split, at most one side can have 2 members, so at most one side can elect a leader. The other side knows it's in the minority and stands down. That's why HA clusters have **3 or 5** voting members — never 2 (with 2, a split leaves 1 vs 1 and nobody has a majority; or worse, both think they do).

Doing this voting correctly is hard, so we don't build it ourselves. We use a **consensus store** (also called a DCS, distributed configuration store):
- **etcd** (uses the Raft algorithm), **ZooKeeper** (ZAB), or **Consul** (Raft).

**Raft in one paragraph:** the nodes elect a leader by majority vote. The leader appends every change to a log and sends it to the others; a change is committed once a majority has stored it. If the leader disappears, the others time out and elect a new one — again by majority. As long as a majority is alive and connected, the store keeps working and never gives two different answers.

The trick: we store **"who is the Postgres primary"** in that consensus store, and let it guarantee there's only one answer.

---

## Part E — Patroni: how automatic failover actually works
**Patroni** is the standard tool. An agent runs next to every Postgres node and talks to etcd.

**In normal operation:**
- The primary's Patroni holds a **leader key** in etcd — like a lease with a timer (TTL, e.g. 30 s).
- Every ~10 s it renews the lease: "I'm still alive and still primary."
- Replicas' Patronis watch the key.

**When the primary dies:**
1. It stops renewing. After the TTL, the leader key **expires**.
2. Each replica's Patroni checks if it's eligible: healthy, not marked `nofailover`, lag below `maximum_lag_on_failover`, and no other replica has more WAL than it does.
3. Eligible replicas try to **create the leader key** with an atomic "create only if absent" operation. etcd lets **exactly one** succeed.
4. The winner promotes its Postgres to primary (`pg_promote()`).
5. The other replicas reconfigure to replicate from the new primary.

**The crucial safety rule:** if the *primary's* Patroni can't reach etcd (it's on the losing side of a partition), it **demotes its own Postgres to read-only** — because it can no longer prove it holds the lease. That's what prevents the split-brain scenario from Part C.

With `synchronous_mode: true`, Patroni only lets a synchronous replica take over, guaranteeing RPO = 0.

---

## Part F — Fencing: when "please step down" isn't enough
Self-demotion requires the old primary to be functioning enough to notice. What if it's frozen — a VM paused for 60 seconds, a kernel hang — and then wakes up, still believing it's primary, and writes a few transactions before Patroni catches up?

**Fencing** makes it physically impossible for the old node to do damage:
- **STONITH** — "Shoot The Other Node In The Head": power it off through the server's management interface (IPMI) or the cloud API before promoting a new one.
- Take away its network identity (move the virtual IP, block it at the firewall/storage level).
- **Watchdog**: Patroni regularly "pets" a hardware/kernel watchdog (`/dev/watchdog`). If Patroni hangs and stops petting it, the kernel reboots the machine automatically.

---

## Part G — How the application finds the new primary
The database switched; now the app must too. Options:
1. **A proxy in front** (most common): HAProxy (or pgBouncer behind it) health-checks every node through Patroni's REST API. `GET /primary` returns 200 only on the current leader. The app always connects to the proxy's address; the proxy sends traffic to whichever node answers 200.
2. **Virtual IP**: a floating IP address that tools like vip-manager/keepalived move to the new primary.
3. **DNS update**: change the record to the new primary. Slowest — clients and resolvers cache DNS.
4. **Multi-host connection strings**: `host=db1,db2,db3 target_session_attrs=read-write` — the driver tries each host and keeps the one that accepts writes.

Whatever the method, the app must **retry**: transactions in flight on the dead primary are gone, and the first few connection attempts will fail.

---

## Part H — The old primary comes back
When the failed machine is repaired and starts, Patroni sees someone else holds the leader key, so it rejoins as a **replica**. But its WAL may contain a few transactions that never reached the new primary — its history has diverged. **`pg_rewind`** rolls its data files back to the point where the histories split, then it follows the new primary normally.

Those few rewound transactions are the data you lost — exactly your RPO from async replication.

---

## Part I — The full story: the primary dies at 2 AM
1. **02:07:00** — primary crashes; its Patroni stops renewing the leader key.
2. **02:07:30** — TTL expires.
3. Replicas compare positions; the most up-to-date eligible one wins the leader key in etcd and promotes itself.
4. The other replica re-points to the new primary.
5. HAProxy's health checks see the new node answering `/primary` → traffic shifts.
6. The app sees a burst of connection errors, retries, and recovers. Total impact ≈ 30–60 s.
7. Alerts fire; on-call checks the cluster is healthy.
8. Next morning: replace the hardware; old node rejoins via pg_rewind; review lost transactions (async lag at 02:07) and root cause.

---

## Recap in plain words
- Failover = detect, choose one, redirect, and fence the old primary.
- RPO is how much data you lose; RTO is how long you're down.
- Split-brain (two primaries) is worse than downtime.
- Majority vote (quorum) through a consensus store (etcd/Raft) guarantees one leader; use 3 or 5 nodes.
- Patroni holds a leased leader key; a primary that loses etcd demotes itself.
- Fencing (STONITH, watchdog) handles frozen nodes.
- Apps find the new primary via a health-checking proxy, VIP, DNS, or multi-host strings — and must retry.

**Next:** failover protects against a dead *machine*. But what if the data itself is wrong — someone ran `DELETE FROM orders` with no WHERE? Replicas copied that in milliseconds. We need backups. → **10. Backups and Recovery**

---

## Interview questions
> [!question]- The primary dies at 2 AM. Walk me through what happens.
> The leader key TTL expires, the most up-to-date eligible replica wins the key in etcd and promotes, the other replicas re-point, the proxy health checks reroute, the app retries, and the old primary later rejoins via pg_rewind. RTO is about 30–60 s, RPO is the async lag. (Part I)

> [!question]- What is split-brain, and how do you prevent it?
> Two nodes both accepting writes after a partition, so histories diverge. Prevent it with a quorum-based consensus store (3/5 nodes), primary self-demotion when it loses the DCS, fencing/STONITH, and a watchdog. (Parts C–F)

> [!question]- How does Patroni decide on a new leader?
> Whoever atomically acquires the expired leader key in etcd. Candidates must be healthy, within max lag, not tagged nofailover, and not behind a peer. Sync mode allows only sync standbys. (Part E)

> [!question]- After failover, how does the app find the new primary?
> A proxy health-checking Patroni's /primary endpoint, a floating VIP, a DNS update, or libpq multi-host with target_session_attrs — plus retries. (Part G)

> [!question]- With async replication, how much data can you lose on failover?
> Whatever was committed on the primary but not yet received by the promoted replica — the lag at that moment. Bound it with maximum_lag_on_failover or use sync/quorum replication. (Parts B, E)

## Self-check
- [ ] I can tell the 2 AM story start to finish without notes.
- [ ] I can explain why split-brain is worse than downtime.
- [ ] I can explain why 3 nodes is the minimum.
- [ ] I can explain what fencing adds beyond self-demotion.
- [ ] I can define RPO and RTO with examples.
