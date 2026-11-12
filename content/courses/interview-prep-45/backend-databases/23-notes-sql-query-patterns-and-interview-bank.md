---
kind: lesson
id_key: interview-prep-45/note-sql-query-patterns-and-interview-bank
course: interview-prep-45
section: backend-databases
section_title: "Databases (PostgreSQL)"
section_position: 9
section_group: "Backend"
title: "Notes: SQL Query Patterns, Django Managers and the 100-Question Bank"
position: 23
estimated_minutes: 25
source:
    - 05-sql-databases.md
    - sql.md
---

Query-writing questions come up in nearly every backend round. The Query Optimization lesson covers WHERE vs HAVING, join types and anti-joins; this note adds the patterns it does not: finding duplicates, logical execution order, UNION vs UNION ALL, the NOT IN NULL trap, window functions, the Django Manager vs QuerySet answer, and a map of the 100-question data-engineering bank with study resources.

## Finding duplicates

```sql
-- single column
SELECT name, COUNT(*) FROM employees GROUP BY name HAVING COUNT(*) > 1;
-- multiple columns
SELECT name, dept, COUNT(*) FROM employees GROUP BY name, dept HAVING COUNT(*) > 1;
-- the rows themselves, with ROW_NUMBER (most asked)
SELECT * FROM (
    SELECT *, ROW_NUMBER() OVER (PARTITION BY name ORDER BY id) AS rn
    FROM employees
) t
WHERE rn > 1;
```

`rn = 1` is the original to keep, `rn > 1` are the duplicates. Say in the interview: `GROUP BY ... HAVING COUNT(*) > 1` for simple detection, `ROW_NUMBER()` when you must identify or delete specific duplicate rows. An `IN (subquery)` on the grouped names is a third form for fetching full rows:

```sql
SELECT * FROM employees WHERE name IN (SELECT name FROM employees GROUP BY name HAVING COUNT(*) > 1);
```

This returns every row of each duplicated name, originals included, so use it to inspect duplicates, not to delete them.

```knowledge-check
{ "questions": [
    { "id": "ip45-notes-dups-q1", "type": "mcq", "prompt": "You must delete every duplicate row but keep one per name. Which approach identifies the rows to delete?",
      "options": [
        {"id":"a","text":"GROUP BY name HAVING COUNT(*) > 1 returns the exact rows to delete"},
        {"id":"b","text":"ROW_NUMBER() OVER (PARTITION BY name ORDER BY id), then delete rows where rn > 1"},
        {"id":"c","text":"SELECT DISTINCT name"},
        {"id":"d","text":"UNION ALL the table with itself"}],
      "correct": "b",
      "explanation": "GROUP BY collapses rows so you cannot point at individual extras; ROW_NUMBER numbers each row inside its group so rn > 1 marks the removable ones." }
] }
```

## Logical execution order and UNION vs UNION ALL

SQL is written `SELECT ... FROM ... WHERE ...` but evaluated as `FROM -> WHERE -> GROUP BY -> HAVING -> SELECT -> ORDER BY`. That is why a `SELECT` alias cannot be used in `WHERE` (not yet defined) but can be used in `ORDER BY`. The same holds for `HAVING` in PostgreSQL and standard SQL; MySQL is a non-standard exception and allows aliases in `HAVING`, so do not rely on it for portable SQL, and why `WHERE` filters rows before grouping while `HAVING` filters groups after.

`UNION` deduplicates the combined result (an extra sort or hash pass, slower). `UNION ALL` keeps duplicates and is faster; prefer it when duplicates are impossible or acceptable. Both require the same column count and compatible types in every `SELECT`.

```knowledge-check
{ "questions": [
    { "id": "ip45-notes-order-q1", "type": "mcq", "prompt": "Why does `SELECT price * qty AS total FROM t WHERE total > 100` fail?",
      "options": [
        {"id":"a","text":"WHERE runs before SELECT, so the alias total does not exist yet"},
        {"id":"b","text":"Aliases are not allowed in SQL"},
        {"id":"c","text":"qty must be grouped first"},
        {"id":"d","text":"total is a reserved word"}],
      "correct": "a",
      "explanation": "The logical order evaluates WHERE before SELECT. ORDER BY runs after SELECT, so it can use the alias." },
    { "id": "ip45-notes-union-q1", "type": "mcq", "prompt": "Two tables never share rows and you only need all rows combined. Which is better and why?",
      "options": [
        {"id":"a","text":"UNION, because it is safer"},
        {"id":"b","text":"UNION ALL, because it skips the dedup sort or hash pass"},
        {"id":"c","text":"They are always identical in cost"},
        {"id":"d","text":"UNION ALL, because it removes duplicates faster"}],
      "correct": "b",
      "explanation": "Deduplication is pure overhead when duplicates cannot occur." }
] }
```

## NOT IN vs NOT EXISTS

`NOT IN` silently returns zero rows for the whole query if the subquery contains any `NULL`, because `x <> NULL` is unknown. `NOT EXISTS` is NULL-safe because it checks row by row through correlation. Prefer `NOT EXISTS` for exclusion queries.

```sql
-- customers who never ordered: NULL-safe
SELECT c.id FROM customers c
WHERE NOT EXISTS (SELECT 1 FROM orders o WHERE o.customer_id = c.id);
```

```knowledge-check
{ "questions": [
    { "id": "ip45-notes-notin-q1", "type": "mcq", "prompt": "`SELECT * FROM a WHERE id NOT IN (SELECT a_id FROM b)` returns no rows although some ids are absent from b. Likely cause?",
      "options": [
        {"id":"a","text":"b.a_id contains a NULL"},
        {"id":"b","text":"a has no primary key"},
        {"id":"c","text":"NOT IN needs an index"},
        {"id":"d","text":"The subquery must use DISTINCT"}],
      "correct": "a",
      "explanation": "Comparing to NULL is unknown, so no row passes. Rewrite with NOT EXISTS." }
] }
```

## Window functions

They operate across a set of rows without collapsing them, unlike `GROUP BY`, which returns one row per group.

- `ROW_NUMBER()`: unique sequence per partition, no ties.
- `RANK()`: ties share a rank and leave gaps (1, 2, 2, 4).
- `DENSE_RANK()`: ties share a rank, no gaps (1, 2, 2, 3).
- `LAG()` / `LEAD()`: read the previous/next row's value without a self-join.
- Aggregates with `OVER`: running totals.

```sql
-- Nth highest salary per department (N = 2): use DENSE_RANK so ties do not skip ranks
SELECT * FROM (
    SELECT e.*, DENSE_RANK() OVER (PARTITION BY dept ORDER BY salary DESC) AS rk
    FROM employees e
) t WHERE rk = 2;

-- running total
SELECT id, amount, SUM(amount) OVER (ORDER BY created_at) AS running_total FROM invoices;

-- change versus previous row
SELECT day, revenue, revenue - LAG(revenue) OVER (ORDER BY day) AS delta FROM daily_revenue;
```

```knowledge-check
{ "questions": [
    { "id": "ip45-notes-window-q1", "type": "mcq", "prompt": "Salaries are 100, 90, 90, 80. What does DENSE_RANK give for 80?",
      "options": [
        {"id":"a","text":"2"},
        {"id":"b","text":"3"},
        {"id":"c","text":"4"},
        {"id":"d","text":"1"}],
      "correct": "b",
      "explanation": "Ranks are 1, 2, 2, 3 with no gap after the tie. RANK would give 4." },
    { "id": "ip45-notes-window-q2", "type": "mcq", "prompt": "Which function reads the previous row's value without a self-join?",
      "options": [
        {"id":"a","text":"LEAD"},
        {"id":"b","text":"LAG"},
        {"id":"c","text":"NTILE"},
        {"id":"d","text":"COUNT"}],
      "correct": "b",
      "explanation": "LAG looks backward, LEAD forward." }
] }
```

## Django Manager vs QuerySet

Say first: a Manager is the interface that provides database query operations to a model; Django gives every model an `objects` manager. Custom managers move reusable query logic to the model level and keep views and serializers clean. This builds on the ORM and QuerySets lesson in the Django section.

```python
class ActiveUserManager(models.Manager):
    def get_queryset(self):
        return super().get_queryset().filter(is_active=True)

class User(models.Model):
    name = models.CharField(max_length=100)
    is_active = models.BooleanField(default=True)

    objects = models.Manager()          # default manager
    active_users = ActiveUserManager()  # custom manager
```

- Override `get_queryset()` to filter by default. A model can have several managers; the first declared is the default one.
- **Manager vs QuerySet:** the Manager is the entry point that gives you a QuerySet; the QuerySet is the lazy collection of results, and the Manager delegates to QuerySet methods internally.
- **Use in DRF:** in a ViewSet's `get_queryset()` return `User.active_users.all()`; the serializer then receives the filtered data.

```knowledge-check
{ "questions": [
    { "id": "ip45-notes-manager-q1", "type": "mcq", "prompt": "What is the relationship between a Manager and a QuerySet?",
      "options": [
        {"id":"a","text":"The Manager is the model-level entry point that returns QuerySets; the QuerySet is the actual collection of results"},
        {"id":"b","text":"They are two names for the same object"},
        {"id":"c","text":"A QuerySet creates Managers"},
        {"id":"d","text":"A Manager only exists inside serializers"}],
      "correct": "a",
      "explanation": "Managers are reached via Model.objects (or a custom name) and hand back QuerySets." },
    { "id": "ip45-notes-manager-q2", "type": "mcq", "prompt": "How do you make a custom manager return only active users by default?",
      "options": [
        {"id":"a","text":"Override get_queryset() and add .filter(is_active=True)"},
        {"id":"b","text":"Override __init__ on the model"},
        {"id":"c","text":"Add a database trigger"},
        {"id":"d","text":"Rename objects"}],
      "correct": "a",
      "explanation": "get_queryset is the hook every manager method builds on." }
] }
```

## The 100-question data-engineering bank and study resources

A map of the "Top 100 SQL Interview Questions (Data Engineering)" by category, so you can check coverage of your own preparation:

| Questions | Category | Examples |
|---|---|---|
| Q1-10 | Select basics | filtering, sorting, DISTINCT, LIMIT |
| Q11-20 | Joins | inner/left/full, self join, anti-join |
| Q21-30 | Aggregation | GROUP BY, HAVING, conditional aggregates |
| Q31-40 | Window functions | ranking, LAG/LEAD, running totals |
| Q41-50 | Subqueries and CTEs | correlated subqueries, recursive CTEs |
| Q51-60 | Data modeling | star vs snowflake, surrogate vs natural key, SCD types 1/2/3, fact vs dimension, OLTP vs OLAP |
| Q61-70 | Indexes and performance | index choice, EXPLAIN, partitioning |
| Q71-80 | Data cleaning | NULL handling, dedup, type casts |
| Q81-90 | Advanced / DE | materialized view, incremental loads and watermarking, idempotent ETL, UPSERT/MERGE, late-arriving data, optimistic vs pessimistic locking |
| Q91-100 | Real-world | active every month, top-3 per department, month-over-month growth, consecutive-day logins, median without `MEDIAN()`, 24-hour cancellations, cohort retention, never-sold products, data-quality checks, row-count reconciliation |

Closing thought: most developers stop at CRUD. Engineers who understand query optimization, transaction behavior, index strategy and isolation levels become performance problem solvers.

Study resources (beginner): SQL Tutorial - Full Database Course for Beginners (youtube.com/watch?v=HXV3zeQKqGY), Learn SQL Beginner to Advanced in Under 4 Hours (youtube.com/watch?v=OT1RErkfLNQ), Mosh SQL Full Course as an alternative (youtube.com/watch?v=7S_tz1z_5bA).

Performance: Database Indexing Explained with PostgreSQL (youtube.com/watch?v=-qNSXK7s7_w), When Indexes Are Useless, The Backend Engineering Show (youtube.com/watch?v=oebtXK16WuU), Postgres Explain Explained (youtube.com/watch?v=P7EUFtjeAmI).

Playlists: Database Engineering (ACID, concurrency, internals) at youtube.com/playlist?list=PLQnljOFTspQXjD0HOzN7P2tgzu7scWpl2; PostgreSQL Deep Series (practical + internals) at youtube.com/playlist?list=PLQnljOFTspQWGrOqslniFlRcwxyY94cjj.

Further reading: SQL Q&A on Internshala (trainings.internshala.com/blog/sql-query-interview-questions-and-answers/), SQL on GeeksforGeeks (geeksforgeeks.org/sql/sql-interview-questions/), SQL on InterviewBit (interviewbit.com/sql-interview-questions/), DBMS on GeeksforGeeks (geeksforgeeks.org/dbms/commonly-asked-dbms-interview-questions/), DBMS on InterviewBit (interviewbit.com/dbms-interview-questions/).

```knowledge-check
{ "questions": [
    { "id": "ip45-notes-bank-q1", "type": "mcq", "prompt": "An ETL job may be retried after a partial failure. Which property must the load have so reruns do not duplicate data?",
      "options": [
        {"id":"a","text":"Idempotency, typically via UPSERT/MERGE keyed on a natural or business key"},
        {"id":"b","text":"Using FLOAT columns"},
        {"id":"c","text":"Disabling constraints"},
        {"id":"d","text":"Always TRUNCATE the source"}],
      "correct": "a",
      "explanation": "An idempotent load produces the same final state however many times it runs." }
] }
```

## Topic checklist from the 100-question list

The same bank as a quick self-check, by topic. Tick each one you can explain and write from memory:

- **Select basics (Q1-10):** WHERE vs HAVING, execution order, DISTINCT vs GROUP BY, LIKE wildcards, IN/ANY/ALL, IS NULL, CASE WHEN, UNION vs UNION ALL, row limiting.
- **Joins (Q11-20):** INNER/LEFT/RIGHT/FULL OUTER, CROSS, SELF, multi-table joins, NULLs in join keys, NATURAL JOIN, anti-join/semi-join, join performance and indexes.
- **Aggregation (Q21-30):** COUNT(*) vs COUNT(1) vs COUNT(col), GROUP BY with NULLs, ROLLUP vs CUBE, GROUPING SETS, running totals, duplicate detection, percent-of-total, pivot via conditional aggregation, second-highest salary without LIMIT/OFFSET.
- **Window functions (Q31-40):** RANK/DENSE_RANK/ROW_NUMBER, PARTITION BY, window vs GROUP BY, moving average, LAG/LEAD, first/last per group, ROWS BETWEEN vs RANGE BETWEEN, cumulative revenue, gaps-and-islands, top-N per group.
- **Subqueries and CTEs (Q41-50):** correlated vs non-correlated, CTE vs subquery, recursive CTE hierarchies, EXISTS vs IN, multi-step CTEs, update/delete via subquery, derived tables.
- **Data modeling (Q51-60):** 1NF-3NF, denormalization, star vs snowflake, surrogate vs natural key, SCD types 1/2/3, fact vs dimension, many-to-many, referential integrity, OLTP vs OLAP, price-history schema.
- **Indexes and performance (Q61-70):** clustered vs non-clustered, composite column order, execution plans, full scans, covering indexes, write cost of indexes, slow-query diagnosis, partitioning.
- **Data cleaning (Q71-80):** dedup, COALESCE/NULLIF, CAST, string functions, date parsing, inconsistent formatting, JSON flattening, string split to rows, keep-latest dedup, categorical standardization.
- **Advanced / DE (Q81-90):** view vs materialized view, incremental loads and watermarking, ETL idempotency, UPSERT/MERGE, batch vs streaming, late-arriving data, ACID, optimistic vs pessimistic locking, integrity checks, parameterization vs SQL injection.
- **Real-world (Q91-100):** active every month, top-3 per department, MoM growth, consecutive-day logins, median without MEDIAN(), 24-hour cancellations, cohort retention, never-sold products, data-quality checks, source/target row-count reconciliation.

```knowledge-check
{ "questions": [
    { "id": "ip45-notes-checklist-q1", "type": "mcq", "prompt": "Which window frame clause treats rows with equal ORDER BY values as peers and includes all of them, instead of counting physical rows?",
      "options": [
        {"id":"a","text":"ROWS BETWEEN"},
        {"id":"b","text":"RANGE BETWEEN"},
        {"id":"c","text":"GROUPING SETS"},
        {"id":"d","text":"PARTITION BY"}],
      "correct": "b",
      "explanation": "RANGE works on value ranges so peer rows share a frame; ROWS counts physical rows from the current one." },
    { "id": "ip45-notes-checklist-q2", "type": "mcq", "prompt": "Which grouping feature returns subtotals for every combination of the listed columns?",
      "options": [
        {"id":"a","text":"ROLLUP"},
        {"id":"b","text":"CUBE"},
        {"id":"c","text":"DISTINCT"},
        {"id":"d","text":"NATURAL JOIN"}],
      "correct": "b",
      "explanation": "CUBE produces all combinations; ROLLUP only the hierarchical prefixes; GROUPING SETS lets you list the exact sets." }
] }
```

## Key takeaways

- Duplicates: GROUP BY/HAVING to detect, ROW_NUMBER with rn > 1 to target rows.
- Evaluation order is FROM, WHERE, GROUP BY, HAVING, SELECT, ORDER BY; aliases only work from ORDER BY onward (MySQL also allows them in HAVING).
- UNION ALL unless you need dedup; NOT EXISTS over NOT IN when NULLs are possible.
- RANK leaves gaps, DENSE_RANK does not, ROW_NUMBER never ties; LAG/LEAD replace self-joins.
- A Manager gives QuerySets; override `get_queryset()` for default filters.
