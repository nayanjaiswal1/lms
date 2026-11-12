---
kind: lesson
id_key: interview-prep-45/note-celery-redis-batching
course: interview-prep-45
section: backend-systems
section_title: "Caching, Queues & Distributed Systems"
section_position: 10
section_group: "Backend"
title: "Notes: Celery + Redis Task Batching"
position: 20
estimated_minutes: 25
source:
    - celery-redis-batching.md
    - interview-bank/09-redis-messaging-multitenant.md
---

One Celery task per event is the default, and it falls over when events arrive in bursts. This lesson is a worked design question: buffer events in Redis, flush on a time window or a max size, and defend every edge. It builds on the Celery lesson (retries, idempotency, `countdown`) and the Redis lessons (lists, TTL keys, `SET NX`, persistence); here they combine into one pattern, plus the production hardening a reviewer would ask for.

## The problem and the requirements

Triggering one Celery task per event causes high worker load, excess broker traffic, possible overload of downstream external systems, and wasted resources. The goal is to collect events over a short window and process them as one batch.

Requirements to state out loud in the interview:
- Batch for up to 5 minutes after the first event arrives, then process all at once.
- Process immediately if the batch hits a max size before the window ends.
- Use existing infra (Redis + Celery).
- No duplicate batch triggers or race conditions.
- Window and max size configurable.

```knowledge-check
{ "questions": [
    { "id": "bs-n20-problem-q1", "type": "mcq",
      "prompt": "Why is one Celery task per incoming event a poor fit for a burst of small events that hit an external API?",
      "options": [
        {"id":"a","text":"Celery cannot run more than one task at a time"},
        {"id":"b","text":"It multiplies worker load and broker traffic and can overload the downstream system, where one batch would do the work once"},
        {"id":"c","text":"Tasks cannot be given arguments"},
        {"id":"d","text":"Redis refuses more than one message per second"}
      ], "correct": "b",
      "explanation": "Per-event tasks mean high worker/broker load and potential downstream overload. Batching collects events over a window and processes them together." }
] }
```

## Approaches compared

| Method | Pros | Cons | Use case |
| --- | --- | --- | --- |
| Immediate Celery tasks | Simple, real-time | High worker/broker load | Low volume or real-time-critical |
| Periodic batch (Celery Beat) | Simple, scheduled | Fixed intervals, may run empty | Acceptable latency, continuous load |
| DB buffer + batch | Durable, auditable, no new infra | Slower than Redis, adds DB load, needs row locking, cleanup logic | Persistence/audit required |
| **Redis buffer + timer flag + delayed task (chosen)** | Fast, scalable, minimal overhead | Needs Redis, fixed (configurable) delay | Efficient batching with flexible timing |
| In-memory app buffer | Simple, no deps | Lost on restart, breaks across multiple instances | Single-process only |
| Broker features (RabbitMQ TTL / DLX) | Offloads buffering to broker | Complex config, limited control, broker-specific | Already on RabbitMQ |
| Custom Celery task buffering | Integrated | Complex, not scalable | Small/experimental |
| External MQ / streaming (Kafka, SQS) | Enterprise scale, durable | Heavy infra and ops | Very high-volume distributed systems |
| Serverless scheduled function | Auto-scaling, managed | Vendor lock-in, variable latency | Cloud-native event-driven |

**Why Redis:** already in the stack; lists are fast in-memory buffers; TTL keys act as a distributed timer/lock to prevent duplicate triggers; `apply_async(countdown=...)` schedules the flush after the window; it fits the Celery ecosystem.

**If Redis must be avoided:** DB buffering plus a scheduled batch task is the simplest fallback. Keep window and size configurable, use row locking or transactions, and expect more DB load and a slower trigger response.

```knowledge-check
{ "questions": [
    { "id": "bs-n20-approaches-q1", "type": "mcq",
      "prompt": "Which approach is the right answer when the batch buffer must survive a restart and be auditable, and you do not want new infrastructure?",
      "options": [
        {"id":"a","text":"In-memory app buffer"},
        {"id":"b","text":"DB buffer plus a scheduled batch task, with row locking or transactions"},
        {"id":"c","text":"Serverless scheduled function"},
        {"id":"d","text":"Immediate Celery tasks"}
      ], "correct": "b",
      "explanation": "A DB buffer is durable and auditable with no new infra, at the cost of more DB load and slower trigger response. An in-memory buffer is lost on restart and breaks across instances." },
    { "id": "bs-n20-approaches-q2", "type": "mcq",
      "prompt": "What role does the TTL key play in the Redis buffer design?",
      "options": [
        {"id":"a","text":"It stores the events"},
        {"id":"b","text":"It acts as a distributed timer/lock so only one delayed flush is scheduled per window"},
        {"id":"c","text":"It encrypts the buffer"},
        {"id":"d","text":"It sets the Celery concurrency"}
      ], "correct": "b",
      "explanation": "The flag with TTL equal to the window marks that a flush is already scheduled, preventing duplicate triggers." }
] }
```

## Architecture

1. Push each event onto a Redis list.
2. If list length >= max batch size, trigger the batch immediately.
3. Else if no timer flag exists, set the flag (TTL = window) and schedule the batch task with `countdown=window`.
4. The batch task drains the list and processes everything in one go.

## Implementation

```py
import json
import redis
from celery import shared_task
from django.conf import settings

r = redis.Redis()

BUFFER_KEY = 'buffer:task_queue'
TIMER_FLAG = 'timer:task_queue'
MAX_BATCH_SIZE = getattr(settings, 'CELERY_BATCH_MAX_SIZE', 100)
BATCH_WINDOW_SECONDS = getattr(settings, 'CELERY_BATCH_WINDOW_SECONDS', 300)

@shared_task
def submit_task_to_buffer(data):
    r.rpush(BUFFER_KEY, json.dumps(data))
    buffer_len = r.llen(BUFFER_KEY)
    timer_exists = r.exists(TIMER_FLAG)

    if buffer_len >= MAX_BATCH_SIZE:
        r.delete(TIMER_FLAG)
        process_batch.apply_async()
    else:
        if not timer_exists:
            r.set(TIMER_FLAG, '1', ex=BATCH_WINDOW_SECONDS)
            process_batch.apply_async(countdown=BATCH_WINDOW_SECONDS)

@shared_task
def process_batch():
    tasks = []
    while True:
        raw = r.lpop(BUFFER_KEY)
        if raw is None:
            break
        tasks.append(json.loads(raw))

    if not tasks:
        return

    for task in tasks:
        process_task(task)
```

The window and max size come from Django settings (`CELERY_BATCH_WINDOW_SECONDS`, `CELERY_BATCH_MAX_SIZE`), which satisfies the "configurable" requirement.

```knowledge-check
{ "questions": [
    { "id": "bs-n20-impl-q1", "type": "mcq",
      "prompt": "In the implementation, what happens when the list length reaches MAX_BATCH_SIZE before the window ends?",
      "options": [
        {"id":"a","text":"The producer waits for the window to expire"},
        {"id":"b","text":"The timer flag is deleted and process_batch is queued immediately, without a countdown"},
        {"id":"c","text":"The oldest event is dropped"},
        {"id":"d","text":"An exception is raised"}
      ], "correct": "b",
      "explanation": "Hitting max size triggers an immediate flush; the flag is cleared so the next event can start a new window." }
] }
```

## Review notes: why that code is not fully safe

The original claimed "Redis atomic ops ensure concurrency safety", but this code is not fully safe:

- `exists` then `set` is check-then-act: two concurrent producers can both see no flag and schedule two delayed flushes. Fix: `r.set(TIMER_FLAG, '1', ex=BATCH_WINDOW_SECONDS, nx=True)` and schedule only if it returns true.
- Size-triggered flushes do not cancel the already-scheduled delayed task, so it later fires on an empty (or partial) buffer. Harmless given the empty-check, but count it in metrics.
- Draining with an `LPOP` loop while producers push means a batch has no fixed boundary. For a clean cut, atomically `RENAME` the list to a per-batch key (or `LPOP key count`, or `LRANGE` + `LTRIM` in a `MULTI`) and process that.
- Items popped then lost to a worker crash are gone. Pop into a processing list (`LMOVE`) and ack after success if loss matters.

```py
# the race-free scheduling decision
if r.set(TIMER_FLAG, '1', ex=BATCH_WINDOW_SECONDS, nx=True):
    process_batch.apply_async(countdown=BATCH_WINDOW_SECONDS)
```

```knowledge-check
{ "questions": [
    { "id": "bs-n20-review-q1", "type": "mcq",
      "prompt": "Two producers run `exists(TIMER_FLAG)` at the same moment, both get false, and both schedule a flush. What is the fix?",
      "options": [
        {"id":"a","text":"Add a sleep before the check"},
        {"id":"b","text":"Make it one atomic step: SET with nx=True and ex=window, scheduling only when it returns true"},
        {"id":"c","text":"Use a bigger Redis instance"},
        {"id":"d","text":"Lower the window to 1 second"}
      ], "correct": "b",
      "explanation": "exists then set is check-then-act. SET NX with expiry is a single atomic command, so exactly one producer wins the right to schedule." },
    { "id": "bs-n20-review-q2", "type": "mcq",
      "prompt": "A worker pops 100 items with LPOP and crashes before processing them. Which change prevents the loss?",
      "options": [
        {"id":"a","text":"Pop into a processing list with LMOVE and remove items only after success"},
        {"id":"b","text":"Use RPUSH instead of LPOP"},
        {"id":"c","text":"Delete the timer flag"},
        {"id":"d","text":"Nothing, Redis lists are durable by default"}
      ], "correct": "a",
      "explanation": "Moving items to a processing list lets a recovery job re-drive anything that was never acknowledged." }
] }
```

## Caveats and testing checklist

Caveats:
- Adds latency up to the batch window.
- Redis is in-memory, so data is lost on restart unless persistence is on (next section).
- Batch processing must be idempotent and handle partial failure.
- Log and monitor batch sizes and the trigger reason (time vs size).

Testing checklist:
- Flush after the window when count < max.
- Immediate flush at max size.
- Many concurrent submissions.
- Empty buffer and repeated batch runs.

Next steps noted at the time: batch-size/timing metrics, error handling plus retries, an optional manual-trigger endpoint, ops docs.

```knowledge-check
{ "questions": [
    { "id": "bs-n20-caveats-q1", "type": "mcq",
      "prompt": "Why must the batch processor be idempotent?",
      "options": [
        {"id":"a","text":"Because Redis lists forbid duplicates"},
        {"id":"b","text":"Because retries, redelivery and partial failure can run the same items more than once"},
        {"id":"c","text":"Because Celery only runs each task once"},
        {"id":"d","text":"Because batches are always size 1"}
      ], "correct": "b",
      "explanation": "Partial failure plus retry means some items can be processed twice; the handler must tolerate that." }
] }
```

## Redis persistence config for the buffer

The buffer is only as durable as Redis. Two mechanisms, set in `redis.conf`.

**RDB snapshots**, a periodic dataset dump:

```ini
save 900 1      # after 15 min if >=1 key changed
save 300 10     # after 5 min if >=10 keys changed
save 60 10000   # after 60 s if >=10,000 keys changed
dir /var/lib/redis
```

Add `save 60 1` for more frequent snapshots. Redis loads the latest dump on restart.

**AOF (append-only file)** logs every write:

```ini
appendonly yes
appendfilename "appendonly.aof"
appendfsync everysec          # always = safest/slowest, no = fastest/least safe
auto-aof-rewrite-percentage 100
auto-aof-rewrite-min-size 64mb
```

`everysec` is the usual durability/performance balance; auto-rewrite keeps the AOF compact. Restart Redis, then verify:

```bash
redis-cli CONFIG GET save
redis-cli CONFIG GET appendonly
redis-cli info persistence
# confirm dump.rdb / appendonly.aof exist, then simulate a restart
```

Recommended: run **RDB + AOF together** (RDB for fast restarts, AOF for durability), and alert on persistence errors. If persistence is still not enough, also write tasks to a durable DB table or MQ, keep processing idempotent so retries are safe, alert on task loss, and use Redis replication/failover for critical systems. For the RDB/AOF trade-off itself, see the persistence section of the Redis advanced patterns lesson; this adds the concrete config and verification.

```knowledge-check
{ "questions": [
    { "id": "bs-n20-persist-q1", "type": "mcq",
      "prompt": "Which setting is the usual durability/performance balance for AOF?",
      "options": [
        {"id":"a","text":"appendfsync always"},
        {"id":"b","text":"appendfsync everysec"},
        {"id":"c","text":"appendfsync no"},
        {"id":"d","text":"save 900 1"}
      ], "correct": "b",
      "explanation": "everysec loses at most about a second of writes on a crash without the per-write fsync cost of always; no is fastest but least safe." },
    { "id": "bs-n20-persist-q2", "type": "mcq",
      "prompt": "Why run RDB and AOF together?",
      "options": [
        {"id":"a","text":"RDB gives fast restarts, AOF gives a small data-loss window"},
        {"id":"b","text":"They are required by Celery"},
        {"id":"c","text":"AOF cannot be used alone"},
        {"id":"d","text":"RDB replaces replication"}
      ], "correct": "a",
      "explanation": "Snapshots restore quickly; the append log narrows what is lost between snapshots." }
] }
```

## Worked example: a 100,000-email campaign

**Q: How would you process a 100,000-email campaign without blocking users?**

- The API receives the request and returns immediately (202 Accepted, not a blocking 200).
- Store the job in the DB (durable, survives a worker crash).
- Push a task to the Celery queue.
- Worker(s) process emails in chunks (do not fan out 100K individual tasks; batch).
- Retry failures with backoff, cap the retry count, dead-letter after max retries.
- Track progress asynchronously (a job status endpoint or websocket push, not polling the email send itself).

```knowledge-check
{ "questions": [
    { "id": "bs-n20-email-q1", "type": "mcq",
      "prompt": "What should the API return for the campaign request, and what should it avoid doing?",
      "options": [
        {"id":"a","text":"202 Accepted immediately, with the job stored durably; it must not send 100K emails inline"},
        {"id":"b","text":"200 after all emails are sent"},
        {"id":"c","text":"500 until the queue is empty"},
        {"id":"d","text":"Enqueue 100K separate tasks inside the request"}
      ], "correct": "a",
      "explanation": "Return fast, persist the job, and let chunked workers do the sending with bounded retries and a dead-letter path." }
] }
```

## Key takeaways

- Batching = Redis list buffer + TTL flag + `apply_async(countdown=window)` + size trigger; window and size from settings.
- Guard the flag with `SET NX EX`, cut batches atomically (`RENAME`, `LPOP count`, or `LRANGE`+`LTRIM`), and use `LMOVE` when loss matters.
- Idempotent processing, metrics on trigger reason, and RDB+AOF persistence.
- For big fan-out jobs: 202, durable job row, chunked tasks, backoff with a cap, dead-letter, async progress.
