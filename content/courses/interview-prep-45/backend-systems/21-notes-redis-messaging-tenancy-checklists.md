---
kind: lesson
id_key: interview-prep-45/note-redis-messaging-tenancy-checklists
course: interview-prep-45
section: backend-systems
section_title: "Caching, Queues & Distributed Systems"
section_position: 10
section_group: "Backend"
title: "Notes: Redis, Messaging and Multi-Tenant Recall Sheet"
position: 21
estimated_minutes: 20
source:
    - interview-bank/09-redis-messaging-multitenant.md
---

A recall sheet for the Redis, messaging and multi-tenant SaaS questions that come up in backend rounds. Each section links to the lesson that teaches it in depth and adds only the pieces those lessons leave out (RabbitMQ vocabulary, delivery semantics, and the one-line "know" points for three HLD questions).

## Redis topics checklist

Be able to explain each of these in two sentences and one use case:
- Pub/Sub (fire-and-forget fan-out; no replay, so use streams when messages must not be lost).
- Rate limiting: token bucket with `INCR` + `EXPIRE`.
- Session storage: a session id as the key, the session payload as the value, TTL equal to the session lifetime, so expiry is automatic and every app instance sees the same session.
- Distributed locking: `SETNX` (`SET key val NX PX ttl`) and Redlock.
- TTL and expiry policies.
- Eviction policies: LRU, LFU, random, `noeviction`.

Depth lives in the Redis caching and advanced-patterns lessons (rate limiter, pub/sub vs streams, eviction) and the distributed locks lesson (Redlock). Session storage and TTL-as-lifetime are the parts to rehearse from this sheet.

```knowledge-check
{ "questions": [
    { "id": "bs-n21-redis-q1", "type": "mcq",
      "prompt": "Why is Redis a good session store for several app instances behind a load balancer?",
      "options": [
        {"id":"a","text":"Every instance reads the same shared store, and a TTL expires idle sessions automatically"},
        {"id":"b","text":"It makes sessions immutable"},
        {"id":"c","text":"It removes the need for a session id"},
        {"id":"d","text":"It encrypts cookies"}
      ], "correct": "a",
      "explanation": "Shared in-memory state keeps sessions consistent across instances, and TTL gives automatic expiry." },
    { "id": "bs-n21-redis-q2", "type": "mcq",
      "prompt": "Which eviction policy refuses new writes instead of removing keys when memory is full?",
      "options": [
        {"id":"a","text":"allkeys-lru"},
        {"id":"b","text":"allkeys-lfu"},
        {"id":"c","text":"noeviction"},
        {"id":"d","text":"allkeys-random"}
      ], "correct": "c",
      "explanation": "noeviction returns errors on writes at the memory limit; the others evict keys to make room." }
] }
```

## Messaging checklist and RabbitMQ model

Topics to be fluent in:
- Kafka: topics, partitions, consumer groups, offsets.
- RabbitMQ: exchanges, queues, routing keys.
- Event-driven architecture.
- Message queue delivery: at-least-once vs exactly-once.
- Eventual consistency, distributed transactions, Saga (choreography vs orchestration), CQRS.

Honesty note from the author's own prep: this was a known gap, so claim only what you have actually built; saying "I know the model and have used Celery/Redis queues" beats overclaiming Kafka or RabbitMQ production experience.

RabbitMQ model in one paragraph: a producer publishes to an **exchange**, not directly to a queue. The exchange applies its type's rule and the **routing key** (matched against bindings) to route the message into one or more **queues**; consumers read from queues. Kafka differs: a topic is split into partitions, consumers in a **consumer group** share partitions, and each consumer tracks an **offset**, so messages can be replayed.

Delivery semantics: **at-least-once** (ack after processing, so redelivery can duplicate; requires idempotent consumers) is the practical default. **Exactly-once** end to end is mostly achieved as at-least-once delivery plus idempotent processing (dedupe key), not by the broker alone. Saga and the outbox pattern are covered in the distributed-transactions and async-pipelines lessons; Kafka in the Kafka lesson.

```knowledge-check
{ "questions": [
    { "id": "bs-n21-msg-q1", "type": "mcq",
      "prompt": "In RabbitMQ, where does a producer send a message?",
      "options": [
        {"id":"a","text":"Straight into a consumer"},
        {"id":"b","text":"To an exchange, which routes it to queues using bindings and the routing key"},
        {"id":"c","text":"To a partition chosen by offset"},
        {"id":"d","text":"To a topic that every consumer group replays"}
      ], "correct": "b",
      "explanation": "Producers publish to exchanges; exchanges route into queues. Partitions and offsets are Kafka concepts." },
    { "id": "bs-n21-msg-q2", "type": "mcq",
      "prompt": "What is the practical way to get effectively-once processing?",
      "options": [
        {"id":"a","text":"At-least-once delivery with idempotent consumers (dedupe key)"},
        {"id":"b","text":"At-most-once delivery with no acks"},
        {"id":"c","text":"Disabling retries"},
        {"id":"d","text":"Using a larger queue"}
      ], "correct": "a",
      "explanation": "Redelivery can duplicate messages, so the consumer makes duplicates harmless; that is how exactly-once behaviour is built in practice." }
] }
```

## Multi-tenant SaaS: tenancy, RBAC, feature flags

**Three tenancy models:**
1. Shared DB, shared schema (a `tenant_id` column on every table): cheapest, weakest isolation.
2. Shared DB, separate schema per tenant: better isolation, but migrations fan out per schema.
3. Separate DB per tenant: strongest isolation, needed for compliance or data residency, highest cost and ops load.

**RBAC:** User -> Role -> Permission. Always check the **permission**, not the role name. Pitfall: `if user.role == "admin"` hard-codes role names into handlers and breaks the moment a role is renamed or a custom role is added.

**Feature flags:** per-tenant enablement, plan gating keyed by tier, and the check happens at the API boundary so a disabled feature is rejected server-side, not just hidden in the UI.

Full treatment: the multi-tenant SaaS system design lesson and the observability/security lesson (RBAC).

```knowledge-check
{ "questions": [
    { "id": "bs-n21-tenant-q1", "type": "mcq",
      "prompt": "Which tenancy model fits a customer who demands data residency and compliance isolation?",
      "options": [
        {"id":"a","text":"Shared DB, shared schema"},
        {"id":"b","text":"Shared DB, separate schema"},
        {"id":"c","text":"Separate database per tenant"},
        {"id":"d","text":"A tenant_id column only"}
      ], "correct": "c",
      "explanation": "A database per tenant gives the strongest isolation and residency control, at the highest cost." },
    { "id": "bs-n21-tenant-q2", "type": "mcq",
      "prompt": "Why is `if user.role == \"admin\"` a pitfall?",
      "options": [
        {"id":"a","text":"It is slower than a permission check"},
        {"id":"b","text":"It ties logic to role names; the check should be on a permission, which roles map to"},
        {"id":"c","text":"Roles cannot be stored in a database"},
        {"id":"d","text":"It only works in Django"}
      ], "correct": "b",
      "explanation": "Permission checks survive role renames and custom roles; role-name checks do not." }
] }
```

## HLD recall stubs: payment, autocomplete, checkout

One-screen answers to rehearse; the full designs are in the payment, search autocomplete and e-commerce checkout system-design lessons.

**Payment system:**
- Idempotency keys on every payment request.
- State machine: pending -> authorized -> captured -> settled / failed / refunded.
- Saga with compensation for multi-step flows.
- Webhooks: idempotent and signature-verified.

**Search autocomplete:**
- Trie for prefix lookup, top-K per prefix.
- Redis cache for hot prefixes.
- Target latency under 100 ms.

**E-commerce checkout:**
- Inventory reservation (decide add-to-cart vs checkout) with a TTL so abandoned reservations release.
- Order state machine: created -> paid -> shipped -> delivered -> refunded.
- Payment retry that is bounded and idempotent.
- Event fan-out to downstream services.

```knowledge-check
{ "questions": [
    { "id": "bs-n21-hld-q1", "type": "mcq",
      "prompt": "A payment webhook is delivered twice. What keeps the system correct?",
      "options": [
        {"id":"a","text":"Idempotent handling keyed on the event, after verifying the signature"},
        {"id":"b","text":"Ignoring signatures to go faster"},
        {"id":"c","text":"Processing twice and refunding later"},
        {"id":"d","text":"Disabling retries on the provider"}
      ], "correct": "a",
      "explanation": "Webhooks are at-least-once; verify the signature and dedupe so a repeat has no extra effect." },
    { "id": "bs-n21-hld-q2", "type": "mcq",
      "prompt": "Why put a TTL on a checkout inventory reservation?",
      "options": [
        {"id":"a","text":"To speed up payments"},
        {"id":"b","text":"So stock held by abandoned checkouts is released automatically"},
        {"id":"c","text":"To encrypt the cart"},
        {"id":"d","text":"To order events"}
      ], "correct": "b",
      "explanation": "Without expiry, abandoned carts would hold inventory forever." }
] }
```

## Key takeaways

- Redis checklist: pub/sub, token-bucket rate limit, session store with TTL, `SET NX` locks and Redlock, eviction policies.
- RabbitMQ routes producer -> exchange -> (binding + routing key) -> queue; Kafka uses partitions, consumer groups and offsets.
- Default to at-least-once delivery plus idempotent consumers; claim only what you have built.
- Tenancy: shared schema, schema per tenant, DB per tenant; RBAC checks permissions, not role names; flags gate at the API boundary.
- Payment, autocomplete and checkout stubs: idempotency, state machines, Saga, TTL reservations, trie plus hot-prefix cache.

```knowledge-check
{ "questions": [
  { "id": "bs-n21-takeaways-q1", "type": "mcq", "prompt": "What delivery default pairs with idempotent consumers?",
    "options": [
      {"id":"a","text":"Exactly-once, assumed free"},
      {"id":"b","text":"At-least-once delivery"},
      {"id":"c","text":"At-most-once always"},
      {"id":"d","text":"Fire and forget"}
    ], "correct": "b",
    "explanation": "Brokers redeliver on failure, so at-least-once plus idempotent consumers gives effectively-once behaviour." }
] }
```
