---
kind: lesson
stable_key: 100-days/day-97/lesson
course: 100-days-of-devops
section: day-97-capacity-load
section_title: 'Day 97: Capacity and load testing'
section_position: 116
section_group: 'Block 10: Reliability and capstone (days 93 to 100)'
title: 'Day 97: Load test, find the knee, plan the capacity'
estimated_minutes: 50
source:
  - original
---

"Will it hold?" is a question you can answer with a measurement instead of a guess. Today you load test a small service, find the point where it stops scaling, and turn the result into a number of instances. Everything happens in `/home/labuser/work/day-97/`; the service under test runs on `http://127.0.0.1:18970/`.

## Measure: concurrency, throughput and percentiles

A load test fires requests and records how fast the service answers. Two knobs matter. **Concurrency** is how many requests are in flight at once; **throughput** (requests per second) is what the service completes. You vary concurrency and watch what throughput and latency do. Report **percentiles** (p50, p95, p99), not averages: an average hides the slow tail that users actually feel and that causes timeouts.

```bash
ab -q -n 200 -c 4 http://127.0.0.1:18970/
# Requests per second:  ...
#   95%    ...   <- 95th percentile latency in ms
```

A few rules of thumb: send enough requests for a stable number (hundreds at least), keep everything else constant between levels, test against something production-like (a test against an empty cache or a single small host teaches little), and generate the load from a different machine when you can, because the load generator has limits too.

[[lab-task:1]]

## Saturation and the knee

Plot throughput against concurrency. At first it rises almost linearly: every extra request in flight is served in parallel. Then one resource saturates (CPU, a worker pool, a database connection pool, a disk) and the curve flattens. Past that point latency climbs, because extra requests only wait in a queue. Little's law ties it together: the number of requests in the system equals throughput times the time each one spends there, so when throughput is capped, more concurrency can only mean more waiting.

```text
concurrency   1    2    4    8    16
throughput   25   50  100  100   100      <- flat after 4: the knee
p95 (ms)     41   42   45   85   170      <- keeps growing
```

The knee is the efficient operating point: the least load that gets the full throughput. Finding which resource saturates tells you what to scale or fix.

[[lab-task:2]]

## From measurement to a plan

Divide the demand by the capacity you can safely use. Safe capacity is below the maximum: leave **headroom** for spikes, for losing one instance, and for deploys that take instances out of rotation. A common rule is to plan to run at 60 to 70 percent of the measured maximum.

```text
instances = ceil( peak demand / (headroom factor * capacity of one instance) )
```

Write the assumptions down with the number (what was measured, on what hardware, with what data) so the plan can be redone when the service changes. Then verify the plan with a test at the planned size, because components shared by all instances, such as the database, are often the real limit.

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d97-q1", "type": "mcq",
    "prompt": "Throughput stays flat as concurrency doubles from 8 to 16 while the 95th percentile latency doubles. What does that mean?",
    "options": [
      {"id": "a", "text": "The service is saturated: extra requests only queue, so you are past the knee"},
      {"id": "b", "text": "The service scales perfectly"},
      {"id": "c", "text": "The load generator is broken and the test is invalid"},
      {"id": "d", "text": "The network has been upgraded"}
    ],
    "correct": "a",
    "explanation": "Constant throughput with growing latency is the signature of saturation. The queue grows, and by Little's law the time in the system grows with it." },
  { "id": "d97-q2", "type": "mcq",
    "prompt": "A team plans capacity to run each instance at 100 percent of its measured maximum at peak. What is the main risk?",
    "options": [
      {"id": "a", "text": "There is no room for spikes, a failed instance or a deploy, so any disturbance pushes the system into queueing and timeouts"},
      {"id": "b", "text": "The instances will be idle"},
      {"id": "c", "text": "The measurement was too accurate"},
      {"id": "d", "text": "Nothing, the maximum is a safe level"}
    ],
    "correct": "a",
    "explanation": "At the maximum, any extra load becomes queueing. Headroom is what absorbs the unexpected without users noticing." }
] }
```
