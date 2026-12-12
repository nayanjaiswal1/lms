---
kind: lesson
stable_key: engineering-playbook/db-scaling/precomputing-expensive-reads
course: engineering-playbook
section: db-scaling
section_title: Database Scaling (Postgres)
section_position: 3
title: 'DB Scaling 7: Precomputing Expensive Reads'
position: 7
estimated_minutes: 15
source:
  - knowledge/System Design/DB Scaling/07 - Precomputing Expensive Reads.md
---


# 07 · Precomputing Expensive Reads

> **Where we are:** ShopKart's sellers get a dashboard: "revenue per day, per product, last 90 days". It runs `SUM ... GROUP BY` over a billion order rows. Indexes help you *find* rows, but this query genuinely needs to *read and add up* hundreds of millions of them — every time someone opens the page. Caching the result helps, but the first load (and every cache miss) still melts the primary. The answer is to **do the work once, ahead of time**, and read the result.

---

## Part A — Why indexes and caches aren't enough here
An index makes "find user 42's orders" fast because the answer is small. A dashboard aggregate is different: the *input* is huge even if the *output* is 90 rows. No index lets you skip adding up the numbers.

A cache stores the output, but:
- the first computation is still enormous,
- every seller has a different dashboard (millions of cache keys),
- the data changes every second, so caches expire constantly.

So we move the expensive work from **read time** to **write time** (or to a background job): precompute.

---

## Part B — Denormalization: store the answer where you read it
Normalization means each fact is stored once (customer name lives only in `customers`). It keeps data correct but makes reads join and aggregate.

**Denormalization** deliberately stores redundant, derived data to make reads cheap:
- `posts.comment_count` instead of `SELECT COUNT(*) FROM comments WHERE post_id = ?`
- `orders.customer_name` copied in, so the order list needs no join
- a JSONB column holding a ready-to-render product card

What you pay:
- **Write amplification** — one change must update several places (rename a customer → update their orders too?).
- **Drift** — if any code path forgets to update the copy, the copies disagree. Keep copies in sync in the same transaction, with a trigger, or via events (module 14) — and keep the normalized data as the source of truth so you can always rebuild.
- More storage.

Use it when reads vastly outnumber writes, the copied data rarely changes, and the read is on a hot path. Don't denormalize "just in case".

---

## Part C — Materialized views: let Postgres store a query's result
A normal view is just a saved query — it runs every time. A **materialized view** runs the query once and stores the result as a real table:
```sql
CREATE MATERIALIZED VIEW seller_daily_revenue_mv AS
SELECT seller_id, date_trunc('day', created_at) AS day, sum(amount) AS revenue
FROM orders
GROUP BY 1, 2;

CREATE UNIQUE INDEX ON seller_daily_revenue_mv (seller_id, day);
```
The dashboard now reads a few dozen rows from it. To bring it up to date:
```sql
REFRESH MATERIALIZED VIEW CONCURRENTLY seller_daily_revenue_mv;
```
- Without `CONCURRENTLY`, the view is locked against reads during the refresh — dashboards hang.
- `CONCURRENTLY` keeps it readable, but requires a **unique index** on the view and is slower.
- Schedule refreshes (e.g. every 10 minutes with pg_cron) and accept that data is up to 10 minutes old.

The limitation: Postgres always **recomputes the entire query** on refresh. On a billion rows, that's still a big job every 10 minutes.

---

## Part D — Summary tables: incremental precomputation
Instead of recomputing everything, update the totals **as new data arrives**. Create your own summary table:
```sql
CREATE TABLE seller_daily_revenue (
  seller_id bigint, day date, revenue numeric, orders int,
  PRIMARY KEY (seller_id, day)
);
```
Option 1 — update on each order (same transaction as the order, or from an event consumer):
```sql
INSERT INTO seller_daily_revenue (seller_id, day, revenue, orders)
VALUES (:seller, :day, :amount, 1)
ON CONFLICT (seller_id, day)
DO UPDATE SET revenue = seller_daily_revenue.revenue + EXCLUDED.revenue,
              orders  = seller_daily_revenue.orders + 1;
```
(Watch out: a very popular seller turns their row into a hot row — module 03.)

Option 2 — a background job every few minutes processes only orders **since the last watermark** and adds them in. You can build layers of **rollups**: per-minute → per-hour → per-day, each computed from the one below.

The dashboard reads thousands of rows instead of a billion, and each update touches only new data.

---

## Part E — OLTP vs OLAP: two different kinds of work
Step back and notice that ShopKart now has two very different workloads:

| | OLTP (transactions) | OLAP (analytics) |
|---|---|---|
| Typical query | "Get order 123", "place this order" | "Revenue by region by month for 3 years" |
| Rows per query | A few | Millions to billions |
| Number of queries | Huge, thousands per second | Few, heavy |
| Best storage | Row-oriented (Postgres, MySQL) | Column-oriented (ClickHouse, BigQuery, Redshift, Snowflake) |

### Why not run analytics on the production primary?
- Big scans push the hot OLTP data out of the cache (shared_buffers and the OS page cache), so normal queries suddenly go to disk.
- They eat CPU and I/O that checkout needs.
- A 30-minute report holds an old snapshot the whole time → VACUUM can't clean up → bloat (module 01).
- Long queries can block schema migrations waiting for locks (module 11).

Options: run reports on a **dedicated read replica** (module 08) — simple, but still a row store; or copy data into a **columnar warehouse** using CDC (module 14).

### Why columnar stores are fast for analytics
A row store keeps each row's columns together on a page. A query that sums `amount` still reads every column of every row. A **column store** keeps each column in its own file:
- It reads only the 3 columns the query uses, not all 40.
- Values in one column are similar, so they compress 10× or more → less to read.
- It processes values in big vectorized batches.
Result: aggregating billions of rows in seconds. But updating a single row or fetching one order by ID is slow — so it complements Postgres, it doesn't replace it.

---

## Part F — Fixing the dashboard, step by step
"A dashboard query scans 1B rows on every load. Fix it."
1. **Ask how fresh it must be.** Almost always "a few minutes old is fine".
2. **Precompute** — incremental summary table (or a scheduled materialized view if the data is moderate). The dashboard reads the summary.
3. **Cache** the API response briefly on top.
4. **Move heavy analytics off the primary** — reporting replica now, columnar warehouse fed by CDC when users need flexible slicing ("by any dimension").
5. Keep the raw data as the source of truth so summaries can be rebuilt if logic changes.

---

## Recap in plain words
- When the input is huge, move work from read time to write time or a background job.
- Denormalize for hot read paths, but keep a source of truth and plan how copies stay in sync.
- Materialized views store a query result; REFRESH CONCURRENTLY needs a unique index and recomputes everything.
- Summary tables update incrementally and scale better.
- OLTP and OLAP are different workloads; keep analytics off the primary — replica or columnar warehouse.

**Next:** Part 2 is done — one server is now fast. But it's still **one** server: if it dies, ShopKart is down, and there's a limit to how many reads it can serve. Time to copy the data. → **8. Replication**

---

## Interview questions
> [!question]- A dashboard query scans 1B rows on every load. Fix it.
> Agree on freshness, precompute with incremental summary tables or a scheduled materialized view, cache the response, and move analytics to a replica or columnar warehouse via CDC. (Part F)

> [!question]- When do you denormalize, and what does it cost you?
> For hot, read-heavy paths over data that rarely changes. The costs are write amplification, drift between copies, and storage. Keep a normalized source of truth. (Part B)

> [!question]- Why not run analytics queries on the production primary?
> Cache eviction, CPU and I/O contention, long snapshots blocking VACUUM (bloat), and lock interference with migrations. (Part E)

## Self-check
- [ ] I can explain why an index doesn't help a big aggregate.
- [ ] I know why REFRESH CONCURRENTLY needs a unique index and what it still costs.
- [ ] I can write an incremental upsert into a summary table.
- [ ] I can explain why column stores are fast for aggregates and slow for point lookups.
