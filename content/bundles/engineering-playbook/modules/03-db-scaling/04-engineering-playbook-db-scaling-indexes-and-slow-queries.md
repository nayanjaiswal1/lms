---
kind: lesson
stable_key: engineering-playbook/db-scaling/indexes-and-slow-queries
course: engineering-playbook
section: db-scaling
section_title: Database Scaling (Postgres)
section_position: 3
title: 'DB Scaling 4: Indexes and Slow Queries'
position: 4
estimated_minutes: 15
source:
  - knowledge/System Design/DB Scaling/04 - Indexes and Slow Queries.md
---


# 04 · Indexes and Slow Queries

> **Where we are:** ShopKart's `orders` table passed 50 million rows. The "My Orders" page that took 20 ms at launch now takes 4 seconds. Nothing is broken — the data just grew. This module explains why queries get slow, how indexes fix them, how to read what Postgres is doing, and what indexes cost you in return.

---

## Part A — Why a query gets slow as data grows
Remember from module 01: a table is an unordered pile of 8 KB pages (the heap). When you ask:
```sql
SELECT * FROM orders WHERE user_id = 42;
```
and there's no index, Postgres has only one option: read **every page** and check every row. That's a **sequential scan**. With 1,000 rows it's instant. With 50 million rows it's gigabytes of reading — for a user who has 12 orders.

The work grows with the table, not with the answer. That's the core problem indexes solve.

---

## Part B — What an index is
Think of the index at the back of a textbook. Instead of reading every page to find "replication", you look it up alphabetically and it says "pages 112, 187". A database index is the same idea: a separate, **sorted** structure that maps values to row locations.

The default index type is the **B-tree** — a balanced tree. Each level narrows the search, so even 50 million rows need only 3–4 page reads to find a value:
```
                [ 1000 | 5000 ]                 ← root
         /            |            \
  [100|500]     [2000|3500]     [7000|9000]     ← internal pages
     ...            ...              ...
  leaf pages: sorted user_ids → row locations   ← leaves (also linked left↔right)
```
```sql
CREATE INDEX idx_orders_user ON orders (user_id);
```
Now "My Orders" reads a few index pages + 12 heap pages instead of the whole table.

Because B-tree leaves are sorted and linked, the same index also serves:
- equality: `user_id = 42`
- ranges: `created_at BETWEEN ...`, `>`, `<`
- sorting: `ORDER BY created_at` without a separate sort step
- prefix text search: `LIKE 'abc%'` (not `'%abc'`)

---

## Part C — Indexes that cover more than one column
"My Orders" actually runs:
```sql
SELECT * FROM orders WHERE user_id = 42 ORDER BY created_at DESC LIMIT 20;
```
With an index on `user_id` only, Postgres finds 12 (or 12,000) rows and then sorts them. With a **composite index**:
```sql
CREATE INDEX ON orders (user_id, created_at);
```
the entries are sorted by `user_id`, and *within each user* by `created_at`. Postgres jumps to user 42 and reads the newest 20 entries in order — no sort at all.

### The leftmost-prefix rule (phone book analogy)
A phone book is sorted by **last name, then first name**. Finding "Sharma, Rahul" is easy. Finding all "Sharma"s is easy. Finding everyone with first name "Rahul" is hopeless — Rahuls are spread across every last name.

An index on `(a, b)` behaves the same:
- `WHERE a = ?` → ✅ uses it
- `WHERE a = ? AND b = ?` → ✅
- `WHERE a = ? ORDER BY b` → ✅
- `WHERE b = ?` → ❌ not efficiently (needs its own index on `b`)

(Postgres can sometimes scan the whole index anyway, and PG18 adds "skip scan" for a few distinct `a` values — but don't design around that.)

**Column order rule:** columns compared with `=` first, then the range or ORDER BY column.

---

## Part D — Smarter index shapes

**Covering index (index-only scan).** Even after finding the row in the index, Postgres usually visits the heap page to get the other columns. If the index already contains everything the query needs, it can skip the heap:
```sql
CREATE INDEX ON orders (user_id, created_at) INCLUDE (total, status);
```
This is an **index-only scan**. It relies on the visibility map (module 01) being up to date — another reason VACUUM matters.

**Partial index.** Index only the rows you query. If workers always look for `status = 'pending'` and that's 0.1% of rows:
```sql
CREATE INDEX ON jobs (created_at) WHERE status = 'pending';
```
Tiny, fast, cheap to maintain.

**Expression index.** If the query wraps the column in a function, a normal index can't be used:
```sql
SELECT * FROM users WHERE lower(email) = 'a@b.com';
CREATE INDEX ON users (lower(email));      -- matches the expression
```

---

## Part E — Other index types (when values aren't simple)
B-tree handles single values that can be sorted. Some data is different:

- **GIN (Generalized Inverted Index)** — for values that contain *many* keys: JSONB documents, arrays, full-text search. Like a book's index listing every page each word appears on.
  ```sql
  CREATE INDEX ON products USING gin (attributes);           -- attributes @> '{"color":"red"}'
  CREATE INDEX ON products USING gin (name gin_trgm_ops);    -- ILIKE '%phone%' with pg_trgm
  ```
  Slower to update and bigger than B-tree; can't help with ORDER BY.
- **GiST** — geometric and range data: "stores within 5 km" (PostGIS), overlapping time ranges, nearest-neighbour.
- **BRIN (Block Range Index)** — stores only min/max per group of pages. For huge tables where values follow physical order (an append-only log table by `created_at`), it's a few KB instead of GBs and still skips most of the table.
- **Hash** — equality only; rarely better than B-tree.

Quick decision: scalar equality/range/sort → B-tree. JSONB/array/text search → GIN. Geo/ranges → GiST. Gigantic time-ordered append-only table → BRIN.

---

## Part F — Seeing what Postgres actually does: EXPLAIN ANALYZE
Before Postgres runs a query, its **planner** estimates the cost of different strategies (seq scan? which index? which join method?) using **statistics** about your data, and picks the cheapest. `EXPLAIN ANALYZE` runs the query and shows the chosen plan with real numbers:
```sql
EXPLAIN (ANALYZE, BUFFERS)
SELECT * FROM orders WHERE user_id = 42 ORDER BY created_at DESC LIMIT 20;
```
```
Limit  (actual time=0.05..0.09 rows=20)
  -> Index Scan Backward using orders_user_id_created_at_idx on orders
       Index Cond: (user_id = 42)
       Buffers: shared hit=24
```
How to read it:
- Read from the innermost (most indented) line outward.
- **Scan types**: `Seq Scan` (whole table) → `Index Scan` (index, then heap) → `Bitmap Heap Scan` (collect many matches from index, then read heap pages in order) → `Index Only Scan` (no heap).
- **estimated rows vs actual rows**: if Postgres expected 10 rows and got 2 million, its statistics are wrong and the plan is probably bad.
- **Buffers**: `shared hit` = found in memory; `read` = went to disk.
- Red flags: Seq Scan on a big table with a selective filter; a Nested Loop running thousands of times; `Sort Method: external merge Disk` (sort spilled to disk — `work_mem` too small).

---

## Part G — "I added an index, why isn't Postgres using it?"
The planner isn't stubborn; it's following its estimates. Common reasons:
1. **The query matches a large fraction of rows.** Reading 40% of the table through an index (random jumps) is slower than one sequential pass. Seq scan is correct here.
2. **Stale statistics.** After big data changes, estimates are wrong. Run `ANALYZE orders;`. For correlated columns (city + pincode), add `CREATE STATISTICS`.
3. **Function or type cast on the column**: `WHERE lower(email) = ...`, `WHERE created_at::date = ...`, comparing an integer column to a text parameter.
4. **Leading wildcard**: `LIKE '%phone'` — B-tree can't help (use trigram GIN).
5. **Wrong column order** in a composite index (Part C).
6. **Tiny table** — scanning 3 pages beats using an index.
7. **Cost settings for spinning disks**: default `random_page_cost = 4` makes index jumps look expensive. On SSDs, set ~1.1.
8. **Low selectivity column** (e.g. boolean `is_active` where 95% are true) — use a partial index for the rare value.

---

## Part H — What indexes cost
Indexes aren't free; they're a trade of **write cost for read speed**.
- Every INSERT writes to **every** index. Every non-HOT UPDATE does too (module 01).
- More writes → more WAL → more replication traffic and bigger backups.
- They take disk and compete for RAM with your actual data.
- Indexing a frequently-updated column prevents HOT updates.

So: index for real query patterns, and remove dead weight:
```sql
SELECT relname, indexrelname, idx_scan, pg_size_pretty(pg_relation_size(indexrelid))
FROM pg_stat_user_indexes WHERE idx_scan = 0;
```
(Check replicas too — they keep their own usage stats.)
Indexes also bloat over time; rebuild online with `REINDEX INDEX CONCURRENTLY`.

---

## Part I — Adding an index to a huge live table
A normal `CREATE INDEX` blocks **all writes** to the table until it finishes. On 500 million rows that could be an hour of failed checkouts.
```sql
CREATE INDEX CONCURRENTLY idx_orders_status ON orders (status);
```
`CONCURRENTLY` lets reads and writes continue. The trade-offs:
- It's slower (scans the table twice, waits for older transactions to finish).
- It can't run inside a transaction block (matters for migration tools).
- If it fails halfway, it leaves an **INVALID** index that still slows writes but is never used. Find and drop it, then retry:
  ```sql
  SELECT indexrelid::regclass FROM pg_index WHERE NOT indisvalid;
  DROP INDEX CONCURRENTLY idx_orders_status;
  ```
- Give it memory (`SET maintenance_work_mem = '2GB'`), run off-peak, watch disk space and replication lag.

---

## Part J — A repeatable process for any slow query
1. **Find the queries that matter.** `pg_stat_statements` aggregates every query shape. Sort by `total_exec_time`, not just mean time — a 5 ms query run 10 million times hurts more than one 10 s report.
2. **`EXPLAIN (ANALYZE, BUFFERS)`** the top offenders.
3. **Fix estimates first** if estimated vs actual rows are far apart (`ANALYZE`, extended statistics).
4. **Add or fix the index** to match the WHERE + ORDER BY.
5. **Rewrite the query** if needed: no functions on indexed columns, select only needed columns, big OR chains → UNION, fix N+1 in the app (module 05).
6. **Rule out outside causes**: is it waiting on locks (`pg_stat_activity.wait_event`)? Is the table bloated? Is the cache hit ratio low? Is the disk saturated?
7. **Verify** with EXPLAIN again and watch the metric after deploy.

---

## Recap in plain words
- Without an index, work grows with the table size; with one, it grows with the answer size.
- B-tree indexes handle equality, ranges and sorting; composite indexes follow the leftmost-prefix rule.
- Covering, partial and expression indexes make indexes smaller or skip the heap.
- GIN for JSONB/arrays/text, GiST for geo/ranges, BRIN for huge time-ordered tables.
- EXPLAIN ANALYZE shows the real plan; compare estimated vs actual rows.
- Every index slows writes; build big ones CONCURRENTLY.

**Next:** many slow pages aren't caused by one bad query but by *how the application talks to the database* — hundreds of tiny queries, deep pagination, row-by-row inserts. → **5. How the App Talks to the DB**

---

## Interview questions
> [!question]- A query is slow. What are your debugging steps?
> pg_stat_statements to find it → EXPLAIN (ANALYZE, BUFFERS) → fix statistics → add or adjust the index → rewrite the query → check locks, bloat, cache and I/O → verify. (Part J)

> [!question]- Why might Postgres ignore your index?
> A large fraction of rows match, stale statistics, a function or cast on the column, a leading wildcard, wrong composite column order, a tiny table, random_page_cost set for spinning disks, or a low-selectivity column. (Part G)

> [!question]- Composite index on (a, b): does WHERE b = ? use it?
> Not efficiently — it's sorted by a first (phone book). Create an index on b. (Part C)

> [!question]- How do you add an index to a 500M-row table without blocking writes?
> CREATE INDEX CONCURRENTLY; if it fails, drop the INVALID index and retry; off-peak with more maintenance_work_mem. (Part I)

> [!question]- What does each extra index cost you on writes?
> An extra write on every insert and non-HOT update, more WAL, replication and backup volume, disk and RAM, and lost HOT updates if it's on a hot column. (Part H)

> [!question]- When would you use a GIN index vs a B-tree?
> GIN for values holding many keys (JSONB, arrays, full-text, trigram). B-tree for single sortable values (equality, range, ORDER BY). (Part E)

## Self-check
- [ ] I can explain seq scan vs index scan with the textbook-index analogy.
- [ ] I can explain the leftmost-prefix rule with the phone-book analogy.
- [ ] I can read an EXPLAIN plan and name four red flags.
- [ ] I can list five reasons an index is ignored.
- [ ] I know what to do if CREATE INDEX CONCURRENTLY fails.
