---
kind: lesson
id_key: interview-prep-45/note-index-types-and-low-cardinality
course: interview-prep-45
section: backend-databases
section_title: "Databases (PostgreSQL)"
section_position: 9
section_group: "Backend"
title: "Notes: Index Types and the Low-Cardinality Problem"
position: 21
estimated_minutes: 25
source:
    - 05-sql-databases.md
---

The Indexing lesson covers how a B-tree finds a row, selectivity, EXPLAIN ANALYZE and the leftmost-prefix rule, and the hierarchical-data lesson covers a partial index in use. This note adds the full catalogue of index types interviewers ask you to name, and the deeper "why does a low-cardinality index fail" answer, with the fixes.

## Index types and when to use them

- **B-tree** (default): equality, range, `ORDER BY`, `GROUP BY`.
- **Hash**: exact equality only, no range support. Postgres: `USING HASH`.
- **Composite**: queries filtering on several columns; the left-prefix rule applies.
- **Unique**: enforces uniqueness (a duplicate insert errors).
- **Full-text**: MySQL `FULLTEXT` with `MATCH ... AGAINST`; Postgres `GIN` over `to_tsvector` with `@@ to_tsquery`.
- **Partial (filtered)**: index only a subset of rows, saving space.
- **Clustered vs non-clustered**: the clustered index is the table's physical order and is created automatically on the primary key (InnoDB); a non-clustered index is a separate structure pointing back at rows.

```sql
CREATE INDEX idx_age ON users(age);                          -- B-tree: range and ORDER BY
CREATE INDEX idx_id_hash ON users USING HASH (id);           -- WHERE id = 5 only, not id > 5
CREATE INDEX idx_city_status ON orders(city, status);        -- usable for city, or city+status; NOT status alone
CREATE UNIQUE INDEX idx_email ON users(email);
CREATE INDEX idx_content ON articles USING GIN (to_tsvector('english', content));
SELECT * FROM articles WHERE to_tsvector('english', content) @@ to_tsquery('database & indexing');
CREATE INDEX idx_active_users ON users(email) WHERE status = 'active';
-- inspect / drop
SELECT indexname, indexdef FROM pg_indexes WHERE tablename = 'users';   -- MySQL: SHOW INDEX FROM users;
DROP INDEX idx_age;                                                     -- MySQL: DROP INDEX idx_age ON users;
```

Key interview points: too many indexes slow `INSERT`/`UPDATE`/`DELETE`; index columns used in `WHERE`, `JOIN` and `ORDER BY`; high-cardinality columns benefit most (email beats gender); always run `EXPLAIN` to confirm the index is actually used.

```knowledge-check
{ "questions": [
    { "id": "ip45-notes-idxtypes-q1", "type": "mcq", "prompt": "With an index on `orders(city, status)`, which query cannot use it?",
      "options": [
        {"id":"a","text":"WHERE city = 'NYC'"},
        {"id":"b","text":"WHERE city = 'NYC' AND status = 'active'"},
        {"id":"c","text":"WHERE status = 'active'"},
        {"id":"d","text":"WHERE city = 'NYC' ORDER BY status"}],
      "correct": "c",
      "explanation": "The left column is skipped, so the left-prefix rule is broken." },
    { "id": "ip45-notes-idxtypes-q2", "type": "mcq", "prompt": "Which index type supports only exact equality lookups?",
      "options": [
        {"id":"a","text":"B-tree"},
        {"id":"b","text":"Hash"},
        {"id":"c","text":"Composite"},
        {"id":"d","text":"Partial"}],
      "correct": "b",
      "explanation": "Hash indexes cannot serve ranges or ordering, so `id > 5` falls back to another plan." }
] }
```

## Why low-cardinality indexes fail

It is an I/O amplification problem. The index lookup is cheap; fetching the actual rows is what kills performance.

```text
Index Value -> Index Page -> Data Page (Heap)
                 fast          expensive
```

- **Heap fetch is the bottleneck.** Even with index pages cached, each matching row still needs a separate disk read. A boolean or `status` column matches thousands of rows, so thousands of random I/Os.
- **Writes suffer.** Many rows sharing one index key create hot pages, latch contention and page splits under concurrency; boolean/status indexes are especially harmful in high-write OLTP.
- **The optimizer can lie.** Stale statistics, missing histograms, correlated predicates and generic plans make it misestimate row counts and choose a bad plan even when a good index exists.
- **Correlation matters more than cardinality alone.** In `WHERE status = 'pending' AND created_at >= NOW() - INTERVAL '1 day'`, if pending rows cluster in recent timestamps, physical correlation cuts I/O sharply; Postgres **extended statistics** help the optimizer see that.
- **Physical layout:** a heap table keeps rows in arrival order (low-cardinality values scattered, random I/O per fetch); a clustered table keeps rows sorted by key (values grouped, sequential reads). InnoDB is always PK-clustered; in Postgres use `CLUSTER` or partitioning for the same effect.

```knowledge-check
{ "questions": [
    { "id": "ip45-notes-lowcard-q1", "type": "mcq", "prompt": "Why can an index on a low-cardinality `status` column be slower than a sequential scan?",
      "options": [
        {"id":"a","text":"The index lookup itself is slow"},
        {"id":"b","text":"Each of the many matching rows needs a random heap read, which costs more than scanning sequentially"},
        {"id":"c","text":"Indexes cannot be created on text columns"},
        {"id":"d","text":"The index is always stale"}],
      "correct": "b",
      "explanation": "The index page is cheap; the per-row heap fetches are the random I/O amplification." },
    { "id": "ip45-notes-lowcard-q2", "type": "mcq", "prompt": "Rows with the same low-cardinality value are scattered across the heap. What physical change reduces the I/O?",
      "options": [
        {"id":"a","text":"Cluster or partition the table so those values are grouped"},
        {"id":"b","text":"Add more indexes on the same column"},
        {"id":"c","text":"Switch to a hash index"},
        {"id":"d","text":"Nothing, layout does not matter"}],
      "correct": "a",
      "explanation": "Grouped values turn random fetches into sequential reads." }
] }
```

## The fixes, and how to validate them

1. **Partition instead of index.** If a low-cardinality column is the primary filter, partitioning prunes whole partitions rather than doing random row fetches. Rule: partition first, index second.
2. **Composite index, high-cardinality column first.** `(user_id, status)` is usually better than `(status, user_id)`. Put the low-cardinality column first only if every query uses it or it enables partition pruning.
3. **Covering index** to eliminate heap access: include every column the query needs. A low-cardinality covering index can beat a high-cardinality non-covering one.
4. **Partial index**: index only what matters and skip terminal states such as `completed` or `cancelled`.
5. **Bitmap index** only for read-heavy analytics (OLAP, star schemas). Never in OLTP: row updates become block-level locks and cause massive contention.

```sql
CREATE INDEX idx_pending ON orders (id) WHERE status = 'pending';
```

Measure, do not guess: `EXPLAIN (ANALYZE, BUFFERS)` and look for a high heap-fetch count (the index is causing random I/O), high rows-removed-by-filter (poor selectivity), and an index scan slower than a seq scan (drop the index). Re-analyze tables proactively and monitor plan stability.

| Situation | Solution |
|---|---|
| Column is your primary filter | Partition the table |
| Querying multiple columns | Composite index, high-cardinality first |
| Only one value is queried often | Partial index on that value |
| Heap access is the bottleneck | Covering index |
| Read-heavy analytics only | Bitmap index |

```knowledge-check
{ "questions": [
    { "id": "ip45-notes-lowcardfix-q1", "type": "mcq", "prompt": "Only `status = 'pending'` rows are queried often, and they are a small slice of a huge table. Best fix?",
      "options": [
        {"id":"a","text":"A partial index `WHERE status = 'pending'`"},
        {"id":"b","text":"A bitmap index in the OLTP database"},
        {"id":"c","text":"A full index on status including completed rows"},
        {"id":"d","text":"Drop all indexes"}],
      "correct": "a",
      "explanation": "It indexes only the queried slice and skips high-volume terminal states." },
    { "id": "ip45-notes-lowcardfix-q2", "type": "mcq", "prompt": "Which EXPLAIN signal says an index is hurting rather than helping?",
      "options": [
        {"id":"a","text":"The index scan is slower than a seq scan, or heap fetches are very high"},
        {"id":"b","text":"The plan uses an Index Cond"},
        {"id":"c","text":"The planner reports 0 rows removed by filter"},
        {"id":"d","text":"The query returns quickly"}],
      "correct": "a",
      "explanation": "Compare against a seq scan and watch heap fetches and rows removed by filter; if the index loses, drop it." }
] }
```

## Key takeaways

- Name the index types and their query shapes: B-tree (range), hash (equality), GIN (full-text/JSON), partial, composite, unique, clustered.
- Low cardinality hurts because of heap fetches and write contention, not the index lookup.
- Order: partition, then composite (high cardinality first), covering, partial; bitmap only for OLAP.
- Verify every claim with `EXPLAIN (ANALYZE, BUFFERS)`.
