---
kind: lesson
id_key: 100-days/day-68/lesson
course: 100-days-of-devops
section: day-68-promql
section_title: "Day 68: PromQL"
section_position: 81
title: "Day 68: rate, sum by and histogram_quantile on saved data"
position: 0
estimated_minutes: 45
source:
  - original
lab:
  lab_type: terminal
  environment: mindforge/lab-obs:1
  max_duration: 50
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    D=/home/labuser/work/day-68
    mkdir -p "$D/queries" "$D/.orig"
    if [ ! -e "$D/.seeded" ]; then
      rm -rf "$D/.orig/data" "$D/data"
      # One hour of synthetic samples, one scrape every 15 s, written as an OpenMetrics file
      # and turned into a real TSDB block. a: steady traffic that drops at minute 30;
      # b: steady traffic whose errors and latency jump at minute 30.
      awk -v base=1748779200 'BEGIN{
       print "# TYPE http_requests counter"
       split("a:8080 b:8080", ins, " ")
       for (i=0;i<=240;i++) { ts=base+i*15
        for (k=1;k<=2;k++) { inst=ins[k]
         if (k==1) { c200=(i<=120)?148*i:148*120+78*(i-120); c500=2*i }
         else      { c200=(i<=120)?298*i:298*120+270*(i-120); c500=(i<=120)?2*i:2*120+30*(i-120) }
         printf "http_requests_total{job=\"api\",instance=\"%s\",code=\"200\"} %d %d\n", inst, c200, ts
         printf "http_requests_total{job=\"api\",instance=\"%s\",code=\"500\"} %d %d\n", inst, c500, ts } }
       print "# TYPE http_request_duration_seconds histogram"
       n=split("0.05 0.1 0.25 0.5 1 +Inf", le, " ")
       split("60 105 135 147 150 150", sa, " ")
       split("120 210 270 294 300 300", sb, " ")
       split("30 90 180 240 285 300", sc, " ")
       for (i=0;i<=240;i++) { ts=base+i*15
        for (k=1;k<=2;k++) { inst=ins[k]
         for (j=1;j<=n;j++) {
          if (k==1) v=sa[j]*i; else if (i<=120) v=sb[j]*i; else v=sb[j]*120+sc[j]*(i-120)
          printf "http_request_duration_seconds_bucket{job=\"api\",instance=\"%s\",le=\"%s\"} %d %d\n", inst, le[j], v, ts }
         tot=(k==1)?150*i:300*i
         printf "http_request_duration_seconds_count{job=\"api\",instance=\"%s\"} %d %d\n", inst, tot, ts
         printf "http_request_duration_seconds_sum{job=\"api\",instance=\"%s\"} %.2f %d\n", inst, tot*0.12, ts } }
       print "# EOF" }' > "$D/.orig/series.om"
      promtool tsdb create-blocks-from openmetrics "$D/.orig/series.om" "$D/.orig/data" >/dev/null
      cp -a "$D/.orig/data" "$D/data"
      touch "$D/.seeded"
    fi
    printf 'global:\n' > "$D/prometheus.yml"
    cat > "$D/start-prom.sh" <<'EOF'
    #!/bin/bash
    # Prometheus on the saved hour of data (June 1 2025, 12:00-13:00 UTC). Long retention keeps the old samples.
    cd /home/labuser/work/day-68
    exec prometheus --config.file=prometheus.yml --storage.tsdb.path=data \
      --storage.tsdb.retention.time=10y --web.listen-address=127.0.0.1:9090
    EOF
    chmod +x "$D/start-prom.sh"
  tasks:
  - id_key: rate
    title: Total request rate
    points: 25
    is_stateful: true
    description: |
      Write a PromQL expression to `/home/labuser/work/day-68/queries/q1-rate.promql` that returns the total number of requests per second handled across all instances and status codes, averaged over the previous 5 minutes. The result is a single value without labels.


      The checker evaluates your expression with the dataset's clock at two moments, `1748780400` (minute 20) and `1748782200` (minute 50), and compares the full result with the correct one.
    verification_script: |
      D=/home/labuser/work/day-68
      T=$(mktemp -d)
      cp -a "$D/.orig/data" "$T/data"; printf 'global:\n' > "$T/p.yml"
      prometheus --config.file="$T/p.yml" --storage.tsdb.path="$T/data" --storage.tsdb.retention.time=10y --web.listen-address=127.0.0.1:19068 >"$T/log" 2>&1 </dev/null &
      P=$!
      trap 'kill $P 2>/dev/null; wait $P 2>/dev/null; rm -rf "$T"' EXIT
      ready=
      for i in $(seq 1 60); do curl -sf -m 1 http://127.0.0.1:19068/-/ready >/dev/null 2>&1 && { ready=1; break; }; sleep 0.3; done
      [ -n "$ready" ] || exit 1
      ev() { # expr time -> normalised result or ERR
        curl -s -m 5 http://127.0.0.1:19068/api/v1/query --data-urlencode "query=$1" --data-urlencode "time=$2" |
          jq -c 'if .status=="success" then [.data.result[] | {m: .metric, v: ((.value[1]|tonumber)*1000000|round)}] | sort_by(.m|tostring) else "ERR" end' 2>/dev/null || echo ERR
      }
      chk() { # file required-regex reference-expression
        f="$D/queries/$1"; [ -s "$f" ] || return 1
        e=$(grep -v '^[[:space:]]*#' "$f" | tr '\n' ' ')
        grep -qE "$2" <<<"$e" || return 1
        nonempty=
        for t in 1748780400 1748782200; do
          got=$(ev "$e" $t); want=$(ev "$3" $t)
          [ "$want" != '"ERR"' ] && [ "$got" = "$want" ] || return 1
          [ "$want" != "[]" ] && nonempty=1
        done
        [ -n "$nonempty" ]
      }
      chk q1-rate.promql 'rate\(.*http_requests_total' 'sum(rate(http_requests_total[5m]))'
    hint_context: |
      Hint 1: The counter is `http_requests_total`. A counter is only useful through `rate(counter[window])`, which gives the per-second increase over a range window.
      Hint 2: `rate()` keeps every label, so you get one series per instance and code. An aggregation such as `sum(...)` merges them into one value.
      Hint 3: `sum(rate(http_requests_total[5m]))`. Try it first: `./start-prom.sh > prom.log 2>&1 &` then `curl -s localhost:9090/api/v1/query --data-urlencode 'query=...' --data-urlencode time=1748780400 | jq`.
    explanation_context: |
      `rate(x[5m])` takes the first and last samples in the window, corrects for counter resets and divides by the time between them. It must wrap the counter, then you aggregate: `sum(rate(x[5m]))`, never `rate(sum(x)[5m])`. The traffic drops at minute 30, so a constant or a rate over the wrong window gives wrong answers at one of the two checked times.
    solution_script: |
      cat > /home/labuser/work/day-68/queries/q1-rate.promql <<'EOF'
      sum(rate(http_requests_total[5m]))
      EOF
  - id_key: sum-by
    title: Errors per instance
    points: 25
    is_stateful: true
    description: |
      Write to `/home/labuser/work/day-68/queries/q2-errors.promql` an expression that returns the per-second rate of requests with status code `500` for each instance, as one series per `instance` label and no other labels.


      The checker evaluates your expression with the dataset's clock at two moments, `1748780400` (minute 20) and `1748782200` (minute 50), and compares the full result with the correct one.
    verification_script: |
      D=/home/labuser/work/day-68
      T=$(mktemp -d)
      cp -a "$D/.orig/data" "$T/data"; printf 'global:\n' > "$T/p.yml"
      prometheus --config.file="$T/p.yml" --storage.tsdb.path="$T/data" --storage.tsdb.retention.time=10y --web.listen-address=127.0.0.1:19068 >"$T/log" 2>&1 </dev/null &
      P=$!
      trap 'kill $P 2>/dev/null; wait $P 2>/dev/null; rm -rf "$T"' EXIT
      ready=
      for i in $(seq 1 60); do curl -sf -m 1 http://127.0.0.1:19068/-/ready >/dev/null 2>&1 && { ready=1; break; }; sleep 0.3; done
      [ -n "$ready" ] || exit 1
      ev() { # expr time -> normalised result or ERR
        curl -s -m 5 http://127.0.0.1:19068/api/v1/query --data-urlencode "query=$1" --data-urlencode "time=$2" |
          jq -c 'if .status=="success" then [.data.result[] | {m: .metric, v: ((.value[1]|tonumber)*1000000|round)}] | sort_by(.m|tostring) else "ERR" end' 2>/dev/null || echo ERR
      }
      chk() { # file required-regex reference-expression
        f="$D/queries/$1"; [ -s "$f" ] || return 1
        e=$(grep -v '^[[:space:]]*#' "$f" | tr '\n' ' ')
        grep -qE "$2" <<<"$e" || return 1
        nonempty=
        for t in 1748780400 1748782200; do
          got=$(ev "$e" $t); want=$(ev "$3" $t)
          [ "$want" != '"ERR"' ] && [ "$got" = "$want" ] || return 1
          [ "$want" != "[]" ] && nonempty=1
        done
        [ -n "$nonempty" ]
      }
      chk q2-errors.promql 'sum.*(by|without).*instance|instance.*sum' 'sum by (instance) (rate(http_requests_total{code="500"}[5m]))'
    hint_context: |
      Hint 1: Select the error series with a label matcher inside the selector: `http_requests_total{code="500"}`. Then take its `rate`.
      Hint 2: `sum by (instance) (...)` keeps only the `instance` label; `sum without (code)` would keep `job` as well.
      Hint 3: `sum by (instance) (rate(http_requests_total{code="500"}[5m]))`.
    explanation_context: |
      Aggregation operators (`sum`, `avg`, `max`, `count`) take `by (labels)` to keep those labels and drop the rest, or `without (labels)` to drop those and keep the rest. Picking `by` makes the output labels explicit and stable. The check compares the label sets too, so `without (code)` fails because `job` is still there.
    solution_script: |
      cat > /home/labuser/work/day-68/queries/q2-errors.promql <<'EOF'
      sum by (instance) (rate(http_requests_total{code="500"}[5m]))
      EOF
  - id_key: ratio
    title: Instances above a 1% error ratio
    points: 25
    is_stateful: true
    description: |
      Write to `/home/labuser/work/day-68/queries/q3-ratio.promql` an expression that returns, for each instance whose share of 500 responses is above 1% of its requests (over 5 minutes), that instance with the ratio as a number (0.02 = 2%). Instances at or below 1% must be absent from the result.


      The checker evaluates your expression with the dataset's clock at two moments, `1748780400` (minute 20) and `1748782200` (minute 50), and compares the full result with the correct one.
    verification_script: |
      D=/home/labuser/work/day-68
      T=$(mktemp -d)
      cp -a "$D/.orig/data" "$T/data"; printf 'global:\n' > "$T/p.yml"
      prometheus --config.file="$T/p.yml" --storage.tsdb.path="$T/data" --storage.tsdb.retention.time=10y --web.listen-address=127.0.0.1:19068 >"$T/log" 2>&1 </dev/null &
      P=$!
      trap 'kill $P 2>/dev/null; wait $P 2>/dev/null; rm -rf "$T"' EXIT
      ready=
      for i in $(seq 1 60); do curl -sf -m 1 http://127.0.0.1:19068/-/ready >/dev/null 2>&1 && { ready=1; break; }; sleep 0.3; done
      [ -n "$ready" ] || exit 1
      ev() { # expr time -> normalised result or ERR
        curl -s -m 5 http://127.0.0.1:19068/api/v1/query --data-urlencode "query=$1" --data-urlencode "time=$2" |
          jq -c 'if .status=="success" then [.data.result[] | {m: .metric, v: ((.value[1]|tonumber)*1000000|round)}] | sort_by(.m|tostring) else "ERR" end' 2>/dev/null || echo ERR
      }
      chk() { # file required-regex reference-expression
        f="$D/queries/$1"; [ -s "$f" ] || return 1
        e=$(grep -v '^[[:space:]]*#' "$f" | tr '\n' ' ')
        grep -qE "$2" <<<"$e" || return 1
        nonempty=
        for t in 1748780400 1748782200; do
          got=$(ev "$e" $t); want=$(ev "$3" $t)
          [ "$want" != '"ERR"' ] && [ "$got" = "$want" ] || return 1
          [ "$want" != "[]" ] && nonempty=1
        done
        [ -n "$nonempty" ]
      }
      chk q3-ratio.promql '/' 'sum by (instance) (rate(http_requests_total{code="500"}[5m])) / sum by (instance) (rate(http_requests_total[5m])) > 0.01'
    hint_context: |
      Hint 1: Divide the error rate by the total rate. Both sides need the same labels, so aggregate both with `sum by (instance)`.
      Hint 2: A comparison operator between a vector and a number filters: `expr > 0.01` keeps only the elements for which it is true and returns their value.
      Hint 3: `sum by (instance) (rate(http_requests_total{code="500"}[5m])) / sum by (instance) (rate(http_requests_total[5m])) > 0.01`.
    explanation_context: |
      Binary operators match series with identical label sets, so aggregating both sides to the same labels makes the division line up. Comparing against a constant is the form every alert rule uses: the series that remain are the ones that are 'firing'. At minute 20 only instance a is above 1%, at minute 50 both are, so neither a fixed list nor a single threshold copy works.
    solution_script: |
      cat > /home/labuser/work/day-68/queries/q3-ratio.promql <<'EOF'
      sum by (instance) (rate(http_requests_total{code="500"}[5m])) / sum by (instance) (rate(http_requests_total[5m])) > 0.01
      EOF
  - id_key: quantile
    title: 95th percentile latency
    points: 25
    is_stateful: true
    description: |
      Write to `/home/labuser/work/day-68/queries/q4-p95.promql` an expression for the 95th percentile of request latency across all instances over the previous 5 minutes, in seconds, from the histogram `http_request_duration_seconds`.


      The checker evaluates your expression with the dataset's clock at two moments, `1748780400` (minute 20) and `1748782200` (minute 50), and compares the full result with the correct one.
    verification_script: |
      D=/home/labuser/work/day-68
      T=$(mktemp -d)
      cp -a "$D/.orig/data" "$T/data"; printf 'global:\n' > "$T/p.yml"
      prometheus --config.file="$T/p.yml" --storage.tsdb.path="$T/data" --storage.tsdb.retention.time=10y --web.listen-address=127.0.0.1:19068 >"$T/log" 2>&1 </dev/null &
      P=$!
      trap 'kill $P 2>/dev/null; wait $P 2>/dev/null; rm -rf "$T"' EXIT
      ready=
      for i in $(seq 1 60); do curl -sf -m 1 http://127.0.0.1:19068/-/ready >/dev/null 2>&1 && { ready=1; break; }; sleep 0.3; done
      [ -n "$ready" ] || exit 1
      ev() { # expr time -> normalised result or ERR
        curl -s -m 5 http://127.0.0.1:19068/api/v1/query --data-urlencode "query=$1" --data-urlencode "time=$2" |
          jq -c 'if .status=="success" then [.data.result[] | {m: .metric, v: ((.value[1]|tonumber)*1000000|round)}] | sort_by(.m|tostring) else "ERR" end' 2>/dev/null || echo ERR
      }
      chk() { # file required-regex reference-expression
        f="$D/queries/$1"; [ -s "$f" ] || return 1
        e=$(grep -v '^[[:space:]]*#' "$f" | tr '\n' ' ')
        grep -qE "$2" <<<"$e" || return 1
        nonempty=
        for t in 1748780400 1748782200; do
          got=$(ev "$e" $t); want=$(ev "$3" $t)
          [ "$want" != '"ERR"' ] && [ "$got" = "$want" ] || return 1
          [ "$want" != "[]" ] && nonempty=1
        done
        [ -n "$nonempty" ]
      }
      chk q4-p95.promql 'histogram_quantile\(' 'histogram_quantile(0.95, sum by (le) (rate(http_request_duration_seconds_bucket[5m])))'
    hint_context: |
      Hint 1: Quantiles come from the `_bucket` series with `histogram_quantile(0.95, <buckets>)`. The buckets must be rates, not raw counters.
      Hint 2: The aggregation must keep the `le` label, otherwise the buckets cannot be reassembled: `sum by (le) (rate(..._bucket[5m]))`.
      Hint 3: `histogram_quantile(0.95, sum by (le) (rate(http_request_duration_seconds_bucket[5m])))`.
    explanation_context: |
      `histogram_quantile` interpolates linearly inside the bucket where the quantile falls, so its precision is set by your bucket boundaries; an estimate can be off by up to a bucket width. Percentiles cannot be averaged across instances, but bucket counters can be summed first, which is why you aggregate `by (le)` and take the quantile last. Latency doubled on one instance at minute 30, so the p95 differs between the two checked times.
    solution_script: |
      cat > /home/labuser/work/day-68/queries/q4-p95.promql <<'EOF'
      histogram_quantile(0.95, sum by (le) (rate(http_request_duration_seconds_bucket[5m])))
      EOF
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
