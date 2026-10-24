---
kind: lesson
id_key: 100-days/day-97/lesson
course: 100-days-of-devops
section: day-97-capacity-load
section_title: "Day 97: Capacity and load testing"
section_position: 116
title: "Day 97: Load test, find the knee, plan the capacity"
position: 0
estimated_minutes: 50
source:
  - original
lab:
  lab_type: terminal
  environment: mindforge/lab-sre:1
  max_duration: 50
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    D=/home/labuser/work/day-97
    mkdir -p "$D" /home/labuser/.svc97
    if [ ! -e /home/labuser/.svc97/service.py ]; then
      cat > /home/labuser/.svc97/service.py <<'EOF2'
    # The system under test: every request needs one of 4 workers for 40 ms. /stats counts served requests.
    import http.server, threading, time
    WORKERS = 4
    sem = threading.BoundedSemaphore(WORKERS); lock = threading.Lock(); count = 0
    class S(http.server.ThreadingHTTPServer):
        request_queue_size = 256
        daemon_threads = True
    class H(http.server.BaseHTTPRequestHandler):
        def do_GET(self):
            global count
            if self.path == "/stats":
                body = str(count).encode()
            else:
                with sem: time.sleep(0.04)
                with lock: count += 1
                body = b"ok\n"
            self.send_response(200); self.send_header("Content-Length", str(len(body))); self.end_headers(); self.wfile.write(body)
        def log_message(self, *a): pass
    S(("127.0.0.1", 18970), H).serve_forever()
    EOF2
    fi
    if ! curl -sf -m 1 http://127.0.0.1:18970/stats >/dev/null 2>&1; then
      setsid nohup python3 /home/labuser/.svc97/service.py >/dev/null 2>&1 </dev/null &
      for i in $(seq 40); do curl -sf -m 1 http://127.0.0.1:18970/stats >/dev/null 2>&1 && break; sleep 0.1; done
    fi
    if [ ! -e "$D/.seeded" ]; then
      cat > "$D/README.txt" <<'EOF2'
    Day 97: capacity and load testing.
    The service under test listens on http://127.0.0.1:18970/ (GET / answers ok).
    ab (ApacheBench) is installed:  ab -n 200 -c 4 http://127.0.0.1:18970/
    You write load.sh, knee.txt and plan.txt here.
    EOF2
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: load
    title: Measure throughput and latency at five load levels
    points: 25
    is_stateful: true
    description: |
      A service listens on `http://127.0.0.1:18970/`. Write `/home/labuser/work/day-97/load.sh` (executable) that load tests it with `ab` (ApacheBench) at concurrency 1, 2, 4, 8 and 16, **at least 200 requests per level**, and writes `results.csv` next to the script:

      ```
      concurrency,rps,p95_ms
      1,<requests per second>,<95th percentile latency in ms>
      2,...
      ```

      Then run it. The check compares your numbers with a fresh measurement of the live service and with the number of requests the service has really served, so the file cannot be typed by hand.
    verification_script: |
      D=/home/labuser/work/day-97
      curl -sf -m 2 http://127.0.0.1:18970/stats >/dev/null || { echo "the service is not running on port 18970 (run the setup again or restart the lab)"; exit 1; }
      cd "$D" || exit 1
      [ -f results.csv ] || { echo "results.csv not found: run your load.sh"; exit 1; }
      served=$(curl -s http://127.0.0.1:18970/stats)
      [ "${served:-0}" -ge 1000 ] || { echo "the service has only served $served requests: results.csv must come from a real load test (5 levels x at least 200 requests)"; exit 1; }
      u=http://127.0.0.1:18970/
      rate() { ab -q -n "$1" -c "$2" "$u" 2>/dev/null | awk '/^Requests per second/ {print $4}'; }
      f1=$(rate 15 1); f16=$(rate 80 16)
      python3 - "$f1" "$f16" <<'PY'
      import csv, sys
      def fail(m): print(m); sys.exit(1)
      rows = list(csv.reader(open("results.csv")))
      if rows[0] != ["concurrency", "rps", "p95_ms"]: fail("the header must be: concurrency,rps,p95_ms")
      try: data = [(int(a), float(b), float(c)) for a, b, c in rows[1:]]
      except Exception: fail("every row must be three numbers: concurrency,rps,p95_ms")
      if [d[0] for d in data] != [1, 2, 4, 8, 16]: fail("measure exactly these concurrency levels, in order: 1 2 4 8 16")
      r = {d[0]: d for d in data}
      f1, f16 = float(sys.argv[1]), float(sys.argv[2])
      if not 0.5 * f1 <= r[1][1] <= 1.5 * f1: fail("rps at concurrency 1 (%.1f) does not match what the service does now (%.1f)" % (r[1][1], f1))
      if not 0.5 * f16 <= r[16][1] <= 1.5 * f16: fail("rps at concurrency 16 (%.1f) does not match what the service does now (%.1f)" % (r[16][1], f16))
      if r[2][1] < 1.5 * r[1][1]: fail("rps at concurrency 2 should be much higher than at concurrency 1: check the numbers")
      if r[16][2] < 2 * r[1][2]: fail("p95 at concurrency 16 should be much larger than at concurrency 1 (queueing): is the column the 95%% latency in ms?")
      PY
    hint_context: |
      Hint 1: `ab -q -n 200 -c 4 http://127.0.0.1:18970/` prints a report. `-n` is the total number of requests, `-c` the concurrency, `-q` hides the progress lines.
      Hint 2: The throughput is the line `Requests per second:` (field 4). The percentile table has a line starting with `95%` (field 2 is the time in ms).
      Hint 3: `for c in 1 2 4 8 16; do out=$(ab -q -n 200 -c $c URL); rps=$(echo "$out" | awk '/^Requests per second/ {print $4}'); p95=$(echo "$out" | awk '$1=="95%" {print $2}'); echo "$c,$rps,$p95" >> results.csv; done`. The whole run takes about 10 seconds.
    explanation_context: |
      A load test is a measurement, so method matters. Use the same request count per level so levels are comparable, run long enough to be stable, and read percentiles, not the mean: the 95th percentile is the latency that 1 request in 20 is worse than, and it is what users and timeouts feel. Concurrency is the number of requests in flight at once; throughput is what the system manages to finish per second. The check measures the service itself and compares, and it reads the service's own request counter, so a file written by hand or copied from someone else fails.
    solution_script: |
      cd /home/labuser/work/day-97
      cat > load.sh <<'EOF2'
      #!/bin/bash
      cd "$(dirname "$(readlink -f "$0")")"
      url=${URL:-http://127.0.0.1:18970/}; n=${N:-200}
      echo concurrency,rps,p95_ms > results.csv
      for c in 1 2 4 8 16; do
        out=$(ab -q -n "$n" -c "$c" "$url")
        rps=$(echo "$out" | awk '/^Requests per second/ {print $4}')
        p95=$(echo "$out" | awk '$1 == "95%" {print $2}')
        echo "$c,$rps,$p95" >> results.csv
      done
      EOF2
      chmod +x load.sh
      ./load.sh
  - id_key: knee
    title: Find the knee of the curve
    points: 25
    is_stateful: true
    description: |
      Read `results.csv`. As concurrency grows, throughput climbs and then flattens while latency keeps growing: the **knee** is the smallest concurrency whose throughput is within 25 percent of the maximum you measured.

      Write `/home/labuser/work/day-97/knee.txt` with two lines: `knee_concurrency=<level>` and `max_rps=<the highest rps in results.csv, rounded to a whole number>`.
    verification_script: |
      D=/home/labuser/work/day-97
      curl -sf -m 2 http://127.0.0.1:18970/stats >/dev/null || { echo "the service is not running on port 18970 (run the setup again or restart the lab)"; exit 1; }
      cd "$D" || exit 1
      [ -f results.csv ] && [ -f knee.txt ] || { echo "results.csv and knee.txt are needed"; exit 1; }
      python3 - <<'PY'
      import csv, sys
      def fail(m): print(m); sys.exit(1)
      data = [(int(a), float(b)) for a, b, c in list(csv.reader(open("results.csv")))[1:]]
      mx = max(r for _, r in data)
      knee = next(c for c, r in data if r >= 0.75 * mx)
      kv = dict(l.strip().split("=", 1) for l in open("knee.txt") if "=" in l)
      if kv.get("knee_concurrency") != str(knee): fail("knee_concurrency is wrong: the knee is the smallest concurrency whose throughput is within 25 percent of the maximum")
      if knee != 4: fail("your results.csv gives a knee of %d, but the real knee of this service is 4: measure again" % knee)
      try: got = float(kv["max_rps"])
      except Exception: fail("knee.txt needs a line max_rps=<number>")
      if abs(got - mx) > 0.05 * mx: fail("max_rps must be the highest rps of results.csv (about %.0f)" % mx)
      PY
    hint_context: |
      Hint 1: Look at the rps column. Where does doubling the concurrency stop doubling the throughput?
      Hint 2: The maximum is `max(rps)`. The knee is the first row whose rps is at least 0.75 times that maximum.
      Hint 3: `awk -F, 'NR>1 && $2>max {max=$2} END {print max}' results.csv` gives the maximum; a second `awk` pass finds the first row with `$2 >= 0.75*max`.
    explanation_context: |
      Every system has a resource that saturates (here, four workers). Below the knee, more concurrency means more throughput and latency stays near the service time. Above it, throughput is flat and extra requests only wait in a queue, so latency grows with concurrency (Little's law: requests in the system = throughput times time in the system). Running beyond the knee buys nothing and makes every user slower, so the knee is the efficient operating point, and the maximum is the ceiling you must never plan to reach.
    solution_script: |
      cd /home/labuser/work/day-97
      awk -F, 'NR > 1 && $2 > max { max = $2 } END { printf "%.0f\n", max }' results.csv > /tmp/max97
      knee=$(awk -F, -v m="$(cat /tmp/max97)" 'NR > 1 && $2 >= 0.75 * m { print $1; exit }' results.csv)
      printf 'knee_concurrency=%s\nmax_rps=%s\n' "$knee" "$(cat /tmp/max97)" > knee.txt
  - id_key: plan
    title: Turn the measurement into a capacity plan
    points: 25
    is_stateful: true
    description: |
      Marketing expects a peak of **300 requests per second**. One instance must never run above **70 percent** of its measured maximum (30 percent headroom for spikes, failures and deploys).

      Write `/home/labuser/work/day-97/plan.txt` with `instances=<N>`, the number of instances needed (round up), and the line `headroom_percent=30`. Use the maximum from your own `results.csv`.
    verification_script: |
      D=/home/labuser/work/day-97
      curl -sf -m 2 http://127.0.0.1:18970/stats >/dev/null || { echo "the service is not running on port 18970 (run the setup again or restart the lab)"; exit 1; }
      cd "$D" || exit 1
      [ -f results.csv ] && [ -f plan.txt ] || { echo "results.csv and plan.txt are needed"; exit 1; }
      python3 - <<'PY'
      import csv, math, sys
      def fail(m): print(m); sys.exit(1)
      mx = max(float(b) for a, b, c in list(csv.reader(open("results.csv")))[1:])
      kv = dict(l.strip().split("=", 1) for l in open("plan.txt") if "=" in l)
      want = math.ceil(300 / (mx * 0.7))
      if kv.get("instances") != str(want): fail("instances is wrong: peak 300 rps, run each instance at no more than 70 percent of its measured maximum (%.0f rps), round up" % mx)
      if not 4 <= want <= 6: fail("your measured maximum looks wrong: this service handles about 100 rps per instance, so the plan should be 4 to 6 instances")
      if kv.get("headroom_percent") != "30": fail("add the line headroom_percent=30")
      PY
    hint_context: |
      Hint 1: Usable capacity of one instance is `0.7 * max_rps`.
      Hint 2: `instances = ceil(300 / (0.7 * max_rps))`. Always round up: 4.2 instances means 5.
      Hint 3: In bash use awk: `awk -v m=MAX 'BEGIN {x=300/(m*0.7); n=int(x); if (n<x) n++; print n}'`.
    explanation_context: |
      Capacity planning is arithmetic on measured numbers: demand divided by safe capacity per unit, rounded up. The safe capacity is the knee, not the maximum, and often less: headroom absorbs traffic spikes, the loss of one instance (N+1 thinking) and the cost of deploys. Numbers from a single instance in a lab are a starting point; repeat the test against a production-like environment, because a shared database or a network limit will saturate long before CPU does.
    solution_script: |
      cd /home/labuser/work/day-97
      max=$(awk -F, 'NR > 1 && $2 > m { m = $2 } END { print m }' results.csv)
      n=$(awk -v m="$max" 'BEGIN { x = 300 / (m * 0.7); n = int(x); if (n < x) n++; print n }')
      printf 'instances=%s\nheadroom_percent=30\n' "$n" > plan.txt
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
