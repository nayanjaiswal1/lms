---
kind: lesson
stable_key: 100-days/day-99/lesson
course: 100-days-of-devops
section: day-99-capstone-deploy
section_title: 'Day 99: Capstone, deploy and observe'
section_position: 118
section_group: 'Block 10: Reliability and capstone (days 93 to 100)'
title: 'Day 99: Capstone part 2, deploy safely and watch the service'
estimated_minutes: 60
source:
  - original
---

Yesterday you built the pipeline. Today the artifact meets production. You will write the deployment (with automatic rollback) and a monitor, so that the service can be released safely and its health can be judged by a script instead of by a feeling. The environment is seeded with yesterday's project; work in `/home/labuser/work/day-99/`.

## Deploying a release

A release is one directory per version under `releases/`, and a symlink `current` that points at the live one. A deploy unpacks the new version next to the old one, switches the symlink atomically, restarts the process, and then **proves the new version is the one answering**: a `200` on `/healthz` is not enough if the old process might still hold the port, so also compare `/version`.

```text
releases/1.0.0/   releases/1.1.0/        current -> releases/1.1.0
run/app.pid       logs/app.log           app.env (PORT=18990)
```

Configuration comes from the environment (`app.env`), never from the artifact, so the same artifact runs everywhere. Start the process in the background with its output going to a log, record its pid so the next deploy can stop exactly that process, and keep old releases: they are your rollback.

```bash
(cd current; nohup python3 main.py >> "$root/logs/app.log" 2>&1 < /dev/null & echo $! > "$root/run/app.pid")
```

[[lab-task:1]]

## Health gates and automatic rollback

Every deploy can fail: the new version crashes at start, or starts and answers errors. A **health gate** turns that into a controlled outcome. After starting, wait (with a timeout) for the service to be healthy; if it does not become healthy, stop it, point `current` back at the previous release, start that, wait for health again, and report the failure with a non-zero exit so the pipeline stops. Detect a crashed process directly instead of waiting for the full timeout.

```text
deploy 5.0.0 -> start -> process died      -> rollback to 4.1.0 -> healthy -> exit 1
deploy 5.0.1 -> start -> /healthz is 500   -> timeout -> rollback to 4.1.0 -> healthy -> exit 1
```

Keep the failed release on disk so someone can study it later (day 100). This is what Kubernetes does with a `Deployment` and a readiness probe: a rolling update halts when new pods do not become ready.

[[lab-task:2]]

## Observe: from metrics to an alert

A running service must report on itself. Prometheus style text (`name value`, one per line) is the simplest format: counters that only go up. A **ratio** of two counters, errors over requests, is a symptom based signal: it says what users experience. Turn it into a decision with thresholds: a **warning** to look at during the day and a **critical** that pages someone.

```text
app_requests_total 1200
app_errors_total 18          ->  1.50 percent  ->  WARNING
```

Monitoring scripts use a simple contract (the Nagios convention): exit 0 OK, 1 warning, 2 critical, 3 unknown. `UNKNOWN` deserves care: when the monitor cannot read the data it must say so, never print OK, or a broken monitor looks like a healthy system.

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d99-q1", "type": "mcq",
    "prompt": "After a deploy the health check on port 8000 returns 200, but it is the old process still holding the port because the new one failed to bind. What guards against this mistake?",
    "options": [
      {"id": "a", "text": "Check that /version reports the new version as well as /healthz being 200, and watch the new process"},
      {"id": "b", "text": "Trust any 200 from /healthz"},
      {"id": "c", "text": "Wait a fixed ten seconds and assume it worked"},
      {"id": "d", "text": "Restart the machine"}
    ],
    "correct": "a",
    "explanation": "A generic 200 only proves that something answers. Comparing the version proves the right release answers, and checking the new process catches a failed start." },
  { "id": "d99-q2", "type": "mcq",
    "prompt": "A monitoring script cannot reach the metrics endpoint. What should it report?",
    "options": [
      {"id": "a", "text": "UNKNOWN (exit 3): a monitor that cannot see must not claim the system is fine"},
      {"id": "b", "text": "OK, because there are no errors to count"},
      {"id": "c", "text": "CRITICAL, always"},
      {"id": "d", "text": "Nothing; it should exit silently with 0"}
    ],
    "correct": "a",
    "explanation": "Missing data is not good news. Reporting UNKNOWN keeps a broken monitor from hiding a real outage." }
] }
```
