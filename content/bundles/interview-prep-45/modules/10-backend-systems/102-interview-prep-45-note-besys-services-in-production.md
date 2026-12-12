---
kind: lesson
stable_key: interview-prep-45/note-besys-services-in-production
course: interview-prep-45
section: backend-systems
section_title: Caching, Queues & Distributed Systems
section_position: 10
section_group: Backend
title: 'Notes: Services in Production: Distributed Monoliths, Breakers and Bulkheads in Python, SQS, Scaling Out Django'
position: 102
estimated_minutes: 25
source:
  - learning/interview-prep-60days/day32-microservices-vs-monolith.md
  - learning/interview-prep-60days/day34-scalability-patterns.md
---

The HLD foundations already cover the theory. "Notes: Scaling Evolution, Microservices Trade-offs, and Write-path Gotchas" and "Notes: Mental Models the Foundations Leave Out" cover the monolith-versus-microservices trade-off and the Strangler Fig pattern. Reliability, Resilience, and Rate Limiting defines circuit breakers and bulkheads, Messaging, Queues, and Event-Driven Architecture covers delivery semantics, dead-letter queues (DLQs) and backpressure, and Distributed Transactions and Data Integrity covers sagas. This note is the hands-on layer for a Python backend. It covers how to spot a distributed monolith, a small circuit breaker and bulkhead in code, the SQS settings that decide whether messages get lost or duplicated, autoscaling workers on queue backlog, and the checklist for running a Django app on many instances.

## The distributed monolith: how to recognise it

A **distributed monolith** is a system split into services that still have to change, deploy and fail together. It has the operating cost of microservices and none of their independence, which makes it the worst outcome of a split. Warning signs:

| Symptom | What it means |
|---|---|
| Releases need several services deployed in a set order | The contracts between services are not versioned or backward compatible |
| A user request fans out into a synchronous chain A → B → C → D | Their availabilities multiply (four services at 99.9% each give about 99.6%), and so do their latencies |
| Two services read or write the same tables | Data coupling: a schema change needs both teams |
| A shared "common" library holds domain models, and every bump redeploys everything | Coupling through code |
| One feature routinely needs pull requests in three or more repositories | The boundaries follow technical layers, not business capabilities |

Fixes, roughly in order:

1. Make the contracts backward compatible (expand, then contract), so that each service can deploy on its own.
2. Replace synchronous chains with events where the caller does not need the answer immediately.
3. Give each table a single owning service, and let the other services use its API or consume its events.
4. Shrink shared libraries to plumbing only (logging, auth clients), never domain models.
5. If two services always change together, **merge them back**. That is a legitimate fix, not a failure.

## A circuit breaker in about 40 lines

Libraries exist (`pybreaker` for sync code, `aiobreaker` for asyncio, `purgatory`), but interviewers like to see the state machine written out:

```python
import time

class CircuitOpenError(Exception):
    pass

class CircuitBreaker:
    """CLOSED -> OPEN after `threshold` consecutive failures; OPEN -> HALF_OPEN after `reset_after` s."""

    def __init__(self, threshold: int = 5, reset_after: float = 30.0):
        self.threshold, self.reset_after = threshold, reset_after
        self.failures = 0
        self.state = "CLOSED"
        self.opened_at = 0.0

    async def call(self, fn, *args, **kwargs):
        if self.state == "OPEN":
            if time.monotonic() - self.opened_at < self.reset_after:
                raise CircuitOpenError                     # fail fast: no network call at all
            self.state = "HALF_OPEN"                       # let one trial request through
        try:
            result = await fn(*args, **kwargs)
        except Exception:                                  # in production, count only timeouts,
            self._on_failure()                             # connection errors and 5xx (see below)
            raise
        self.failures, self.state = 0, "CLOSED"
        return result

    def _on_failure(self):
        self.failures += 1
        if self.state == "HALF_OPEN" or self.failures >= self.threshold:
            self.state, self.opened_at = "OPEN", time.monotonic()

payments_breaker = CircuitBreaker(threshold=5, reset_after=30)

async def charge(order):
    try:
        return await payments_breaker.call(payment_client.charge, order.id, order.amount)
    except CircuitOpenError:
        return mark_payment_pending(order)                 # fallback chosen per dependency
```

Points worth saying out loud:

- **State is per process.** With 20 instances, each learns about the outage separately. That is usually fine. Sharing breaker state through Redis adds a dependency to the very path you are trying to protect.
- **Count only failures that indicate the dependency is unhealthy:** timeouts, connection errors and 5xx. A `400` or `404` means the request was bad, and counting it would let one bad client trip the breaker for everyone.
- **A breaker without a timeout is useless.** If calls hang for 60 seconds, they never complete, so they never count as failures. Set the client timeout first.
- Production breakers usually trip on a **failure rate over a sliding window** (e.g. 50% of at least 20 calls in 10 seconds) rather than a consecutive count, and they allow only one trial call in half-open, not every concurrent request.

**Choose the fallback per dependency.** This is the part interviewers probe:

| Dependency down | Fallback |
|---|---|
| Payment gateway | Do not fake success. Keep the order `PENDING_PAYMENT`, retry from a queue, and tell the user clearly |
| Fraud scoring | Business decision: allow low-value orders and flag them for review, hold high-value ones |
| Email provider | Enqueue and send later. The user never needs to know |
| Recommendations | Serve a static "popular items" list |

## A bulkhead with a semaphore and separate pools

A bulkhead puts a hard limit on how much of your capacity one dependency can occupy:

```python
import asyncio
import httpx

# Separate clients = separate connection pools; a slow recommender cannot exhaust the payment pool.
payments_http = httpx.AsyncClient(base_url="http://payments.internal", timeout=5.0,
                                  limits=httpx.Limits(max_connections=50))
recs_http = httpx.AsyncClient(base_url="http://recs.internal", timeout=0.3,
                              limits=httpx.Limits(max_connections=10))

recs_slots = asyncio.Semaphore(10)        # at most 10 in-flight recommendation calls per process

async def recommendations(user_id: int) -> list[dict]:
    if recs_slots.locked():               # compartment full: shed instead of queueing
        return POPULAR_ITEMS
    async with recs_slots:
        try:
            r = await recs_http.get(f"/users/{user_id}/recs")
            r.raise_for_status()
            return r.json()
        except (httpx.HTTPError, ValueError):
            return POPULAR_ITEMS
```

The same idea appears at other layers: separate Celery queues and worker pools for `realtime` and `heavy` tasks, separate database connection pools for the API and for reporting, and CPU and memory limits for each container.

## SQS settings that decide correctness

Most SQS incidents come from these settings:

| Setting | What goes wrong if it is wrong |
|---|---|
| **Visibility timeout** (default 30 s) | A received message is hidden, not deleted. If processing takes longer than the timeout, the message reappears and a second worker processes it at the same time. Set the timeout above the worst-case processing time, or extend it during long jobs with `ChangeMessageVisibility` |
| **Delete after success** | The consumer must call `DeleteMessage` *after* processing. Delete first and crash, and the message is lost. Process first and crash, and it is redelivered, which is why consumers must be idempotent |
| **Redrive policy: DLQ + `maxReceiveCount`** (typically 3-5) | Without one, a "poison" message that always fails is retried until the retention period ends, then silently dropped. Alarm on DLQ depth greater than zero, and use the DLQ redrive feature to replay messages after a fix |
| **Retention** (default 4 days, maximum 14) | Messages older than this vanish, including from the DLQ. Give the DLQ the maximum retention |
| **Long polling** (`WaitTimeSeconds=20`) | Short polling returns empty responses constantly, which costs money and CPU |

**Standard vs FIFO queues:**

| | Standard | FIFO |
|---|---|---|
| Delivery | At least once. Duplicates are possible | Deduplicated within a 5-minute window, using a `MessageDeduplicationId` or a hash of the message body |
| Ordering | Best effort | Strict within a `MessageGroupId`. Different groups are processed in parallel |
| Throughput | Effectively unlimited | Lower per queue (300 msg/s, 3,000 with batching; high-throughput mode raises this a lot) |

Interviewers often hear "FIFO is exactly-once" and push back. FIFO deduplicates **sends** within five minutes. It cannot stop a consumer from crashing after it has performed the side effect but before it deleted the message, so the consumer still needs idempotency (a processed-message table or a unique constraint). Choose the `MessageGroupId` carefully. Use the entity whose events must stay in order (`order_id`), not one global constant, or the whole queue processes one message at a time.

## Scaling workers on backlog, not CPU

Queue consumers often sit waiting on I/O, so their CPU stays low even while the backlog grows. Scale on **backlog per worker**:

```text
backlog_per_task = ApproximateNumberOfMessagesVisible / running_worker_tasks
target           = (acceptable latency in s) / (avg processing time per message in s)
e.g. latency target 60 s, 2 s per message -> target 30 messages per worker
```

Use a target-tracking policy on that metric (or KEDA on Kubernetes). Two more points:

- **Scale out fast and scale in slowly.** Use a short alarm period for scaling out and a long one with a cooldown for scaling in, so the fleet does not oscillate.
- **Scale-in must drain.** The orchestrator sends `SIGTERM`, the worker stops taking new messages and finishes the current one (Celery's warm shutdown), and the grace period must be longer than the longest task. Anything left unfinished reappears after its visibility timeout, which idempotency makes safe.

## Checklist: before running Django on N instances

Moving from one server to many behind a load balancer breaks every assumption that state lives in one process:

| Check | Problem on many instances | Fix |
|---|---|---|
| Sessions | DB-backed sessions work. File or local-memory sessions log users out when a request lands on another instance | `SESSION_ENGINE` on the database or on Redis (`cached_db` for resilience) |
| User uploads | Saved to the local disk of one instance, then missing on the others | Object storage (`django-storages` + S3), ideally direct uploads with presigned URLs |
| Local cache | `LocMemCache` holds a different copy per process, so invalidating it on one instance leaves stale data on the rest | A shared Redis cache |
| Scheduled jobs | A crontab baked into the app image runs on every instance, so the nightly billing job runs N times | One scheduler (a single Celery Beat, or a managed scheduler) plus idempotent jobs |
| Migrations | Every instance runs `migrate` on startup at the same moment | Run migrations as one separate release step before the rollout |
| DB connections | instances × worker processes × threads can exceed Postgres `max_connections` (10 × 4 × 4 = 160 against a default of 100) | A pooler (PgBouncer or a managed proxy). With transaction pooling, server-side cursors and session-level `SET` cannot be used |
| Health checks | The load balancer sends traffic to an instance that is still starting | A readiness endpoint that checks the database and cache, separate from liveness |
| Sticky sessions | Hide the problems above until one instance dies | Turn them off once the app is stateless |

Only then add instances and autoscaling, following the order in "Notes: The Scaling Ladder and Load Balancer Details". Measure each step with a load test (Locust or k6), because the next bottleneck is usually the database, not the app servers.

```knowledge-check
{ "questions": [
    { "id": "ip45-besys-services-q1", "type": "mcq", "prompt": "An SQS job takes up to 3 minutes and the queue's visibility timeout is the default 30 seconds. What happens?",
      "options": [
        {"id":"a","text":"The message becomes visible again mid-processing and another worker processes it concurrently"},
        {"id":"b","text":"SQS kills the first worker"},
        {"id":"c","text":"The message moves to the DLQ immediately"},
        {"id":"d","text":"Nothing; visibility timeout only affects polling"}],
      "correct": "a",
      "explanation": "Received messages are only hidden. Set the visibility timeout above the worst-case processing time, or extend it while the job runs." },
    { "id": "ip45-besys-services-q2", "type": "mcq", "prompt": "Which errors should count toward tripping a circuit breaker around an HTTP dependency?",
      "options": [
        {"id":"a","text":"Timeouts, connection errors and 5xx responses"},
        {"id":"b","text":"Every non-200 response, including 404"},
        {"id":"c","text":"Only 400 responses"},
        {"id":"d","text":"Only successful responses that took longer than average"}],
      "correct": "a",
      "explanation": "4xx means the caller sent a bad request, not that the dependency is unhealthy. Counting those lets one bad client trip the breaker for everyone." },
    { "id": "ip45-besys-services-q3", "type": "mcq", "prompt": "After scaling a Django app from 1 to 6 instances, the nightly invoice email goes out 6 times. Why?",
      "options": [
        {"id":"a","text":"The schedule runs inside every instance; there must be exactly one scheduler, and the job should be idempotent"},
        {"id":"b","text":"The load balancer replays requests"},
        {"id":"c","text":"Postgres replication duplicates rows"},
        {"id":"d","text":"Email providers retry by default"}],
      "correct": "a",
      "explanation": "Anything that is per-process or per-host (cron, local cache, local files) multiplies when you scale out." }
] }
```

## Key takeaways

- A distributed monolith shows up as lockstep deploys, synchronous chains, shared tables and shared domain libraries. Fix the contracts and data ownership first, and merge services back if they always change together.
- A circuit breaker needs timeouts underneath it, counts only real dependency failures, and has a fallback chosen per dependency.
- Bulkheads are separate pools and semaphores, so one slow dependency cannot use up all of your capacity.
- In SQS: visibility timeout above processing time, delete after success, a DLQ with an alarm, long polling. FIFO deduplicates sends but does not make consumers idempotent.
- Autoscale workers on backlog per worker, scale in slowly, and drain on `SIGTERM`.
- Before scaling Django out, move sessions, files, cache and schedules out of the process, run migrations once, and pool database connections.
