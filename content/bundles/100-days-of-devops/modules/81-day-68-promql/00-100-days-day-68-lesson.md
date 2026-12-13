---
kind: lesson
stable_key: 100-days/day-68/lesson
course: 100-days-of-devops
section: day-68-promql
section_title: 'Day 68: PromQL'
section_position: 81
section_group: 'Block 7: Observability (days 66 to 75)'
title: 'Day 68: rate, sum by and histogram_quantile on saved data'
estimated_minutes: 45
source:
  - original
---

A metric is only as useful as the questions you can ask it. PromQL is Prometheus's query language, designed for time series: selecting them by label, turning counters into rates, aggregating across instances and estimating quantiles from histograms. Today you write four real queries against one hour of saved traffic.

## The dataset

The setup built a real Prometheus storage block with 20 series, one scrape every 15 s, covering 12:00 to 13:00 UTC on 1 June 2025. Two instances (`a:8080` and `b:8080`) of the job `api` expose a counter `http_requests_total{code="200"|"500"}` and a histogram `http_request_duration_seconds`. At minute 30 traffic on `a` drops, and `b` starts returning many more errors and slower responses. Because the samples are old, ask questions about a chosen moment: add `time=<unix seconds>` to the query API. Start the server and try:

```bash
./start-prom.sh > prom.log 2>&1 &
curl -s localhost:9090/api/v1/query --data-urlencode 'query=http_requests_total' --data-urlencode time=1748780400 | jq '.data.result | length'
```

Your queries go into files under `queries/`. The checker runs them against its own copy of the data at minute 20 (`1748780400`) and minute 50 (`1748782200`), so each answer must be right for the changing traffic, not a copied number.

## rate and aggregation

A selector such as `http_requests_total{code="500"}` returns one series per label combination. `rate(v[5m])` is applied to a range vector (`[5m]`) of a counter and returns the per-second increase averaged over the window, handling restarts. Aggregations collapse series: `sum`, `avg`, `min`, `max`, `count`, optionally `by (label, ...)` to keep only those labels or `without (label, ...)` to drop them. The order is always: `rate` first (per series), then aggregate.

[[lab-task:1]]

## Grouping with by

`sum by (instance) (rate(...))` returns one value per instance and removes every other label, which is how you answer "which instance?" questions. Choose `by` when you know the labels you want, and `without` when you want to drop one noisy label and keep the rest.

[[lab-task:2]]

## Ratios and thresholds

Dividing two vectors matches series with identical label sets, so both sides need the same aggregation. A comparison with a number (`> 0.01`) filters the vector to the series where it holds. The error ratio, errors divided by requests, is the most common signal in alerting, because it is independent of traffic volume.

[[lab-task:3]]

## Quantiles from histograms

The buckets of a histogram are counters. Take their `rate`, sum them while keeping `le`, then ask `histogram_quantile(0.95, ...)`. The answer is an estimate located by interpolating inside one bucket, so it can never be more precise than your bucket layout. Averages hide slow requests; quantiles show them. `rate(x_sum[5m]) / rate(x_count[5m])` still gives the mean if you need it.

[[lab-task:4]]

```knowledge-check
{ "questions": [
  { "id": "d68-q1", "type": "mcq",
    "prompt": "You want the request rate per second for the whole fleet. Which expression is correct?",
    "options": [
      {"id": "a", "text": "sum(rate(http_requests_total[5m]))"},
      {"id": "b", "text": "rate(sum(http_requests_total)[5m])"},
      {"id": "c", "text": "sum(http_requests_total)"},
      {"id": "d", "text": "rate(http_requests_total)"}
    ],
    "correct": "a",
    "explanation": "rate() needs a range vector and must be applied to each counter first, because summing counters before rate hides restarts of single instances. Then sum the rates." },
  { "id": "d68-q2", "type": "mcq",
    "prompt": "Why does a latency query use sum by (le) inside histogram_quantile?",
    "options": [
      {"id": "a", "text": "The quantile is computed from the buckets, so the le label must survive the aggregation"},
      {"id": "b", "text": "le means less than or equal and filters out slow requests"},
      {"id": "c", "text": "It makes the query faster only"},
      {"id": "d", "text": "histogram_quantile needs a gauge"}
    ],
    "correct": "a",
    "explanation": "Without le the buckets merge into one number and no distribution is left to interpolate." }
] }
```
