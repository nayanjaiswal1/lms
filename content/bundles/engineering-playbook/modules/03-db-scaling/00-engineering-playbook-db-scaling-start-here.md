---
kind: lesson
stable_key: engineering-playbook/db-scaling/start-here
course: engineering-playbook
section: db-scaling
section_title: Database Scaling (Postgres)
section_position: 3
title: 'DB Scaling: Start Here'
estimated_minutes: 15
source:
  - knowledge/System Design/DB Scaling/00 - Start Here.md
---


# DB Scaling — A Course You Read Front to Back

## What this is
This is not a list of facts. It is one story, told in 20 short modules. Each module starts with a **problem** that appears as an app grows, explains the **idea** that solves it, shows **what that idea costs**, and that cost becomes the next module's problem. If you read in order, every concept arrives exactly when you need it.

Everything is about **Postgres you run yourself** (no managed cloud magic), because that's where you actually have to understand what's happening.

## The story: ShopKart
ShopKart is an online store. We follow its database from launch to 100 million users:

- **Day 1** — one server, a few thousand users. Everything is fast.
- **Year 1** — pages get slow. We learn how Postgres works inside, and how to make one server fast.
- **Year 2** — one server isn't safe or big enough. We add replicas, failover, and backups.
- **Year 3** — the data is huge and the schema must change without downtime. We learn migrations, partitioning, sharding, events.
- **Year 4** — we go global and enterprise. Multi-tenancy, security, multi-region.
- **Always** — things break at 2 AM. We learn to debug, upgrade, monitor, and plan.

## How to study each module
1. **Read the lesson once, slowly.** It's written to be read like a chapter, not skimmed.
2. **Close it and explain the "Recap" out loud** in your own words.
3. **Interview questions** at the bottom: answer out loud first, then open the folded answer.
4. **Self-check**: tick only what you can explain without looking.
5. Revise on Day 1 → Day 3 → Day 7 → Day 21 — only the questions you missed.

## The modules

**Part 1 — How Postgres works inside (the foundation)**
- **1. How Postgres Stores and Changes Data** — pages, WAL, MVCC, VACUUM. Everything else builds on this.
- **2. Transactions and Isolation** — what "consistent" really means when users act at the same time.
- **3. Concurrency and Locking** — two people buy the last item. Who wins?

**Part 2 — Making one server fast**
- **4. Indexes and Slow Queries** — why a query is slow and how to fix it.
- **5. How the App Talks to the DB** — N+1, pagination, bulk inserts, safe retries.
- **6. Connections and Caching** — too many connections, Redis, cache stampedes, write spikes.
- **7. Precomputing Expensive Reads** — dashboards, denormalization, materialized views, OLTP vs OLAP.

**Part 3 — More than one server**
- **8. Replication** — copies of the DB to scale reads, and the lag problem.
- **9. Failover** — the primary dies at 2 AM.
- **10. Backups and Recovery** — someone ran DELETE without WHERE.

**Part 4 — Living with change and size**
- **11. Changing the Schema Without Downtime** — why one ALTER can freeze the site, and expand → migrate → contract.
- **12. Old Data and Huge Tables** — deleting, archiving and expiring data; the int ID that runs out.
- **13. Partitioning and Sharding** — splitting data inside one server, then across servers.
- **14. Keeping Other Systems in Sync** — outbox, CDC, CQRS.

**Part 5 — Going global and enterprise**
- **15. Multi-Tenancy and Security** — many customers in one system, isolated and secured.
- **16. Going Multi-Region** — users on two continents, and laws about where data lives.

**Part 6 — Running it in production**
- **17. Firefighting Production Incidents** — CPU 100%, blocking locks, bloat, disk full: step-by-step runbooks.
- **18. Upgrades and Moving Databases** — major-version upgrades and server moves with near-zero downtime.
- **19. Monitoring and Capacity Planning** — what to watch, what to alert on, and when to shard.

**Finale**
- **20. Putting It Together - The Scaling Path** — the classic opening interview question, answered using everything above.


## Progress
- [ ] 01 · [ ] 02 · [ ] 03 · [ ] 04 · [ ] 05
- [ ] 06 · [ ] 07 · [ ] 08 · [ ] 09 · [ ] 10
- [ ] 11 · [ ] 12 · [ ] 13 · [ ] 14 · [ ] 15
- [ ] 16 · [ ] 17 · [ ] 18 · [ ] 19 · [ ] 20

**Short on time before an interview?** Read 20 first (the big picture), then 08, 04, 06, 13, 09, 11, 17.
