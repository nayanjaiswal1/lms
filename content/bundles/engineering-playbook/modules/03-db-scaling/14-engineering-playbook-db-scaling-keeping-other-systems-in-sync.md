---
kind: lesson
stable_key: engineering-playbook/db-scaling/keeping-other-systems-in-sync
course: engineering-playbook
section: db-scaling
section_title: Database Scaling (Postgres)
section_position: 3
title: 'DB Scaling 14: Keeping Other Systems in Sync'
position: 14
estimated_minutes: 15
source:
  - knowledge/System Design/DB Scaling/14 - Keeping Other Systems in Sync.md
---


# 14 · Keeping Other Systems in Sync

> **Where we are:** ShopKart's database is no longer alone. When an order is placed, a lot has to happen elsewhere: Elasticsearch must update product stock for search, the email service must send a confirmation, the warehouse service must start packing, analytics must count it. Each of these lives outside Postgres. This module is about one deceptively hard question: **how do you change the database and tell the outside world, without them ever disagreeing?**

---

## Part A — The dual-write problem
The obvious code:
```python
with transaction.atomic():
    order = Order.objects.create(...)      # 1. write to Postgres
kafka.publish("order_created", order)      # 2. tell everyone else
```
What can go wrong:
- The process crashes (deploy, OOM, server dies) between step 1 and step 2 → the order exists, but no email, no warehouse, no search update. Ever.
- Kafka is briefly down → same result.
- Swap the order (publish first, then commit)? Now if the DB commit fails, the warehouse packs an order that doesn't exist.
- Publish inside the transaction? The message goes out, then the transaction rolls back — same problem.

The root issue: Postgres and Kafka (or Elasticsearch, or Redis) are **two separate systems with no shared transaction**. Writing to both independently is called a **dual write**, and over millions of operations, crashes and timeouts guarantee they will drift apart. Retries make it worse: they can reorder events, so an older update overwrites a newer one in the search index.

---

## Part B — The Outbox pattern: put the message in the database
The fix is to make "tell the world" part of the **same database transaction**. Create an `outbox` table and insert the event there, alongside the business change:
```sql
BEGIN;
INSERT INTO orders (id, seller_id, amount, ...) VALUES (...);
INSERT INTO outbox (id, aggregate_type, aggregate_id, event_type, payload, created_at)
VALUES (gen_random_uuid(), 'order', 9001, 'OrderCreated', '{"amount": 499, ...}', now());
COMMIT;
```
Now atomicity (module 02) does the hard work: **either both the order and its event exist, or neither does.**

A separate process — the **relay** — moves events from the outbox to Kafka:
- **Polling relay**: repeatedly read unpublished rows (`FOR UPDATE SKIP LOCKED`, module 03), publish them, mark them published.
- **CDC relay**: tail the outbox table straight from the WAL with Debezium (Part D) — lower latency, no polling load.

```
[ App ] ──one transaction──▶ [ orders + outbox ] ──relay──▶ [ Kafka ] ──▶ email, warehouse, search...
```

### The catch: "at least once"
If the relay publishes an event and crashes before marking it published, it will publish it **again** after restarting. So delivery is **at-least-once**, and every consumer must be **idempotent** — processing the same event twice must be harmless. Typical ways:
- Keep a `processed_events` table with a UNIQUE `event_id`; skip events already seen.
- Use upserts and "set to value" operations rather than "add to value" (module 05).

Clean up the outbox regularly (it's a high-churn table — partition by day and drop old partitions, module 12).

---

## Part C — Ordering
Kafka keeps messages in order only **within a partition**. Use the entity's ID (e.g. `order_id`) as the message key, so all events for one order land in the same partition and are processed in order. For search indexes, also store a version (or the WAL position) in the document and ignore any update older than what's already indexed.

"Exactly once" in practice = at-least-once delivery + idempotent, version-aware processing.

---

## Part D — Change Data Capture (CDC): read the database's own diary
Outbox requires the application to write events. **CDC** takes a different approach: watch the database's log of changes directly.

Remember the WAL (module 01): every change, in order. Postgres's **logical decoding** turns the WAL into row-level change events — "row inserted into `orders` with these values", "row 9001 updated from X to Y" — through a replication slot (module 08).

**Debezium** (running on Kafka Connect) reads that stream and publishes each table's changes to a Kafka topic. It can also take an initial **snapshot** of existing data before streaming.

Strengths:
- Captures **every** change, including ones made by scripts, admin tools, or other apps that don't know about your outbox.
- No application code changes.
- Ordered per row, low latency.

Weaknesses:
- It exposes your **internal table structure** as the event format. Rename a column and every consumer breaks. That's why many teams combine the two: the app writes clean, deliberate **domain events** into an outbox table, and Debezium's outbox router publishes them.
- The replication slot must be watched: if Debezium is down for a day, the primary keeps a day of WAL → disk fills (module 17).

---

## Part E — Syncing to Elasticsearch and to a data warehouse
**Postgres → Elasticsearch (search):**
1. Debezium snapshots the products table and then streams changes to Kafka.
2. A consumer upserts documents into Elasticsearch by primary key, ignoring older versions.
3. A periodic **reconciliation job** compares counts/checksums and repairs drift — because something always drifts eventually.

**Postgres → data warehouse (analytics, module 07):**
- **Batch ELT**: export changed rows every hour or night (Airbyte, scripts using `COPY`). Simple, but data is hours old.
- **Streaming CDC**: Debezium → Kafka → a warehouse sink (ClickHouse, BigQuery, Snowflake). Minutes or seconds old.

In both cases the database stays the **source of truth**; search and warehouse are **derived copies** that can always be rebuilt from it.

---

## Part F — CQRS: separate the write model from the read models
Once you're streaming changes out, a bigger idea becomes natural. **CQRS — Command Query Responsibility Segregation** — means using different models for writing and for reading:
- **Commands** (place order, update stock) go to a normalized, transactional store — Postgres — designed for correctness.
- Changes flow out (outbox/CDC) to build one or more **read models**, each shaped for one kind of query: a denormalized "order history" table, an Elasticsearch index for search, a Redis structure for the homepage feed, a summary table for dashboards (module 07).

Benefits: each side scales and is designed independently; complicated read screens become simple lookups.

Costs:
- **Eventual consistency** between the write side and read side: the user places an order and the "My Orders" read model shows it a second later. The UI must handle that (e.g. show the new order optimistically, or read the write side right after a write — module 08's read-your-writes idea again).
- More moving parts, more things to monitor and debug.

When it's worth it: read and write patterns are very different (complex search, feeds, dashboards over a transactional core) or at large scale. For ordinary CRUD screens, it's overkill.

---

## Recap in plain words
- Writing to the DB and another system separately (dual write) will drift — there's no shared transaction.
- Outbox: write the event in the same DB transaction; a relay publishes it.
- Delivery is at-least-once, so consumers must be idempotent; key messages by entity for ordering.
- CDC (logical decoding + Debezium) streams every committed change from the WAL; watch the slot.
- Search and warehouses are derived copies — sync via CDC, reconcile periodically.
- CQRS separates write and read models; powerful but eventually consistent and more complex.

**Next:** ShopKart's platform hosts thousands of sellers in shared tables. How do we keep their data isolated from each other, stop one big seller from slowing the rest, and secure the whole thing? → **15. Multi-Tenancy and Security**

---

## Interview questions
> [!question]- You need to update the DB and publish an event to Kafka. How do you keep both consistent?
> Outbox: insert the event in the same transaction as the change, then a relay (polling with SKIP LOCKED, or Debezium) publishes it. Delivery is at-least-once, so consumers must be idempotent; key by entity ID for ordering. (Parts B, C)

> [!question]- Why is dual-writing to the DB and a search index risky?
> There's no shared transaction, so crashes or timeouts between the writes leave them permanently inconsistent, and retries can reorder updates. (Part A)

> [!question]- How do you sync Postgres to Elasticsearch or a data warehouse?
> CDC via logical decoding and Debezium to Kafka with an initial snapshot, idempotent version-aware upserts, and periodic reconciliation. For warehouses, batch ELT is an option when freshness isn't critical. (Parts D, E)

> [!question]- What is CQRS, and when is it worth the complexity?
> Separate write and read models, with read models built from change events. It's worth it when read and write shapes differ greatly or at scale. It costs eventual consistency and operational complexity. (Part F)

## Self-check
- [ ] I can explain three ways a dual write goes wrong.
- [ ] I can draw outbox → relay → Kafka → idempotent consumer.
- [ ] I can explain why at-least-once needs idempotency.
- [ ] I can compare outbox and raw CDC.
- [ ] I can explain when CQRS is overkill.
