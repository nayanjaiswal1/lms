---
kind: lesson
id_key: interview-prep-45/note-deadlocks-and-postgres-vs-mysql
course: interview-prep-45
section: backend-databases
section_title: "Databases (PostgreSQL)"
section_position: 9
section_group: "Backend"
title: "Notes: Deadlocks in Depth, and PostgreSQL vs MySQL"
position: 22
estimated_minutes: 20
source:
    - 05-sql-databases.md
---

The Transactions lesson shows deadlock prevention by sorting lock order in a bank transfer and covers ACID and isolation levels. This note adds the generic deadlock answer (causes, the full avoidance list, how the database resolves one) and the PostgreSQL vs MySQL comparison interviewers ask when your project used Postgres.

## Deadlocks: why they happen and how to avoid them

A deadlock is a circular wait: transaction A locks row 1 and waits for row 2, B locks row 2 and waits for row 1, and neither can proceed.

| Cause | Explanation |
|---|---|
| Inconsistent lock order | T1 locks A then B, T2 locks B then A |
| Long-running transactions | Locks held too long |
| Too many rows locked | Unnecessarily broad locks |
| Missing indexes | A full scan locks more rows |
| High concurrency | Many transactions competing for the same data |

How to avoid:

1. Acquire locks in the same order in every transaction.
2. Keep transactions short; no user input or API calls mid-transaction.
3. Index your `WHERE` columns so fewer rows are locked.
4. Lower the isolation level where safe (`READ COMMITTED` instead of `SERIALIZABLE`).
5. Use `SELECT ... FOR UPDATE` carefully: lock only rows you intend to update.
6. Implement retry on the deadlock error code; some deadlocks are unavoidable.
7. Never hold a DB lock across a call to another service.

How databases resolve one: a deadlock detector periodically checks the wait graph for cycles, picks a **victim**, rolls it back, and lets the other proceed.

One-liner: "A deadlock is a circular wait between transactions. I avoid it with consistent lock ordering, short transactions, proper indexes and retry logic."

```knowledge-check
{ "questions": [
    { "id": "ip45-notes-deadlock-q1", "type": "mcq", "prompt": "Why does a missing index make deadlocks more likely?",
      "options": [
        {"id":"a","text":"A full scan locks more rows, widening the window for circular waits"},
        {"id":"b","text":"Missing indexes disable the deadlock detector"},
        {"id":"c","text":"It forces SERIALIZABLE isolation"},
        {"id":"d","text":"It makes locks permanent"}],
      "correct": "a",
      "explanation": "More rows locked means more chances that two transactions each hold something the other needs." },
    { "id": "ip45-notes-deadlock-q2", "type": "mcq", "prompt": "The database's deadlock detector finds a cycle in the wait graph. What does it do?",
      "options": [
        {"id":"a","text":"Kills and rolls back one victim transaction so the other can proceed"},
        {"id":"b","text":"Waits forever"},
        {"id":"c","text":"Commits both transactions"},
        {"id":"d","text":"Restarts the server"}],
      "correct": "a",
      "explanation": "That is why application code must be ready to retry the victim transaction." }
] }
```

## PostgreSQL vs MySQL: engine, SQL features and indexing

| | PostgreSQL | MySQL |
|---|---|---|
| Type | Object-relational (ORDBMS) | Relational (RDBMS) |
| License / owner | PostgreSQL License, Global Dev Group | GPL v2 + Oracle commercial; forks MariaDB, Percona |
| DDL in transactions | Transactional: you can `ROLLBACK` a `CREATE TABLE` | DDL auto-commits |
| CTEs | Yes, incl. recursive and writable | Yes (8.0+) |
| Window functions, lateral joins | Yes | Yes (8.0+) |
| FULL OUTER JOIN | Yes | Emulated only |
| `RETURNING` | Yes | No |
| JSON | `JSONB` binary, indexed, operator-rich; arrays, hstore, ranges, domains | `JSON` + generated columns, no JSONB |
| Index types | B-tree, Hash, GIN/GiST (full-text, JSON, geo), BRIN (huge append-only), partial, expression | B-tree (InnoDB has no user-creatable hash index; Hash exists only in MEMORY/NDB, and InnoDB keeps an internal adaptive hash index), functional/expression (8.0.13+); no GIN/GiST/BRIN or partial |
| Storage engines | Single heap engine (pluggable table access methods) | Pluggable: InnoDB (default, ACID), MyISAM (legacy, no transactions), Memory, CSV, Archive |

Both are fully ACID via MVCC and both support replication and are production-proven. Postgres keeps old row versions in the heap, so it needs `VACUUM`/autovacuum; MySQL keeps them in a separate undo log (no VACUUM, but the undo log can bloat on long transactions).

```knowledge-check
{ "questions": [
    { "id": "ip45-notes-pgmysql-q1", "type": "mcq", "prompt": "How does MVCC cleanup differ between PostgreSQL and MySQL InnoDB?",
      "options": [
        {"id":"a","text":"Postgres leaves old row versions in the heap and needs VACUUM; MySQL stores them in an undo log"},
        {"id":"b","text":"Neither uses MVCC"},
        {"id":"c","text":"MySQL needs VACUUM, Postgres does not"},
        {"id":"d","text":"Both delete old versions instantly"}],
      "correct": "a",
      "explanation": "That is the core operational difference: autovacuum tuning in Postgres versus undo-log bloat from long transactions in MySQL." },
    { "id": "ip45-notes-pgmysql-q2", "type": "mcq", "prompt": "Which is true about DDL?",
      "options": [
        {"id":"a","text":"In MySQL you can roll back a CREATE TABLE"},
        {"id":"b","text":"In PostgreSQL DDL is transactional, so a CREATE TABLE can be rolled back"},
        {"id":"c","text":"Neither database supports DDL inside a transaction"},
        {"id":"d","text":"PostgreSQL auto-commits every DDL"}],
      "correct": "b",
      "explanation": "MySQL DDL auto-commits; Postgres lets schema changes participate in the transaction." }
] }
```

## Performance, replication and choosing between them

- **Performance:** simple reads and high concurrency favour MySQL (lower overhead); complex queries and analytics favour PostgreSQL (better planner, parallel query); write-heavy OLTP is roughly equal; partitioning favours Postgres (declarative, more strategies).
- **Replication and HA:** Postgres has physical streaming, built-in row-level logical, and synchronous replication, with tools Patroni, pgBouncer, Repmgr. MySQL has binlog replication, row/statement/mixed logical replication and semi-sync, with Group Replication, Orchestrator, Vitess.
- **Extensions:** Postgres has pgvector (AI embeddings), PostGIS (geospatial), TimescaleDB (time series), Citus (distributed), pg_partman. MySQL has fewer native extensions and leans on application-layer solutions.
- **Choose PostgreSQL** for complex queries/analytics/reporting, JSONB, geospatial, vectors, strong SQL compliance, transactional DDL. **Choose MySQL** for simple CRUD at massive scale (WordPress/Shopify-style), a LAMP/LEMP stack, wide hosting support and lowest operational cost, or a team already experienced with it.

```text
Postgres  ->  power, compliance, extensibility, JSON, geo, AI
MySQL     ->  speed on simple ops, ecosystem, wide support, ease
Both      ->  ACID, MVCC, replication, open-source, production-proven
```

```knowledge-check
{ "questions": [
    { "id": "ip45-notes-pgchoose-q1", "type": "mcq", "prompt": "A product needs embedding search, geospatial queries and heavy JSON documents in one relational store. Which fits best and why?",
      "options": [
        {"id":"a","text":"PostgreSQL, with pgvector, PostGIS and JSONB"},
        {"id":"b","text":"MySQL, because it has more extensions"},
        {"id":"c","text":"MyISAM, because it is fastest"},
        {"id":"d","text":"Neither can do this"}],
      "correct": "a",
      "explanation": "These are exactly the Postgres extension and data-type strengths." }
] }
```

## Key takeaways

- Deadlock = circular wait; prevent with lock order, short transactions, indexes and retries; the DB kills one victim.
- Postgres: transactional DDL, RETURNING, JSONB, GIN/BRIN/partial indexes, VACUUM. MySQL: InnoDB undo log, simple-read speed, wide hosting.
- Answer "which database" by workload, not preference.
