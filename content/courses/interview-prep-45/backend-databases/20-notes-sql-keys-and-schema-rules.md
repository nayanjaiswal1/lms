---
kind: lesson
id_key: interview-prep-45/note-sql-keys-and-schema-rules
course: interview-prep-45
section: backend-databases
section_title: "Databases (PostgreSQL)"
section_position: 9
section_group: "Backend"
title: "Notes: Keys, Foreign Key Rules, Schema Basics and Normal Forms Beyond 3NF"
position: 20
estimated_minutes: 20
source:
    - 05-sql-databases.md
    - sql-system-design-linux.md
---

The schema questions interviewers open with: which key is which, what happens when a parent row is deleted, which type holds money, and how far normalization goes. This builds on the 1NF-3NF and denormalization material in the database-design lesson of the LLD section; this note adds the key vocabulary, BCNF/4NF/5NF, and the schema-level rules that lesson does not list.

## Types of keys

- **Primary key**: unique and NOT NULL, one per table, automatically indexed. Should be set on insert and generally never changed afterwards.
- **Unique key**: unique, NULL allowed (and multiple NULLs are allowed), many per table.
- **Foreign key**: references a parent's primary or unique key and enforces referential integrity. It can only hold a value that exists in the referenced key (or NULL), it may have a different name from the key it references, and it is **not** required to be unique (usually it is not). The referenced table is the master/primary table, the referencing table the foreign table.
- **Composite (compound) key**: uniqueness on the combination of columns, not on each column alone.
- **Super key**: any column set that guarantees uniqueness, even with unnecessary extra columns (not minimal). A table with n attributes has at most `2^n - 1` super keys.
- **Candidate key**: a minimal super key (no redundant attribute), cannot contain NULLs. One candidate key is chosen as the primary key; the rest become **alternate keys**.

Memory hook: the primary key is an Aadhaar card (one, mandatory, never shared); a unique key is an optional nickname field (no duplicates if present).

```knowledge-check
{ "questions": [
    { "id": "ip45-notes-keys-q1", "type": "mcq", "prompt": "Which statement about a foreign key is true?",
      "options": [
        {"id":"a","text":"It must be unique and NOT NULL, like a primary key"},
        {"id":"b","text":"It can hold only values present in the referenced key, or NULL, and it is not required to be unique"},
        {"id":"c","text":"It must have exactly the same column name as the key it references"},
        {"id":"d","text":"A table can have only one foreign key"}],
      "correct": "b",
      "explanation": "A foreign key points at a parent's key, so its values must exist there (or be NULL). Many child rows share one parent, so it is normally not unique, and its name can differ." },
    { "id": "ip45-notes-keys-q2", "type": "mcq", "prompt": "What is the difference between a super key and a candidate key?",
      "options": [
        {"id":"a","text":"A candidate key is a minimal super key with no redundant attribute"},
        {"id":"b","text":"A super key can never contain more than one column"},
        {"id":"c","text":"A candidate key may contain NULLs, a super key may not"},
        {"id":"d","text":"They are the same thing"}],
      "correct": "a",
      "explanation": "Any uniqueness-guaranteeing set is a super key; remove every redundant attribute and what is left is a candidate key. One becomes the primary key, the rest are alternate keys." }
] }
```

## ON DELETE behavior for foreign keys

What happens to child rows when the parent row is deleted:

- **NO ACTION** (the default in PostgreSQL and the SQL standard): blocks the delete while children exist; the check can be deferred to the end of the statement or transaction (`DEFERRABLE`). **RESTRICT** blocks the same way but immediately and cannot be deferred.
- **CASCADE**: deletes the children too.
- **SET NULL**: nulls the child's foreign-key column.

Memory hook: a landlord (parent row) cannot leave while tenants (child rows) live there, unless you say demolish (`CASCADE`) or blank the field (`SET NULL`).

```sql
CREATE TABLE orders (
    id          BIGINT PRIMARY KEY,
    customer_id BIGINT REFERENCES customers(id) ON DELETE RESTRICT
);
CREATE TABLE order_items (
    id       BIGINT PRIMARY KEY,
    order_id BIGINT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    coupon_id BIGINT REFERENCES coupons(id) ON DELETE SET NULL
);
```

```knowledge-check
{ "questions": [
    { "id": "ip45-notes-ondelete-q1", "type": "mcq", "prompt": "A customer row is deleted and the foreign key has no ON DELETE clause. Orders for that customer still exist. What happens?",
      "options": [
        {"id":"a","text":"The delete is blocked (NO ACTION is the default)"},
        {"id":"b","text":"The orders are deleted too"},
        {"id":"c","text":"The orders' customer_id is set to NULL"},
        {"id":"d","text":"The delete succeeds and the orders keep a dangling id"}],
      "correct": "a",
      "explanation": "Without an explicit action the default is NO ACTION, which rejects the delete while children exist (RESTRICT does the same, immediately and non-deferrably). CASCADE and SET NULL must be asked for." }
] }
```

## DELETE vs TRUNCATE vs DROP, and data types worth knowing

| | Scope | Rollback | Structure |
|---|---|---|---|
| `DELETE` | Rows (optionally filtered) | Yes | Stays |
| `TRUNCATE` | All rows | No (in MySQL; PostgreSQL does allow it inside a transaction because DDL is transactional) | Stays |
| `DROP` | Everything | MySQL/Oracle: No (implicit commit). PostgreSQL: Yes, DDL is transactional | Gone |

Data types interviewers probe:

- **DECIMAL** is exact, **FLOAT** is approximate with rounding errors: always DECIMAL (or integer minor units) for money.
- **VARCHAR** is variable-length and the default choice. **CHAR** is fixed-length: only for genuinely constant-length data such as country codes; it avoids a length prefix but wastes space when padded.
- **TIMESTAMPTZ** (Postgres) normalizes to UTC and is right for multi-region systems; plain `TIMESTAMP` has no timezone awareness.
- **JSONB** (Postgres) is binary-encoded and indexable, good for flexible per-row config; plain `JSON` is stored as text.

```sql
ALTER TABLE buyers ADD COLUMN config JSONB DEFAULT '{}';
SELECT id FROM buyers WHERE config ? 'amountTolerance';  -- key-existence filter
```

```knowledge-check
{ "questions": [
    { "id": "ip45-notes-types-q1", "type": "mcq", "prompt": "Which type should store invoice amounts, and why?",
      "options": [
        {"id":"a","text":"FLOAT, because it is faster"},
        {"id":"b","text":"DECIMAL, because it is exact and FLOAT has rounding errors"},
        {"id":"c","text":"CHAR, because amounts have a fixed length"},
        {"id":"d","text":"JSONB, because it is flexible"}],
      "correct": "b",
      "explanation": "Money must not drift by rounding, so use an exact type." },
    { "id": "ip45-notes-types-q2", "type": "mcq", "prompt": "Which statement removes only some rows (filtered by a condition), keeps the table structure, and can be rolled back?",
      "options": [
        {"id":"a","text":"DROP"},
        {"id":"b","text":"TRUNCATE"},
        {"id":"c","text":"DELETE with a WHERE clause"},
        {"id":"d","text":"ALTER"}],
      "correct": "c",
      "explanation": "DELETE works on a filtered subset of rows and is rollback-able; TRUNCATE removes all rows and DROP removes the table itself." }
] }
```

## Normal forms beyond 3NF: BCNF, 4NF, 5NF

Recap of what each form removes: 1NF non-atomic values and repeating groups, 2NF partial dependencies (only matters with a composite key), 3NF transitive dependencies (`EmployeeID -> DeptID -> DeptName`: move `DeptName` to a `Department` table). Beyond that:

- **BCNF** is a stricter 3NF: for every functional dependency `X -> Y`, X must be a super key. 3NF allows some exceptions; BCNF does not.
- **4NF**: BCNF plus no multi-valued dependencies. One employee with several skills AND several hobbies in one table forces every skill-hobby combination; split into separate skills and hobbies tables.
- **5NF**: 4NF plus no join dependency (the table cannot be reconstructed by joining smaller tables except via candidate keys). Rarely needed in practice.

Interview tip: most real-world databases are normalized to **3NF or BCNF**; going further costs performance through excess joins. Denormalization (see the LLD database-design lesson) is the deliberate step back, for read-heavy workloads, pre-computed aggregates such as `order_total`, and sharded stores where cross-node joins are unsupported or costly. The trade: faster reads and simpler queries versus slower writes, redundancy, and inconsistency risk.

```knowledge-check
{ "questions": [
    { "id": "ip45-notes-nf-q1", "type": "mcq", "prompt": "An employee has several skills and several hobbies, all stored in one table so every skill pairs with every hobby. Which normal form does this violate and what is the fix?",
      "options": [
        {"id":"a","text":"2NF; add a composite key"},
        {"id":"b","text":"4NF; split into separate skills and hobbies tables"},
        {"id":"c","text":"1NF; store skills as comma-separated text"},
        {"id":"d","text":"5NF; add an index"}],
      "correct": "b",
      "explanation": "Two independent multi-valued facts about the same key is a multi-valued dependency, which 4NF removes by separating them." }
] }
```

## Table cloning, temp tables, views and SQL injection basics

Quick-recall fundamentals that show up in screening rounds (the SQL Mastery course teaches querying itself in depth):

- **Simple clone** copies data but not indexes or keys: `CREATE TABLE t SELECT * FROM original;` (MySQL form; Postgres uses `CREATE TABLE t AS SELECT ...`).
- **Shallow clone** copies only the structure: `CREATE TABLE t LIKE original;`
- **Deep clone** copies structure and data: `CREATE TABLE t LIKE o; INSERT INTO t SELECT * FROM o;`
- **Temporary table**: exists for the session only (`CREATE TEMPORARY TABLE ...`; the `#name` form is SQL Server).
- **View**: a virtual table over a stored query; `CREATE VIEW v AS SELECT * FROM employee WHERE name LIKE 'a%';`
- **Correlated subquery**: references the outer row, e.g. `WHERE EXISTS (SELECT 1 FROM population p WHERE p.state = s.state)`.
- `LIKE`: `%` is zero or more characters, `_` exactly one.
- Relationships: one-to-one (user to profile), one-to-many (post to comments), many-to-many (needs a junction table).
- **SQL injection** concept: unsanitized input such as `password = '' OR '1'='1'` turns the WHERE into an always-true condition and bypasses the check. The fix is parameterized queries, never string concatenation.

```sql
CREATE TABLE employee_copy (LIKE employee INCLUDING ALL);       -- Postgres shallow clone
INSERT INTO employee_copy SELECT * FROM employee;               -- deep clone, step 2
```

```knowledge-check
{ "questions": [
    { "id": "ip45-notes-basics-q1", "type": "mcq", "prompt": "What makes `WHERE user_id = 1 AND password = '' OR '1'='1'` dangerous?",
      "options": [
        {"id":"a","text":"OR '1'='1' is always true, so unsanitized input can bypass the password check"},
        {"id":"b","text":"It is a syntax error"},
        {"id":"c","text":"It locks the table"},
        {"id":"d","text":"It drops the users table"}],
      "correct": "a",
      "explanation": "Concatenated input injects a tautology. Parameterized queries keep input as data, never as SQL." },
    { "id": "ip45-notes-basics-q2", "type": "mcq", "prompt": "Which clone copies the table structure only, with no rows?",
      "options": [
        {"id":"a","text":"Simple clone"},
        {"id":"b","text":"Shallow clone (CREATE TABLE ... LIKE)"},
        {"id":"c","text":"Deep clone"},
        {"id":"d","text":"A view"}],
      "correct": "b",
      "explanation": "LIKE copies the definition; the deep clone then adds INSERT ... SELECT to copy data." }
] }
```

## Key takeaways

- Know super, candidate, primary, alternate, unique, foreign and composite keys and which allow NULL.
- Foreign keys default to NO ACTION (RESTRICT is the immediate, non-deferrable variant); CASCADE and SET NULL are explicit choices.
- DECIMAL for money, TIMESTAMPTZ for multi-region time, JSONB for indexable flexible config.
- Practical schemas stop at 3NF/BCNF; 4NF and 5NF are rarely needed.
