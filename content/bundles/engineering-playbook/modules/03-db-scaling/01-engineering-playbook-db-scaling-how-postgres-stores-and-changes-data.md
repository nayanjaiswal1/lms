---
kind: lesson
stable_key: engineering-playbook/db-scaling/how-postgres-stores-and-changes-data
course: engineering-playbook
section: db-scaling
section_title: Database Scaling (Postgres)
section_position: 3
title: 'DB Scaling 1: How Postgres Stores and Changes Data'
position: 1
estimated_minutes: 20
source:
  - knowledge/System Design/DB Scaling/01 - How Postgres Stores and Changes Data.md
---


# 01 · How Postgres Stores and Changes Data

> **Where we are:** ShopKart just launched on one Postgres server. Before we can scale anything, we need a mental picture of what Postgres actually does when you INSERT or UPDATE a row. Almost every scaling problem later in this course — bloat, replication, backups, slow updates — comes straight out of the ideas in this module.

---

## Part A — Where the data lives

### Tables are files of pages
When you create a table, Postgres creates a file on disk. That file is divided into fixed-size blocks of **8 KB** called **pages**. Rows (Postgres calls them **tuples**) are packed into pages, in no particular order. This unordered pile of pages is called the **heap**.

```
orders table file
┌──────────┬──────────┬──────────┬──────────┐
│ page 0   │ page 1   │ page 2   │ page 3   │ ...
│ row,row, │ row,row, │ row,row, │ row,...  │
└──────────┴──────────┴──────────┴──────────┘
```

Postgres never reads a single row from disk — it always reads a whole page. Recently used pages are kept in memory, in an area called **shared_buffers** (Postgres's own cache). The operating system also caches file data in RAM (the **page cache**). So a "read" is fast if the page is already in memory, and slow if Postgres must go to disk.

Keep this picture in mind: **the database is pages; performance is mostly about how many pages you touch, and whether they're in memory.**

---

## Part B — How Postgres survives a crash: the WAL

### The problem
Imagine you update 50 rows spread across 50 different pages. Writing 50 random pages to disk on every commit would be slow. But if Postgres only changes the pages in memory and the power goes off, your committed data is gone.

### The idea: write a diary first
Postgres keeps an append-only diary called the **Write-Ahead Log (WAL)**. Before any change is considered committed, a small record describing it ("in page 17 of orders, set status to 'paid'") is appended to the WAL and flushed to disk. Appending to the end of one file is much faster than writing 50 scattered pages.

The data pages themselves are changed only in memory ("dirty pages") and written to disk later, in the background.

```
COMMIT ──▶ append record to WAL ──▶ fsync WAL ──▶ "OK" to the client
                     (pages updated in memory, written to disk later)
```

If the server crashes, on restart Postgres reads the WAL and **replays** the changes onto the data pages. Nothing committed is lost. That's the "D" (durability) in ACID.

### Checkpoints
The WAL can't grow forever. Every few minutes Postgres runs a **checkpoint**: it writes all dirty pages to the data files. After that, older WAL isn't needed for crash recovery and can be recycled.
- Checkpoints too frequent → bursts of disk writes, plus extra WAL (the first change to a page after a checkpoint logs the whole 8 KB page, a "full-page write").
- Checkpoints too rare → crash recovery takes longer (more WAL to replay).
Settings: `checkpoint_timeout`, `max_wal_size`, `checkpoint_completion_target`.

### Why WAL matters for the rest of the course
Remember this sentence: **the WAL is a complete, ordered record of every change.** Later we'll reuse it for:
- **Replication** — ship the WAL to another server and replay it there (module 08).
- **Backups and point-in-time recovery** — save all the WAL and replay it up to any moment (module 10).
- **Change Data Capture** — decode the WAL into events for Kafka (module 14).

---

## Part C — How Postgres lets readers and writers work at the same time: MVCC

### The problem
User A is running a long report that reads all orders. At the same moment, User B updates an order. Should A's report see the old value or the new one? Should B have to wait until A finishes?

Old databases solved this with locks: readers block writers, writers block readers. That's slow under load.

### The idea: never overwrite, keep versions
Postgres uses **MVCC — Multi-Version Concurrency Control**. When you UPDATE a row, Postgres **does not change it in place**. It:
1. writes a **new version** of the row (a new tuple), and
2. marks the old version as "dead from transaction X onward".

Each tuple carries two hidden fields:
- `xmin` — the transaction that created this version.
- `xmax` — the transaction that deleted or replaced it (empty if still current).

Every transaction gets a **snapshot**: a note saying "these transactions had committed when I started". When reading, Postgres shows each transaction only the versions that were valid in its snapshot.

```
UPDATE orders SET status='paid' WHERE id=7;    (by transaction 105)

before:  [id=7 status=new  xmin=100 xmax=   ]
after:   [id=7 status=new  xmin=100 xmax=105]  ← old version, still there
         [id=7 status=paid xmin=105 xmax=   ]  ← new version
```

A's report (snapshot taken before 105) still sees `status=new`. B's update didn't wait for A. **Readers don't block writers, writers don't block readers.** Two writers on the same row still have to take turns (module 03).

A DELETE works the same way — it just sets `xmax`; the row stays physically there.

### The cost: dead tuples
Every UPDATE and DELETE leaves an old version behind. Once no running transaction could possibly need it anymore, it's a **dead tuple** — wasted space. On a busy table, millions of dead tuples pile up.

---

## Part D — Cleaning up: VACUUM

### What VACUUM does
**VACUUM** scans a table and:
1. marks dead tuples' space as **reusable** for future rows,
2. updates the **visibility map** (which pages contain only visible-to-all rows — this enables index-only scans, module 04),
3. **freezes** very old rows (Part F).

**Autovacuum** runs VACUUM automatically when a table has accumulated enough dead rows.

Plain VACUUM does **not** shrink the file — it only makes space reusable inside it. Giving space back to the OS needs `VACUUM FULL` (locks the whole table — bad in production) or the online tool **pg_repack**.

### Bloat: when cleanup falls behind
**Bloat** means a table or index is much bigger than the live data in it. It makes everything slower: more pages to scan, worse cache use. It happens when dead tuples are created faster than VACUUM removes them. Two common reasons:

1. **Autovacuum is too lazy for big tables.** By default it triggers when ~20% of a table is dead. On a 1-billion-row table, that's 200 million dead rows before it even starts. Fix: per-table setting like `autovacuum_vacuum_scale_factor = 0.01`, and let it work faster (`autovacuum_vacuum_cost_limit`).
2. **Something is holding an old snapshot.** VACUUM can only remove a dead version if **no** transaction might still need it. One transaction left open for 3 hours (a forgotten `BEGIN` in a script, an "idle in transaction" app connection, a stuck replication slot, a long report on a replica with `hot_standby_feedback`) stops VACUUM from cleaning anything newer than 3 hours, across the whole database.

This is why "keep transactions short" is a rule you'll see in almost every module.

---

## Part E — Making updates cheaper: HOT updates and fillfactor

### The problem
Indexes (module 04) point to the **physical location** of a tuple. Since an UPDATE creates a new tuple in a new location, every index on the table needs a new entry too — even indexes on columns you didn't change. A table with 6 indexes does 7 writes for one UPDATE. This is **write amplification**.

### The idea: HOT (Heap-Only Tuple) updates
If:
1. the UPDATE **doesn't change any indexed column**, and
2. there's **free space on the same page** for the new version,

then Postgres puts the new version on the same page and links the old one to it. Indexes keep pointing to the old slot and follow the link. **No index writes at all.** And these dead versions can be cleaned up cheaply without a full VACUUM.

To make room on pages, you can lower **fillfactor**, so pages are only filled to, say, 80% on insert:
```sql
ALTER TABLE accounts SET (fillfactor = 80);
```
Practical lessons:
- Use a lower fillfactor on tables that are updated a lot.
- Don't index columns that change constantly (like `last_seen_at`) unless you really query by them — it kills HOT updates.
- Check how many updates are HOT: compare `n_tup_hot_upd` with `n_tup_upd` in `pg_stat_user_tables`.

### Compare: why MySQL behaves differently
MySQL's InnoDB updates rows **in place** and keeps old versions in a separate **undo log** that gets purged automatically. Its secondary indexes point to the primary key, not a physical location. So InnoDB has much less table bloat from updates. The flip side: long transactions make its undo log grow. This contrast is a favourite interview question.

---

## Part F — The time bomb: transaction ID wraparound

Transaction IDs (`xmin`/`xmax`) are 32-bit numbers — about 4 billion values — and they're compared in a circle: roughly 2 billion are "in the past" and 2 billion "in the future". After ~2 billion more transactions, a very old row's `xmin` would suddenly look like it's in the *future*, meaning the row would become invisible — data would appear to vanish.

To prevent that, VACUUM **freezes** old rows: it marks them as "visible to everyone forever", so their transaction ID no longer matters.

If freezing falls behind (because autovacuum is blocked by the same things that cause bloat), Postgres protects your data in the only safe way: as it approaches the limit, it **stops accepting writes**. That's a full outage until a VACUUM finishes, which can take hours on a huge table.

Monitor it:
```sql
SELECT datname, age(datfrozenxid) FROM pg_database ORDER BY 2 DESC;
```
Alert long before it reaches ~1 billion.

---

## Part G — Another way to build a storage engine: LSM-trees

Postgres (and MySQL) store data in **B-tree**-style structures with pages changed in place-ish. Write-heavy databases like **Cassandra, ScyllaDB, RocksDB** use a different design: the **LSM-tree (Log-Structured Merge tree)**.

How an LSM-tree writes:
1. Append the change to a commit log (sequential, fast) and put it in an in-memory sorted table (**memtable**).
2. When the memtable is full, write it to disk as an immutable sorted file (**SSTable**).
3. In the background, **compaction** merges SSTables and throws away old versions.

How it reads: check the memtable, then the SSTables from newest to oldest. **Bloom filters** let it skip files that definitely don't contain the key.

| | B-tree (Postgres) | LSM-tree (Cassandra) |
|---|---|---|
| Writes | Random page writes — slower | Sequential appends — very fast |
| Reads | One path down the tree — fast, predictable | May check several files — slower, varies |
| Best for | Read-heavy, transactional, range queries | Huge write volume, append-mostly data |

That's why "write-heavy → consider an LSM store" shows up in module 02's SQL vs NoSQL discussion.

---

## Part H — Memory settings you should know
Now that you know the moving parts, the main settings make sense:
- **shared_buffers** — Postgres's page cache. Start around 25% of RAM; the OS page cache uses much of the rest.
- **effective_cache_size** — tells the planner roughly how much RAM is caching data (≈ 50–75% of RAM). It allocates nothing; it just affects plan choices.
- **work_mem** — memory for **each** sort or hash step in a query. A complex query can use several, and many connections run at once, so raising it globally can run you out of RAM. Raise it per session for heavy reports instead.
- **maintenance_work_mem** — memory for VACUUM and CREATE INDEX; can be large (1–2 GB).
- **WAL/checkpoint settings** — `max_wal_size`, `checkpoint_timeout` (e.g. 15 min), `checkpoint_completion_target = 0.9` to spread writes out.
- On SSDs: `random_page_cost = 1.1` (the default of 4 assumes spinning disks and makes the planner avoid indexes).

---

## Recap in plain words
- Tables are 8 KB pages; speed depends on how many pages you touch and whether they're in RAM.
- Every change goes to the WAL first; the WAL makes crashes safe and later powers replication, backups and CDC.
- Updates never overwrite: they create new row versions (MVCC), so readers and writers don't block each other.
- Old versions become dead tuples; VACUUM cleans them. If it falls behind, you get bloat — usually because of long-open transactions.
- HOT updates avoid index writes when you don't touch indexed columns and there's page space (fillfactor).
- VACUUM must also freeze old rows, or transaction ID wraparound will stop all writes.
- LSM-trees trade read speed for very fast writes.

**Next:** MVCC gives each transaction a snapshot. But what exactly does a transaction see when other users change data at the same time? → **2. Transactions and Isolation**

---

## Interview questions
> [!question]- What is VACUUM, and why does bloat happen?
> MVCC leaves old row versions behind; VACUUM makes their space reusable, updates the visibility map and freezes old rows. Bloat happens when dead tuples pile up faster than cleanup — lazy autovacuum on big tables, or long-open transactions / stale replication slots blocking cleanup. (Parts C–D)

> [!question]- Why do updates in Postgres create bloat when updates in MySQL (InnoDB) mostly don't?
> Postgres writes a new tuple in the heap for every update and every index points to the physical tuple. InnoDB updates in place, keeps old versions in an undo log that is purged automatically, and secondary indexes point to the primary key. (Part E)

> [!question]- What is a HOT update, and how does fillfactor help it?
> An update that changes no indexed column and fits on the same page — no index writes. A lower fillfactor leaves free space on each page so the new version fits. (Part E)

> [!question]- What is transaction ID wraparound, and why is it dangerous?
> Transaction IDs are 32-bit and compared in a circle; unfrozen old rows would look like they're in the future and vanish. VACUUM freezes them; if it falls behind, Postgres stops accepting writes. Monitor `age(datfrozenxid)`. (Part F)

> [!question]- B-tree vs LSM-tree: which suits a write-heavy workload, and why?
> LSM — writes are sequential appends to a memtable and log, merged later by compaction. B-trees do random page writes but give faster, more predictable reads. (Part G)

> [!question]- Which Postgres config settings would you tune first?
> shared_buffers, effective_cache_size, work_mem, maintenance_work_mem, max_wal_size/checkpoint_timeout, random_page_cost for SSD, autovacuum settings, then keep max_connections low with a pooler. (Part H)

## Self-check
- [ ] I can explain what happens step by step when I run UPDATE (WAL, new tuple, xmin/xmax).
- [ ] I can explain why a forgotten open transaction causes bloat.
- [ ] I can state the two conditions for a HOT update.
- [ ] I can explain wraparound in three sentences.
- [ ] I can describe the LSM write path.
