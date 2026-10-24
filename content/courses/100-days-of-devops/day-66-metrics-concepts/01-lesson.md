---
kind: lesson
id_key: 100-days/day-66/lesson
course: 100-days-of-devops
section: day-66-metrics-concepts
section_title: "Day 66: Metrics concepts"
section_position: 79
title: "Day 66: Counters, gauges, histograms and the exposition format"
position: 0
estimated_minutes: 40
source:
  - original
lab:
  lab_type: terminal
  environment: mindforge/lab-obs:1
  max_duration: 45
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    D=/home/labuser/work/day-66
    mkdir -p "$D/www" "$D/snapshots" "$D/.orig"
    if [ ! -e "$D/.seeded" ]; then
      r() { od -An -N2 -tu2 /dev/urandom | tr -d ' \n'; }
      eu1=$((1000 + $(r) % 1000)); eu2=$((eu1 + 30 * (10 + $(r) % 30)))
      us1=$((5000 + $(r) % 1000)); us2=$((15 * (2 + $(r) % 20)))
      for t in 1 2; do
        ts=$((1700000000 + (t - 1) * 30))
        e=$eu1; u=$us1; [ "$t" = 2 ] && { e=$eu2; u=$us2; }
        printf '# TYPE shop_orders_total counter\nshop_orders_total{region="eu"} %s\nshop_orders_total{region="us"} %s\n' "$e" "$u" > "$D/snapshots/scrape-$t.prom"
        printf '%s\n' "$ts" > "$D/snapshots/scrape-$t.time"
      done
      cp -a "$D/snapshots" "$D/.orig/snapshots"
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: exposition
    title: Write a metrics page in the exposition format
    points: 25
    is_stateful: true
    description: |
      In `/home/labuser/work/day-66/www/metrics` (the directory `www` exists) write a metrics page in the Prometheus text format with two metrics: a counter `app_requests_total` with two series, `method="GET"` and `method="POST"`, and a gauge `app_queue_depth` with one series. Every metric needs a `# HELP` and a `# TYPE` line and a numeric value. The file must pass `promtool check metrics`.
    verification_script: |
      #!/bin/bash
      F=/home/labuser/work/day-66/www/metrics
      [ -s "$F" ] || exit 1
      promtool check metrics < "$F" >/dev/null 2>&1 || exit 1
      for m in app_requests_total app_queue_depth; do
        grep -qE "^# HELP $m .+" "$F" || exit 1
      done
      grep -qE '^# TYPE app_requests_total counter$' "$F" || exit 1
      grep -qE '^# TYPE app_queue_depth gauge$' "$F" || exit 1
      grep -qE '^app_requests_total\{method="GET"\} [0-9.]+' "$F" || exit 1
      grep -qE '^app_requests_total\{method="POST"\} [0-9.]+' "$F" || exit 1
      grep -qE '^app_queue_depth(\{[^}]*\})? -?[0-9.]+' "$F"
    hint_context: |
      Hint 1: Each metric is a block: a `# HELP name text` line, a `# TYPE name counter|gauge|histogram` line, then one line per series: `name{label="value"} number`.
      Hint 2: Counters end in `_total` by convention; a gauge such as a queue depth has no suffix. A series without labels is just `app_queue_depth 3`.
      Hint 3: Write it with a heredoc: `cat > www/metrics <<'EOF'` ... `EOF`, then check it with `promtool check metrics < www/metrics`.
    explanation_context: |
      The text exposition format is what every exporter speaks: HELP and TYPE metadata, then one sample per line. `promtool check metrics` parses it the same way Prometheus does and also lints the names (a counter should end in `_total`), so a page that passes is one Prometheus will accept. The check also requires both label values of the counter and the right types, so a bare number is not enough.
    solution_script: |
      mkdir -p /home/labuser/work/day-66/www
      cat > /home/labuser/work/day-66/www/metrics <<'EOF'
      # HELP app_requests_total Requests handled, by method.
      # TYPE app_requests_total counter
      app_requests_total{method="GET"} 120
      app_requests_total{method="POST"} 30
      # HELP app_queue_depth Jobs waiting in the queue.
      # TYPE app_queue_depth gauge
      app_queue_depth 4
      EOF
  - id_key: serve
    title: Serve it over HTTP
    points: 25
    is_stateful: true
    description: |
      A metrics endpoint is just an HTTP path. Serve the `www` directory with Python's built-in web server in the background on port `8066`, bound to `127.0.0.1`, so that `http://127.0.0.1:8066/metrics` returns your page. The server must keep running after the check.
    verification_script: |
      #!/bin/bash
      F=/home/labuser/work/day-66/www/metrics
      [ -s "$F" ] || exit 1
      body=$(curl -s -m 5 --retry 3 --retry-connrefused --retry-delay 1 http://127.0.0.1:8066/metrics) || exit 1
      [ -n "$body" ] || exit 1
      [ "$body" = "$(cat "$F")" ] || exit 1
      printf '%s\n' "$body" | promtool check metrics >/dev/null 2>&1
    hint_context: |
      Hint 1: `python3 -m http.server` serves a directory; `--bind` and `--directory` select the address and folder, the port is the positional argument.
      Hint 2: Background it so you keep your prompt, and detach it from the terminal output: `... >/dev/null 2>&1 &`.
      Hint 3: `python3 -m http.server 8066 --bind 127.0.0.1 --directory /home/labuser/work/day-66/www >/dev/null 2>&1 &` then `curl http://127.0.0.1:8066/metrics`.
    explanation_context: |
      The server returns the file as it is, so the check compares what `curl` receives with the file on disk and lints it again. A file that is only on disk, or a server on another port or directory, fails. Real exporters (node_exporter, your app's client library) do exactly this: they render the text format on `/metrics` on demand. The server reads the file on every request, so the next task can edit it while the server runs.
    solution_script: |
      cd /home/labuser/work/day-66
      setsid python3 -m http.server 8066 --bind 127.0.0.1 --directory /home/labuser/work/day-66/www >/dev/null 2>&1 </dev/null &
      sleep 1
  - id_key: histogram
    title: Add a histogram
    points: 25
    is_stateful: true
    description: |
      Extend `www/metrics` (keep the counter and gauge) with a histogram `app_request_duration_seconds` with buckets `le` of `0.1`, `0.5`, `1` and `+Inf`, plus the `_sum` and `_count` series. Make the numbers consistent: bucket counts are cumulative (never decrease as `le` grows) and the `+Inf` bucket equals `_count`. The page, as served on port 8066, must lint clean.
    verification_script: |
      #!/bin/bash
      F=/home/labuser/work/day-66/www/metrics
      [ -s "$F" ] || exit 1
      body=$(curl -s -m 5 --retry 3 --retry-connrefused --retry-delay 1 http://127.0.0.1:8066/metrics) || exit 1
      printf '%s\n' "$body" | promtool check metrics >/dev/null 2>&1 || exit 1
      printf '%s\n' "$body" | grep -qE '^# TYPE app_request_duration_seconds histogram$' || exit 1
      printf '%s\n' "$body" | grep -qE '^# TYPE app_requests_total counter$' || exit 1
      printf '%s\n' "$body" | grep -qE '^# TYPE app_queue_depth gauge$' || exit 1
      printf '%s\n' "$body" | awk '
        /^app_request_duration_seconds_bucket\{le="/ { match($0,/le="[^"]+"/); le=substr($0,RSTART+4,RLENGTH-5); v=$NF+0
            n++; if (n>1 && v<prev) bad=1; prev=v; if (le=="+Inf") inf=v; seen[le]=1 }
        /^app_request_duration_seconds_count / { cnt=$NF+0; hascnt=1 }
        /^app_request_duration_seconds_sum / { hassum=1 }
        END { exit !(seen["0.1"] && seen["0.5"] && seen["1"] && seen["+Inf"] && hascnt && hassum && !bad && inf==cnt) }'
    hint_context: |
      Hint 1: A histogram is several series sharing one name: `name_bucket{le="..."}` per bucket, `name_sum`, and `name_count`. The `# TYPE` line names the base metric, `histogram`.
      Hint 2: Buckets are cumulative: `le="0.5"` counts every observation up to 0.5 seconds, including those up to 0.1. The `+Inf` bucket therefore counts all observations and equals `_count`.
      Hint 3: For example 40 requests at most 0.1 s, 70 at most 0.5 s, 78 at most 1 s, 80 in total: buckets 40, 70, 78, 80, `_count` 80, `_sum` any positive number such as 21.4.
    explanation_context: |
      Histograms let Prometheus compute quantiles later (day 68) because the buckets are counters: you can subtract two scrapes to see only recent requests. The check enforces the two rules people get wrong: cumulative buckets and `+Inf` equal to `_count`. It reads the page through the running server, so editing the file is enough; no restart is needed.
    solution_script: |
      cat > /home/labuser/work/day-66/www/metrics <<'EOF'
      # HELP app_requests_total Requests handled, by method.
      # TYPE app_requests_total counter
      app_requests_total{method="GET"} 120
      app_requests_total{method="POST"} 30
      # HELP app_queue_depth Jobs waiting in the queue.
      # TYPE app_queue_depth gauge
      app_queue_depth 4
      # HELP app_request_duration_seconds Request latency.
      # TYPE app_request_duration_seconds histogram
      app_request_duration_seconds_bucket{le="0.1"} 40
      app_request_duration_seconds_bucket{le="0.5"} 70
      app_request_duration_seconds_bucket{le="1"} 78
      app_request_duration_seconds_bucket{le="+Inf"} 80
      app_request_duration_seconds_sum 21.4
      app_request_duration_seconds_count 80
      EOF
  - id_key: counter-rate
    title: Turn a counter into a rate
    points: 25
    is_stateful: true
    description: |
      A counter only goes up, so its raw value says little; what matters is how fast it grows. The setup saved two scrapes of the counter `shop_orders_total`, 30 seconds apart, in `snapshots/scrape-1.prom` and `snapshots/scrape-2.prom` (their timestamps are in the matching `.time` files). Compute the per-second rate for each region and write it to `/home/labuser/work/day-66/rates.txt`, one line per region: `eu <rate>` and `us <rate>`. Careful: one region's process restarted between the scrapes, so its counter went back to near zero. Prometheus treats a drop as a reset to zero, so the increase is the new value.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-66
      O=$D/.orig/snapshots
      [ -s "$D/rates.txt" ] || exit 1
      val() { sed -n "s/^shop_orders_total{region=\"$2\"} \([0-9.]*\)$/\1/p" "$O/scrape-$1.prom"; }
      dt=$(( $(cat "$O/scrape-2.time") - $(cat "$O/scrape-1.time") ))
      for r in eu us; do
        a=$(val 1 $r); b=$(val 2 $r)
        want=$(awk -v a="$a" -v b="$b" -v dt="$dt" 'BEGIN{ inc=(b>=a)?b-a:b; printf "%.4f", inc/dt }')
        got=$(sed -n "s/^$r[[:space:]]\+\([0-9.]\+\)[[:space:]]*$/\1/p" "$D/rates.txt" | head -n1)
        [ -n "$got" ] || exit 1
        awk -v g="$got" -v w="$want" 'BEGIN{ d=g-w; if (d<0) d=-d; exit !(d<0.01) }' || exit 1
      done
    hint_context: |
      Hint 1: rate = increase / seconds. The increase between two scrapes is `new - old`, unless the counter reset.
      Hint 2: A reset is visible as `new < old`. After a reset the counter restarted from 0, so the increase since the last scrape is simply `new`.
      Hint 3: Read the numbers with `cat snapshots/scrape-*.prom`, then use `awk` or shell arithmetic. Prometheus's `rate()` does this for you at scale (day 68).
    explanation_context: |
      This is exactly what `rate()` and `increase()` do over a time window: subtract, divide by the elapsed time, and treat a drop as a reset. The values are generated randomly when the lab starts and the checker recomputes the answer from a pristine copy of the scrapes, so the numbers cannot be copied from anywhere. Alerting on a raw counter instead of its rate is a classic mistake: a restart would look like a huge drop.
    solution_script: |
      cd /home/labuser/work/day-66
      dt=$(( $(cat snapshots/scrape-2.time) - $(cat snapshots/scrape-1.time) ))
      for r in eu us; do
        a=$(sed -n "s/^shop_orders_total{region=\"$r\"} \([0-9.]*\)$/\1/p" snapshots/scrape-1.prom)
        b=$(sed -n "s/^shop_orders_total{region=\"$r\"} \([0-9.]*\)$/\1/p" snapshots/scrape-2.prom)
        awk -v r=$r -v a=$a -v b=$b -v dt=$dt 'BEGIN{ inc=(b>=a)?b-a:b; print r, inc/dt }'
      done > rates.txt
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
