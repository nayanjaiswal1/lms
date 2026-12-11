---
kind: lesson
stable_key: engineering-playbook/db-scaling/old-data-and-huge-tables
course: engineering-playbook
section: db-scaling
section_title: Database Scaling (Postgres)
section_position: 3
title: 'DB Scaling 12: Old Data and Huge Tables'
position: 12
estimated_minutes: 15
source:
  - knowledge/System Design/DB Scaling/12 - Old Data and Huge Tables.md
---


# 12 · Old Data and Huge Tables

> **Where we are:** ShopKart is four years old. The `events` table (clicks, page views) has 3 billion rows; `orders` has 800 million. 95% of queries touch the last 3 months, but everything is slower because of the other 95% of the data: bigger indexes, VACUUM runs for hours, backups take all night, and the last index build took a day. Also, `orders.id` is about to hit the integer limit. This module is about the **life cycle** of data: how it ages, moves, and dies.

---

## Part A — Why big tables hurt even when you don't query old data
Old rows still cost you:
- **Indexes** cover all rows, so they're bigger, and fewer of their pages fit in memory.
- **VACUUM** has to walk the whole table (and freeze old rows — module 01).
- **Backups and restores** copy everything; restore time (your RTO, module 10) grows with size.
- **Schema changes and index builds** (module 11) take longer.

So the goal is to keep the **hot** part of the data small and move the **cold** part somewhere cheaper. Think of data as moving through stages: **hot → warm → archived → deleted**, governed by a retention policy (often driven by law: invoices may need to be kept for years, personal data must be deleted on request).

---

## Part B — Deleting a lot of data is surprisingly expensive
"Delete events older than 2 years" sounds easy:
```sql
DELETE FROM events WHERE created_at < '2024-10-01';   -- 500 million rows
```
What actually happens:
- One giant transaction marks 500 million rows dead (module 01) — they're still on disk.
- It generates a huge amount of WAL → replicas fall behind (module 08).
- VACUUM later has to process 500 million dead rows.
- And after all that, **the file doesn't get smaller** — the space is only marked reusable.

---

## Part C — The best tool: partitions you can drop
If the table is **partitioned by time** (module 13 explains partitioning in full), each month lives in its own child table:
```
events (parent)
 ├── events_2024_09
 ├── events_2024_10
 ├── ...
 └── events_2026_10
```
Deleting a month is then a metadata operation:
```sql
ALTER TABLE events DETACH PARTITION events_2024_09 CONCURRENTLY;   -- PG 14+
DROP TABLE events_2024_09;
```
Instant, no dead tuples, no WAL flood, and the disk space is returned to the operating system immediately.

This is the single strongest argument for partitioning time-series data **before** it becomes huge — converting a 3-billion-row table later is itself a big project. The `pg_partman` extension creates future partitions and drops expired ones automatically.

---

## Part D — When the table isn't partitioned: delete in batches
Same idea as backfills in module 11 — many small transactions instead of one huge one:
```sql
DELETE FROM events
WHERE id IN (
  SELECT id FROM events
  WHERE created_at < '2024-10-01'
  LIMIT 10000
);
```
Run it in a loop:
- Make sure there's an index on `created_at` so each batch is cheap to find.
- Commit each batch; pause between them; slow down if replication lag rises.
- Let autovacuum keep up (or VACUUM between rounds).
- At the end, if you need the disk back, use **pg_repack** (online) rather than `VACUUM FULL` (locks the table).
- Then plan the move to a partitioned table, so you never do this again.

---

## Part E — Archiving: cold but still queryable
Sometimes old data can't be deleted — auditors, customer support, yearly reports still need it, just rarely. Options, from simplest:
1. **Cheaper storage in the same database**: detach old partitions and move them to a tablespace on cheaper, slower disks.
2. **A separate archive database**: move old partitions there; when needed, query them from production through `postgres_fdw` (a foreign table that looks local).
3. **Files in object storage**: export old partitions as **Parquet** files to S3/MinIO. Query them when needed with DuckDB, Trino, ClickHouse or Athena. Extremely cheap to store.
4. **Data warehouse holds full history** (module 07): Postgres keeps only the recent months; the warehouse keeps everything for analytics.
5. Keep **summary tables** (module 07) in Postgres for the common historical questions ("revenue per month since 2020"), so you rarely need the raw old rows.

---

## Part F — TTL: data that should expire automatically
Some data has a natural lifetime: sessions, OTP codes, idempotency keys (module 05), temporary carts. Postgres has no built-in "expire this row" feature. Options:
- **Time partitions + scheduled drop** — best for high volume.
- **A scheduled batch delete** (pg_cron) — fine for small tables.
- **Use a store with native TTL**: Redis keys with `EX`, Cassandra TTLs — natural for ephemeral data that doesn't need to be in Postgres at all.

---

## Part G — The integer ID that runs out
`serial` / `int` primary keys max out at **2,147,483,647** (about 2.1 billion). A busy table reaches that in a few years. When it does, every INSERT fails — a hard outage.

**Watch for it** before it's an emergency:
```sql
SELECT last_value FROM orders_id_seq;   -- compare with 2,147,483,647
```
Alert at around 50–70%.

**Fix it** with the online column swap from module 11 (Part G): add a `bigint` column, keep it in sync with a trigger, backfill, build the unique index concurrently, swap in a short transaction, and do the same for every column that references it.

**Emergency trick** if you're already almost out: restart the sequence at **−2,147,483,648** and count upward through negative numbers, buying years of time — only if no code assumes IDs are positive.

**Lesson**: create every new table with `bigint` (or UUIDv7, module 13) IDs. 8 bytes instead of 4 is nothing compared to this migration.

---

## Part H — Big values: TOAST
A page is 8 KB (module 01), so what happens to a 50 KB JSON document or a long description? Postgres automatically compresses large values and, if still big, moves them to a hidden side table called **TOAST** ("The Oversized-Attribute Storage Technique"). The main row keeps a pointer.

It's transparent, but it has consequences:
- `SELECT *` on a table with big JSONB/text columns fetches all that TOAST data, even if the page only shows the title → select only the columns you need.
- Updating one key inside a large JSONB value rewrites the **whole** value → lots of WAL and bloat. Split frequently-changing fields into normal columns.
- Files, images and PDFs don't belong in the database at all: put them in object storage and store the URL.

---

## Recap in plain words
- Old data makes every operation slower even if you never query it; keep the hot set small.
- Big DELETEs create dead rows and WAL floods and don't free disk.
- Time partitions turn deletion into an instant DROP — partition early.
- Otherwise delete in small, throttled batches, then pg_repack.
- Archive to cheap tablespaces, archive DBs, Parquet files, or a warehouse.
- Watch integer ID sequences; migrate to bigint online; use bigint from day one.
- TOAST stores large values out of line; avoid SELECT * and storing files in the DB.

**Next:** partitioning keeps one server manageable. But what happens when even the hot data and the write load are too much for one machine? We split the data across machines. → **13. Partitioning and Sharding**

---

## Interview questions
> [!question]- How do you delete 500M old rows without killing the DB?
> If partitioned by time, detach and drop partitions (instant, frees disk). Otherwise, delete in small throttled batches with an index on the date, let VACUUM keep up, pg_repack at the end, then move to partitioning. (Parts B–D)

> [!question]- Your int primary key is about to overflow. How do you migrate?
> Online bigint column swap: new column, trigger, batched backfill, concurrent unique index, short swap, then FKs. Emergency stopgap: restart the sequence at negative values. Monitor sequences. (Part G)

> [!question]- How do you archive data older than 2 years while keeping it queryable?
> Partition by time. Move old partitions to a cheap tablespace or an archive DB (via postgres_fdw), or export them to Parquet in object storage queried by DuckDB/Trino, or keep history in a warehouse. Keep summary tables for common questions. (Part E)

## Self-check
- [ ] I can explain why DELETE doesn't free disk but DROP PARTITION does.
- [ ] I can write a batched delete and list its safety rules.
- [ ] I can name four archiving options.
- [ ] I know the int limit and how to monitor it.
- [ ] I can explain TOAST and why SELECT * hurts.
