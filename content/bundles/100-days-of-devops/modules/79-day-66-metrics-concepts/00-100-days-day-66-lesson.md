---
kind: lesson
stable_key: 100-days/day-66/lesson
course: 100-days-of-devops
section: day-66-metrics-concepts
section_title: 'Day 66: Metrics concepts'
section_position: 79
section_group: 'Block 7: Observability (days 66 to 75)'
title: 'Day 66: Counters, gauges, histograms and the exposition format'
estimated_minutes: 40
source:
  - original
---

Before any dashboard or alert, there is a number that something exposes and something else collects. Today you write that number the way every exporter does, serve it over HTTP, and learn why counters are only useful as rates.

## Metrics are numbers with labels

A metric is a name, a set of labels and a value that changes over time. Each distinct label combination is its own time series, so `app_requests_total{method="GET"}` and `app_requests_total{method="POST"}` are two series of one metric. Labels are for dimensions you will want to filter or sum by (method, status code, region); a label with unbounded values such as a user ID creates a new series per value and will exhaust memory.

Prometheus collects metrics by pulling a plain-text page, normally at `/metrics`. The format is line oriented:

```
# HELP app_queue_depth Jobs waiting in the queue.
# TYPE app_queue_depth gauge
app_queue_depth 4
app_requests_total{method="GET"} 120
```

`# TYPE` is one of `counter`, `gauge`, `histogram` or `summary`. `promtool check metrics` reads this format from standard input and reports malformed lines and naming problems. Create `www/metrics` with the two metrics described in the task.

[[lab-task:1]]

## Serving the page

An exporter is a small HTTP server that renders this text on request. For a lab, any static file server will do, because the format is only text. Python ships one.

```bash
python3 -m http.server 8066 --bind 127.0.0.1 --directory www >/dev/null 2>&1 &
curl -s http://127.0.0.1:8066/metrics
```

The trailing `&` backgrounds the server and the redirects stop it from writing into your terminal. Real exporters add one thing a static file cannot: the values change as the program runs. In this course the pages stay constant on purpose so that checks are deterministic.

[[lab-task:2]]

## Counter, gauge, histogram

A **counter** only increases (requests served, bytes sent, errors); a restart resets it to zero. A **gauge** goes up and down (queue depth, memory in use, temperature). A **histogram** records how many observations fell at or below each of several upper bounds, `le`, so latency distributions can be summarised later without keeping every request.

A histogram is exposed as cumulative bucket counters plus a running total: `name_bucket{le="0.5"}` counts everything up to half a second, the `le="+Inf"` bucket counts everything, `name_sum` adds up all observed values and `name_count` is the number of observations. Dividing `_sum` by `_count` over a window gives the mean; the buckets give quantiles such as the 95th percentile (day 68). Choose a type by asking whether the value can fall: if not, it is a counter.

[[lab-task:3]]

## Counters need rates

The current value of a counter depends on when the process started, so it cannot be compared across instances or restarts. The meaningful quantity is its growth: the increase between two scrapes divided by the time between them. When the second value is smaller than the first, the process restarted; Prometheus then assumes the counter restarted from zero, so the increase since the last scrape is the new value. `rate()` in PromQL automates this over any window; here you do it by hand once so that you know what it does.

[[lab-task:4]]

```knowledge-check
{ "questions": [
  { "id": "d66-q1", "type": "mcq",
    "prompt": "You want to track the number of jobs currently waiting in a queue. Which metric type fits?",
    "options": [
      {"id": "a", "text": "Gauge, because the value can go up and down"},
      {"id": "b", "text": "Counter, because jobs are counted"},
      {"id": "c", "text": "Histogram, because it is a number"},
      {"id": "d", "text": "Any type; they only differ in colour on a dashboard"}
    ],
    "correct": "a",
    "explanation": "A counter can only grow (or reset to zero on restart), which would lose every drop in the queue. A value that moves both ways is a gauge." },
  { "id": "d66-q2", "type": "mcq",
    "prompt": "Why is putting a user ID in a metric label a bad idea?",
    "options": [
      {"id": "a", "text": "Every distinct ID creates a new time series, so memory and storage grow without bound"},
      {"id": "b", "text": "Labels may only contain numbers"},
      {"id": "c", "text": "Prometheus ignores labels with more than five values"},
      {"id": "d", "text": "It makes counters decrease"}
    ],
    "correct": "a",
    "explanation": "Series count is the product of label values. Keep labels to bounded dimensions and put per-user detail in logs or traces." }
] }
```
