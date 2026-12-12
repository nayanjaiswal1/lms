---
kind: lesson
stable_key: interview-prep-45/note-sd2-scaling-evolution-microservices
course: interview-prep-45
section: hld-foundations
section_title: Foundations
section_position: 3
section_group: System Design
title: 'Notes: Scaling Evolution, Microservices Trade-offs, and Write-path Gotchas'
position: 121
estimated_minutes: 25
source:
  - knowledge/System Design/Rough/alex-xu-vol1-notes.md
  - knowledge/System Design/Rough/hld-deep-dive.md
  - knowledge/System Design/HLD/hld-designs.md
---

The foundation lessons teach each building block on its own: Load Balancing, Caching, Replication and Sharding, Messaging, Distributed Transactions. This note adds three things that sit between those lessons. First, the "scale from one server to millions" narrative that strings the blocks together in the order you actually reach for them, which is a common opening question. Second, a balanced answer to "monolith or microservices?", which none of the earlier lessons argue directly. Third, two write-path details that interviewers use to test depth: views versus materialized views when a sharded OLTP database is asked to do analytics, and why an idempotency record must be inserted *before* the side effect, not after.

## Scaling from one server to millions: the order of moves

Each step fixes the bottleneck the previous step exposed. Being able to say *which* bottleneck each one fixes is the point of the question.

| Step | Move | Bottleneck it removes |
| --- | --- | --- |
| 1 | Single server runs web app + DB | Nothing yet; fine for a prototype |
| 2 | Move the database to its own machine | App and DB stop competing for CPU/RAM; each can scale separately |
| 3 | Load balancer + several web servers | One web server's capacity, and its failure taking the site down |
| 4 | Primary + read replicas | Read load on one database; also gives a failover target |
| 5 | Cache (Redis/Memcached) | Repeated reads of hot data hitting the database |
| 6 | CDN for static assets | Bandwidth and latency for images, JS, CSS far from the origin |
| 7 | Stateless web tier (sessions in Redis/DB) | Sticky sessions that block autoscaling and lose users when a node dies |
| 8 | Multiple data centers with GeoDNS | Single-region outage and cross-continent latency |
| 9 | Message queue + async workers | Slow work (email, image processing) blocking request threads; lets producers and consumers scale independently |
| 10 | Shard the database | Write throughput and total data size beyond one primary |
| 11 | Split into services | Team and deploy coupling, independent scaling of hot components |

Throughout: add monitoring, metrics, and automation (CI/CD, autoscaling) early, because every step above adds moving parts.

**Why step 7 comes before autoscaling.** A stateful server holds sessions in memory, so the load balancer must pin each user to it. You cannot freely add or remove servers without logging people out. Once session state lives in a shared store, any server can serve any request, and servers become disposable.

**What multi-DC actually costs.** GeoDNS routing is the easy part. The hard parts are keeping data in sync across regions (async replication, conflict handling), redirecting traffic cleanly when a region fails, and deploying and testing consistently in every region.

```knowledge-check
{ "questions": [
    { "id": "ip45-notes-sd2-evo-q1", "type": "mcq", "prompt": "Why must the web tier be made stateless before autoscaling works well?",
      "options": [
        {"id":"a","text":"Stateless servers use less memory"},
        {"id":"b","text":"With sessions in server memory, users are pinned to one server, so adding or removing servers breaks sessions; moving state to a shared store makes every server interchangeable"},
        {"id":"c","text":"Load balancers cannot route to stateful servers"},
        {"id":"d","text":"Stateless servers do not need a database"}],
      "correct": "b",
      "explanation": "Autoscaling means servers appear and vanish. That is only safe when no user's state lives on a specific server." },
    { "id": "ip45-notes-sd2-evo-q2", "type": "mcq", "prompt": "Read replicas are in place, but write throughput on the primary is now the bottleneck. What is the next structural move?",
      "options": [
        {"id":"a","text":"Add more read replicas"},
        {"id":"b","text":"Add a CDN"},
        {"id":"c","text":"Shard the data so writes spread across several primaries"},
        {"id":"d","text":"Increase the cache TTL"}],
      "correct": "c",
      "explanation": "Replicas scale reads only. Every write still lands on one primary until the data itself is partitioned." }
] }
```

## Monolith or microservices?

**Microservices**: the application is split into small, independently deployable services, each owning one business capability and its own data, talking over the network (REST, gRPC, or messages).

**What you gain**

- **Independent deploys**: ship one service without redeploying everything.
- **Independent scaling**: scale the hot service (search, checkout) without scaling the rest.
- **Fault isolation**: one failing service need not take down the others, *if* you have timeouts, circuit breakers, and fallbacks (see the Reliability lesson).
- **Team autonomy**: small teams own services end to end and work in parallel.
- **Technology fit**: each service can choose the language or datastore that suits its workload.

**What you pay**

- **Operational load**: service discovery, per-service CI/CD, container orchestration, centralised logging and metrics.
- **The network in every call**: latency plus partial failure modes that an in-process call never had.
- **Distributed data**: no cross-service ACID transaction; you need sagas, outbox, and eventual consistency (see the Distributed Transactions lesson).
- **Harder testing and debugging**: end-to-end tests span many services; a single request needs distributed tracing (OpenTelemetry, Jaeger) to follow.
- **Contract management**: API changes must be versioned so consumers do not break.

**When to avoid them.** Small teams, early-stage products, or no dedicated platform/DevOps capacity: the overhead buys nothing yet. The usual recommendation is a **modular monolith**: one deployable, but with strict internal module boundaries (each module owns its tables, other modules call its public interface, never its tables). Later, a module with a real reason to be separate (different scaling profile, different team, different release cadence) can be extracted along a boundary that already exists.

A strong interview answer names the forcing function: "I'd split out the service when a specific pain appears, such as one component needing 10x the instances of the rest, or two teams blocking each other's releases, not by default."

```knowledge-check
{ "questions": [
    { "id": "ip45-notes-sd2-micro-q1", "type": "mcq", "prompt": "A four-person startup is building its first product. Which architecture is usually the best starting point?",
      "options": [
        {"id":"a","text":"Fine-grained microservices from day one"},
        {"id":"b","text":"A modular monolith with clear internal boundaries, extracting services later only when a concrete need appears"},
        {"id":"c","text":"A monolith with no internal structure"},
        {"id":"d","text":"Serverless functions for every endpoint"}],
      "correct": "b",
      "explanation": "Microservices trade development speed for operational cost the team cannot yet afford. Clean module boundaries keep the later split cheap." },
    { "id": "ip45-notes-sd2-micro-q2", "type": "mcq", "prompt": "Which cost appears only after moving from a monolith to microservices?",
      "options": [
        {"id":"a","text":"Needing unit tests"},
        {"id":"b","text":"Losing single-database ACID transactions across what are now separate services"},
        {"id":"c","text":"Needing a load balancer"},
        {"id":"d","text":"Needing a cache"}],
      "correct": "b",
      "explanation": "Each service owns its own data, so a business operation spanning services needs a saga or similar pattern instead of one transaction." }
] }
```

## Views, materialized views, and the analytics trap

Three things that are easy to blur:

| | What is stored | Read speed | Freshness |
| --- | --- | --- | --- |
| **Index** | A sorted structure of column values pointing to rows (not the data itself, unless covering) | Speeds up lookups on the base table | Always current; costs write time |
| **View** | Only the saved SQL text | Same as running the query every time | Always current |
| **Materialized view** | The query's *result*, physically stored as a table | Fast, precomputed | Stale until refreshed |

```sql
CREATE MATERIALIZED VIEW daily_sales AS
SELECT date_trunc('day', created_at) AS day, SUM(amount) AS revenue
FROM orders GROUP BY 1;

-- Postgres: CONCURRENTLY lets reads continue during refresh (needs a unique index)
CREATE UNIQUE INDEX ON daily_sales (day);
REFRESH MATERIALIZED VIEW CONCURRENTLY daily_sales;
```

**The analytics trap with sharding.** Suppose `orders` is sharded by `user_id`. "Show my order history" hits one shard: perfect. "Total orders across all users today" must scatter to every shard and gather the results, and it competes with live traffic. A materialized view does not save you here, since each shard only sees its own slice.

The production answer is to separate workloads: stream changes from the sharded OLTP database (change data capture or events) into an analytics store (a warehouse like BigQuery, Redshift, Snowflake, or ClickHouse), and run heavy aggregations there. The shard key stays optimised for the user-facing access pattern, and analytics never touches the production primary. This is the "derived data store" idea from the Replication and Sharding lesson applied to reporting.

```knowledge-check
{ "questions": [
    { "id": "ip45-notes-sd2-mv-q1", "type": "mcq", "prompt": "What distinguishes a materialized view from a regular view?",
      "options": [
        {"id":"a","text":"A materialized view stores the query result physically, so it reads fast but can be stale until refreshed"},
        {"id":"b","text":"A materialized view is always up to date"},
        {"id":"c","text":"A regular view stores its result on disk"},
        {"id":"d","text":"They are identical"}],
      "correct": "a",
      "explanation": "A view is saved SQL that runs every time; a materialized view is a stored snapshot of the result." },
    { "id": "ip45-notes-sd2-mv-q2", "type": "mcq", "prompt": "Orders are sharded by user_id. Finance wants hourly company-wide revenue dashboards. Best approach?",
      "options": [
        {"id":"a","text":"Re-shard orders by date"},
        {"id":"b","text":"Run scatter-gather aggregation queries against every production shard each hour"},
        {"id":"c","text":"Feed order changes into a separate analytics warehouse and aggregate there"},
        {"id":"d","text":"Add an index on created_at on every shard"}],
      "correct": "c",
      "explanation": "Keeps the shard key optimised for user lookups and keeps heavy analytical load off the OLTP primaries." }
] }
```

## Idempotency records: insert before the side effect

The API Design and Payment System lessons establish that a unique idempotency key prevents duplicate charges. The ordering of the steps is where implementations go wrong.

**Broken: check, charge, then record.**

```text
Worker A: SELECT key → not found
Worker B: SELECT key → not found        (A has not inserted yet)
Worker A: charge card (succeeds)
Worker B: charge card (succeeds)      <- double charge
Worker A: INSERT key
Worker B: INSERT key → unique violation (too late)
```

**Correct: claim the key first, then act.** The unique constraint becomes the lock.

```python
def process_payment(db, gateway, order_id: str, amount: int):
    try:
        db.execute(
            "INSERT INTO processed_payments (idempotency_key, status) VALUES (%s, 'PENDING')",
            (order_id,),
        )
        db.commit()
    except UniqueViolation:
        db.rollback()
        return db.fetch_status(order_id)       # someone else owns it; report, don't charge

    result = gateway.charge(amount, idempotency_key=order_id)   # pass the key on too
    db.execute(
        "UPDATE processed_payments SET status = %s WHERE idempotency_key = %s",
        (result.status, order_id),
    )
    db.commit()
    return result.status
```

Only one worker's `INSERT` can succeed; the loser exits without ever calling the gateway.

**The stuck-PENDING case.** If the worker crashes after inserting `PENDING`, you do not know whether the charge happened: the crash could be before or after the gateway call. A recovery job that finds old `PENDING` rows must ask the gateway first (`gateway.get_status(idempotency_key)`), and only retry if the gateway has no record. Passing the same key to the gateway (Stripe, Razorpay, Adyen all support this) means even an accidental retry is deduplicated on their side.

```knowledge-check
{ "questions": [
    { "id": "ip45-notes-sd2-idem-q1", "type": "mcq", "prompt": "Why must the idempotency row be inserted before calling the payment gateway?",
      "options": [
        {"id":"a","text":"It makes the gateway call faster"},
        {"id":"b","text":"The unique constraint then acts as a lock: only one concurrent worker's insert succeeds, so only one ever calls the gateway"},
        {"id":"c","text":"Gateways require it"},
        {"id":"d","text":"It avoids the need for a status column"}],
      "correct": "b",
      "explanation": "Check-then-act leaves a window where two workers both see 'not found' and both charge." },
    { "id": "ip45-notes-sd2-idem-q2", "type": "mcq", "prompt": "A recovery job finds a payment stuck in PENDING for 10 minutes. What should it do first?",
      "options": [
        {"id":"a","text":"Retry the charge immediately"},
        {"id":"b","text":"Mark it failed"},
        {"id":"c","text":"Query the gateway's status for that idempotency key, and only retry if the gateway has no record of the charge"},
        {"id":"d","text":"Delete the row"}],
      "correct": "c",
      "explanation": "The crash may have happened after a successful charge. Only the gateway knows." }
] }
```

## Key takeaways

- Scaling order: separate DB → LB + N servers → replicas → cache → CDN → stateless tier → multi-DC → queues → sharding → services. Name the bottleneck each step removes.
- Microservices buy independent deploys, scaling, and team autonomy at the price of operations, network failure modes, and distributed data. Start with a modular monolith; extract on a concrete need.
- Index = pointers, view = saved query, materialized view = stored result that goes stale. Cross-shard analytics belong in a separate warehouse fed by change streams.
- Insert the idempotency key as `PENDING` before the side effect; recover stuck rows by asking the downstream system, never by blind retry.
