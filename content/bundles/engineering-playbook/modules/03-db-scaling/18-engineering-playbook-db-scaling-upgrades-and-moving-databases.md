---
kind: lesson
stable_key: engineering-playbook/db-scaling/upgrades-and-moving-databases
course: engineering-playbook
section: db-scaling
section_title: Database Scaling (Postgres)
section_position: 3
title: 'DB Scaling 18: Upgrades and Moving Databases'
position: 18
estimated_minutes: 15
source:
  - knowledge/System Design/DB Scaling/18 - Upgrades and Moving Databases.md
---


# 18 · Upgrades and Moving Databases

> **Where we are:** ShopKart runs Postgres 13, which is reaching end of life. The team wants Postgres 16 — and next year, to move from rented servers to a different data centre. Both are planned operations, not emergencies, but they touch every byte of data while customers are shopping. This module shows how to do them with almost no downtime, using tools we've already learned (replication, logical replication, proxies).

---

## Part A — Minor vs major upgrades
Postgres versions look like `16.4`: **16** is the major version, **4** the minor.

**Minor upgrades (16.3 → 16.4)** contain bug and security fixes only. The data format on disk doesn't change, so you just install the new binaries and restart. With a replicated cluster (module 09):
1. Upgrade and restart the replicas one at a time.
2. **Switchover** — a planned, controlled failover — to an upgraded replica.
3. Upgrade the old primary, which rejoins as a replica.
Downtime: a few seconds of reconnects during the switchover.

**Major upgrades (13 → 16)** change the on-disk format. The data must be converted or copied, and physical replication doesn't work between major versions (module 08). This is the hard one.

---

## Part B — Three ways to do a major upgrade

### Option 1: dump and restore
`pg_dump` from the old server, `pg_restore` into the new one (module 10).
- Simple and very safe.
- Downtime = full dump + full restore + rebuilding every index. Hours for a large database.
- Fine only for small databases.

### Option 2: pg_upgrade
`pg_upgrade` converts the system catalog to the new format and reuses the existing data files.
- With `--link`, it **hard-links** data files instead of copying them, so even a multi-terabyte database upgrades in **minutes**.
- Steps: stop the old cluster → run pg_upgrade → start the new cluster → regenerate statistics (before PG 18 they aren't carried over; run `vacuumdb --analyze-in-stages` so the planner quickly gets rough stats, then full ones).
- Replicas must be rebuilt afterwards.
- With `--link`, once the new cluster has started you **can't go back** to the old one — take a backup first.
- Downtime: minutes. Good when a short maintenance window is acceptable.

### Option 3: logical replication (near-zero downtime)
Use logical replication (module 08) to keep a new Postgres 16 cluster in sync with the old 13 cluster, then switch over.
1. Build the new PG 16 cluster; copy the schema: `pg_dump --schema-only | psql`.
2. On the old cluster: `CREATE PUBLICATION upgrade_pub FOR ALL TABLES;`
   On the new one: `CREATE SUBSCRIPTION upgrade_sub CONNECTION '...' PUBLICATION upgrade_pub;`
   It copies all existing data, then streams every change.
3. Wait until it's caught up. Verify row counts / checksums; run test traffic against the new cluster.
4. **Cutover** (a minute or less):
   - pause writes (pgBouncer's `PAUSE` command holds incoming queries instead of failing them),
   - wait until replication lag is zero,
   - **copy sequence values** — logical replication doesn't sync sequences, so without this the next INSERT on the new cluster would reuse IDs,
   - point pgBouncer at the new cluster and `RESUME`.
5. Optional safety net: set up reverse replication (new → old) so you can roll back if something's wrong.

Things to plan for: schema changes (DDL) aren't replicated — freeze migrations during the process; every table needs a primary key (or replica identity); large objects aren't replicated.

---

## Part C — Blue-green for databases
**Blue-green deployment** is a general pattern, and Option 3 is an example of it:
- **Blue** = the current production database.
- **Green** = the new one (new version, new hardware, new configuration), kept in sync with blue.
- Test green with real data and, if possible, shadowed read traffic.
- Switch traffic to green in seconds through the proxy.
- Keep blue running (ideally reverse-replicated) for quick rollback, then retire it.

The proxy layer from module 09 (HAProxy / pgBouncer) is what makes the switch fast and invisible to the app.

---

## Part D — Moving a live database to a new server or cloud
Same idea, choosing the replication type based on what's possible:
1. **Set up replication to the target.**
   - Same major version and network access between them → a **physical streaming replica** on the new server (module 08). Simplest: an exact copy.
   - Different version, or a provider that doesn't allow physical replication → **logical replication** or a CDC tool (module 14).
2. **Let it catch up** and watch lag. Test performance on the new hardware.
3. **Prepare the switch**: lower DNS TTLs days in advance; better, have the app connect through a proxy whose target you can change instantly.
4. **Cutover window**: pause or stop writes → wait for zero lag → promote the target (physical) or sync sequences (logical) → repoint traffic.
5. **Verify**, keep the old database as a fallback for a while, then decommission.

For cross-cloud or cross-datacentre moves, also plan for: network egress costs and time for the initial copy; moving app servers at the same time (an app in the old location talking to a DB in the new one adds latency to every query).

---

## Part E — Rolling restarts
Some configuration changes (like `shared_buffers`, module 01) need a restart. In an HA cluster:
1. Restart the replicas one by one.
2. Switchover to an up-to-date replica (Patroni: `patronictl switchover`).
3. Restart the former primary, which comes back as a replica.
Apps see one brief reconnect, like in Part A.

---

## Part F — Canary migrations
In a sharded or multi-tenant system (modules 13, 15), you don't have to change everything at once. Apply a risky migration or data change to **one shard or a few tenants first**, watch errors and latency, then roll it out to the rest. Combine with feature flags (module 11) so you can stop or roll back quickly.

---

## Part G — Runbooks
A **runbook** is a written, step-by-step procedure for a known operation or incident: failover, PITR restore, disk full, adding a replica, upgrade, rolling restart. A good one has:
- exact commands,
- checks after each step ("lag should be 0 before continuing"),
- rollback steps,
- who to contact.
Write them for the version of yourself that's been woken up at 3 AM. Practise them in **game days** (deliberately running failovers and restores in a safe environment) — an untested runbook, like an untested backup, is a hope.

---

## Recap in plain words
- Minor upgrades: rolling restart plus switchover — seconds of impact.
- Major upgrades: dump/restore (small DBs), pg_upgrade --link (minutes of downtime), or logical replication cutover (near-zero downtime).
- With logical replication, remember sequences and DDL.
- Blue-green: build the new one alongside, sync, switch through a proxy, keep the old for rollback.
- Moving servers or clouds is the same pattern with physical or logical replication.
- Canary risky changes on one shard or tenant; keep tested runbooks.

**Next:** to plan upgrades, catch incidents early and know when to scale, you need to see what your database is doing — and predict what it will need. → **19. Monitoring and Capacity Planning**

---

## Interview questions
> [!question]- How do you upgrade Postgres 13 → 16 with near-zero downtime?
> Logical replication into a new PG16 cluster: copy the schema, publication/subscription, catch up and verify, then a short cutover (pause pgBouncer, zero lag, sync sequences, switch, resume) with optional reverse replication for rollback. If minutes of downtime are fine, use pg_upgrade --link. (Part B)

> [!question]- How do you move a live DB to a new server or cloud?
> Replicate to the target (physical if same version and reachable, otherwise logical/CDC), catch up and test, switch through a proxy or low-TTL DNS in a short cutover, verify, and keep the old as fallback. (Part D)

## Self-check
- [ ] I can compare the three major-upgrade methods with their downtime.
- [ ] I can explain why sequences must be copied in a logical cutover.
- [ ] I can describe blue-green for databases.
- [ ] I can do a rolling restart with a switchover.
