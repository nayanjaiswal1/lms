---
kind: lesson
stable_key: engineering-playbook/db-scaling/backups-and-recovery
course: engineering-playbook
section: db-scaling
section_title: Database Scaling (Postgres)
section_position: 3
title: 'DB Scaling 10: Backups and Recovery'
position: 10
estimated_minutes: 15
source:
  - knowledge/System Design/DB Scaling/10 - Backups and Recovery.md
---


# 10 · Backups and Recovery

> **Where we are:** ShopKart survives machine failures now. Then, at 3:15 PM on a Tuesday, an engineer fixing a data issue runs `DELETE FROM orders;` — they forgot the WHERE clause. 40 million orders gone. Within milliseconds, both replicas faithfully delete them too. Failover is useless here: every copy is equally wrong. This module is about getting back to **3:14 PM**.

---

## Part A — Replication is not a backup
This is the first sentence to say in any backup discussion.
- **Replication** protects against **hardware failure**: a dead disk, a dead server. It copies every change immediately — including mistakes.
- **Backups** protect against **logical failure**: human error, application bugs that corrupt data, ransomware, a bad migration. They let you go back in time.

You need both. And the useful question isn't "do we have backups?" but "how much data can we lose, and how fast can we get it back?" — RPO and RTO again (module 09):
- Nightly dump → RPO up to 24 hours.
- Continuous WAL archiving → RPO of seconds to minutes.
- Restoring 5 TB from object storage → RTO of hours.
- Delayed replica (Part F) → RTO of minutes for "oops" mistakes.

---

## Part B — Logical backups: pg_dump
`pg_dump` connects like a normal client and exports your schema and data as SQL (or a compressed custom format). `pg_restore` loads it back.
```bash
pg_dump -Fc -d shop -f shop.dump          # whole database
pg_dump -Fc -d shop -t orders -f orders.dump   # one table
pg_restore -d shop_restored -j 8 shop.dump      # parallel restore
```
Good:
- Portable across Postgres versions and machines.
- Can back up or restore a single table.
Bad:
- Slow on big databases — and restore is slower still, because every index must be rebuilt.
- It's a snapshot of **one moment**. You can't restore to "3:14 PM" unless a dump happened at 3:14 PM.
Use it for small databases, copying individual tables, and moving data between versions.

---

## Part C — Physical backups: pg_basebackup
A physical backup copies Postgres's **data files** themselves, while the server keeps running.
- Restore is fast: just put the files back — no index rebuild.
- It's also exactly how replicas are created (module 08).
- Limits: same major version, whole cluster only.

On its own, a physical backup is also just one moment. The magic comes from combining it with the WAL.

---

## Part D — WAL archiving and Point-In-Time Recovery (PITR)
Recall the key sentence from module 01: **the WAL is a complete, ordered record of every change.** If you keep **all** of it, you can rebuild the database as it was at any moment.

The recipe:
1. **Base backup** — a physical copy taken, say, every Sunday.
2. **WAL archive** — every WAL segment the primary finishes is copied to safe storage (S3, MinIO, NFS) via `archive_command` or a backup tool. `archive_timeout` forces a new segment every N seconds even when traffic is quiet, which bounds your RPO.
3. **To recover**: restore Sunday's base backup, then replay archived WAL **forward** — and stop exactly where you want:
   ```
   restore_command        = '... fetch WAL segment from archive ...'
   recovery_target_time   = '2026-10-06 15:14:59'
   recovery_target_action = 'pause'
   ```
   You can also stop at a transaction ID (`recovery_target_xid`) or a WAL position (`recovery_target_lsn`).

```
Sunday base backup ──replay WAL Mon, Tue...──▶ stop at Tue 15:14:59 ✔
                                               (the DELETE at 15:15 is never applied)
```

That's **Point-In-Time Recovery**: go back to any second covered by your base backups + WAL archive.

---

## Part E — Recovering from the 3:15 PM DELETE
1. **Don't fail over** — the replicas already have the DELETE. Find the exact time (or transaction ID) from logs or `pg_stat_statements`.
2. **Restore to a separate server**, not over production. Use PITR to replay up to 15:14:59 and pause.
3. **Verify** the data there: the orders exist, counts look right.
4. **Copy only the lost rows back** into production — with `pg_dump -t orders` from the restored server, `COPY`, or a `postgres_fdw` link and `INSERT ... SELECT`. Why not just replace production with the restored copy? Because since 3:15 PM, customers placed new orders, paid, and signed up. Production has hours of valid data you must keep.
5. If you had a **delayed replica** (Part F), skip steps 2–3: pause it and copy the rows from there in minutes.
6. Afterwards, prevent the repeat: humans don't get write access to production by default, manual sessions start with `BEGIN` so mistakes can be rolled back, scripts are reviewed, dangerous statements are blocked by tooling.

---

## Part F — The delayed replica: a time machine on standby
A normal replica, configured to stay deliberately behind:
```
recovery_min_apply_delay = '1h'
```
It receives WAL immediately but waits an hour before applying it. When someone runs a destructive command, you have an hour to notice, pause the replica's replay, and pull the old data out of it. Recovery in minutes instead of hours of PITR.

---

## Part G — Backing up a 5 TB database
`pg_dump` is out: hours to dump, much longer to restore. Real setups use dedicated tools — **pgBackRest** or **WAL-G**:
- **Full + differential + incremental** backups: a weekly full, then daily backups of only what changed.
- **Parallel and compressed**, sent straight to object storage, optionally **encrypted**.
- **Continuous WAL archiving** built in.
- **Take backups from a replica**, so the primary isn't slowed down.
- **Retention policies**: e.g. keep 4 weekly fulls and 30 days of WAL; delete older ones automatically.
- A copy in another location/region, in case the whole site is lost.
Alternative: filesystem/volume **snapshots** (ZFS, LVM, cloud disks) — nearly instant, but they must be consistent (snapshot all volumes at the same instant, or wrap with `pg_backup_start/stop`) and still need WAL archiving for PITR.

And measure the **restore time** for 5 TB. That number — not what's written in a design document — is your real RTO.

---

## Part H — How do you know your backups work?
Teams discover their backups are broken at the worst possible moment. So test them like any other feature:
- **Automated restore drills**, e.g. weekly: restore the latest backup to a scratch server, replay WAL to a recent point, run sanity checks (row counts, latest order timestamp), record how long it took.
- **Checksums**: enable `data_checksums` when creating the cluster so corruption is detected; use `pgbackrest verify`.
- **Alerts** on backup job failures and on WAL archiving failures (`pg_stat_archiver.failed_count` increasing). A broken `archive_command` also means WAL piles up on the primary's disk (module 17).

Remember: **a backup that has never been restored is a hope, not a backup.**

---

## Recap in plain words
- Replication copies mistakes instantly; backups let you go back in time. You need both.
- pg_dump is portable and selective but slow and single-moment.
- Physical backups + archived WAL = Point-In-Time Recovery to any second.
- For a bad DELETE: PITR to a separate server, copy back only the lost rows.
- A delayed replica turns hours of recovery into minutes.
- Big databases use pgBackRest/WAL-G with incremental backups from a replica.
- Only tested restores count.

**Next:** Part 3 is done — ShopKart's data is safe. Now the product team wants changes: new columns, renamed fields, bigger IDs — on tables with hundreds of millions of rows that can't go offline. → **11. Changing the Schema Without Downtime**

---

## Interview questions
> [!question]- Someone ran DELETE without a WHERE at 3:15 PM. How do you recover?
> Don't fail over. PITR a copy on a separate server to 15:14:59 (or use a delayed replica), verify, then copy back only the lost rows so later valid writes are kept. Then fix access and process. (Part E)

> [!question]- How do you back up a 5 TB database?
> Physical full plus incremental backups with pgBackRest/WAL-G, taken from a replica, plus continuous WAL archiving, compression, encryption, retention and an offsite copy. Measure restore time. (Part G)

> [!question]- What are RPO and RTO, and how do you design for each?
> RPO is acceptable data loss: WAL archiving or sync replicas shrink it. RTO is acceptable downtime: hot standbys with automatic failover and delayed replicas shrink it. Replication handles hardware failure; backups handle logical errors. (Part A)

> [!question]- How do you know your backups actually work?
> Scheduled automated restore drills with sanity checks and timing, checksums/verify, and alerts on backup and archiver failures. (Part H)

## Self-check
- [ ] I can explain why replication is not a backup.
- [ ] I can explain PITR in three parts: base backup, WAL archive, recovery target.
- [ ] I can explain why we restore to a separate server and copy rows back.
- [ ] I can compare pg_dump and physical backups.
- [ ] I can describe a restore drill.
