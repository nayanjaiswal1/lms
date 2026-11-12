---
kind: lesson
id_key: interview-prep-45/note-celery-interview-gaps
course: interview-prep-45
section: backend-django
section_title: "Django"
section_position: 7
section_group: "Backend"
title: "Notes: Celery Interview Gaps (apply_async, Time Limits, Brokers, Monitoring)"
position: 45
estimated_minutes: 12
source:
    - interview-bank/04-django-drf-fastapi.md
---

The Celery background-workers lesson already covers broker vs backend, idempotency, `acks_late`, `worker_prefetch_multiplier`, retries, chain/group/chord, queue routing and Beat. This note adds only the interview points it leaves out.

## delay vs apply_async

```text
task.delay(1)                       # shortcut
task.apply_async(args=[1])          # equivalent, but configurable
```

`apply_async` adds `countdown`, `eta`, `expires`, `priority` and `routing`. `delay` is the simple case; `apply_async` is the configurable one.

```knowledge-check
{ "questions": [
  { "id": "ip45-dj-cel-q1", "type": "mcq", "prompt": "You need a task to run in 10 minutes and be dropped if not started within an hour. Which call?",
    "options": [
      {"id":"a","text":"task.delay(1)"},
      {"id":"b","text":"task.apply_async(args=[1], countdown=600, expires=3600)"},
      {"id":"c","text":"time.sleep(600) then delay"},
      {"id":"d","text":"task.run()"}
    ], "correct": "b",
    "explanation": "delay takes only task arguments; scheduling options need apply_async." }
] }
```

## Soft vs hard time limits

- `task_soft_time_limit` raises `SoftTimeLimitExceeded` inside the task, so it can be caught and cleaned up.
- `task_time_limit` is the hard kill.

Together they guard against runaway or long-running tasks.

```knowledge-check
{ "questions": [
  { "id": "ip45-dj-cel-q2", "type": "mcq", "prompt": "What distinguishes task_soft_time_limit from task_time_limit?",
    "options": [
      {"id":"a","text":"Nothing"},
      {"id":"b","text":"Soft raises a catchable exception inside the task; hard kills it"},
      {"id":"c","text":"Soft applies to the broker only"},
      {"id":"d","text":"Hard is catchable, soft is not"}
    ], "correct": "b",
    "explanation": "Use soft to clean up gracefully; hard is the backstop." }
] }
```

## Redis vs RabbitMQ as broker

| Redis | RabbitMQ |
|---|---|
| Easy setup, very fast | More complex, very reliable |
| Less durable | Highly durable |
| Simple routing | Advanced routing |

Redis for simplicity, RabbitMQ when message durability is critical.

```knowledge-check
{ "questions": [
  { "id": "ip45-dj-cel-q3", "type": "mcq", "prompt": "Losing queued messages on a broker restart is unacceptable. Which broker fits better?",
    "options": [
      {"id":"a","text":"Redis, always"},
      {"id":"b","text":"RabbitMQ, for durability and advanced routing"},
      {"id":"c","text":"Neither"},
      {"id":"d","text":"The result backend"}
    ], "correct": "b",
    "explanation": "RabbitMQ is more durable; Redis wins on simplicity and speed." }
] }
```

## Queue isolation and monitoring

Isolate workloads on separate queues so a slow task type (PDF generation) cannot starve a fast one (emails). Monitor with Flower, Prometheus/Grafana and Sentry; track queue length, failure and retry rates, worker memory and task duration. Without monitoring, Celery is a black box.

"Beat schedules, workers execute": Beat only enqueues recurring tasks onto the broker.

```knowledge-check
{ "questions": [
  { "id": "ip45-dj-cel-q4", "type": "mcq", "prompt": "Slow PDF tasks delay password-reset emails. Best fix?",
    "options": [
      {"id":"a","text":"More retries"},
      {"id":"b","text":"Route them to separate queues with dedicated workers"},
      {"id":"c","text":"Increase prefetch"},
      {"id":"d","text":"Run PDFs in the request"}
    ], "correct": "b",
    "explanation": "Queue isolation keeps fast work from waiting behind slow work." }
] }
```

## Key takeaways

Celery in one sentence: Django publishes tasks to a broker, workers execute them in the background, results land in a backend. Reliability comes from late acknowledgement (at-least-once delivery), idempotent tasks, retries with backoff, Beat scheduling and per-queue routing, plus monitoring. Broker is for message transport, backend is for result persistence.

```knowledge-check
{ "questions": [
  { "id": "ip45-dj-cel-q5", "type": "mcq", "prompt": "Broker vs result backend:",
    "options": [
      {"id":"a","text":"Broker delivers tasks to workers; backend stores results after execution"},
      {"id":"b","text":"They are the same"},
      {"id":"c","text":"Backend delivers tasks"},
      {"id":"d","text":"Broker stores results"}
    ], "correct": "a",
    "explanation": "Transport versus persistence." }
] }
```
