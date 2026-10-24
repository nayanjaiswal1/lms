---
kind: lesson
id_key: 100-days/day-75/lesson
course: 100-days-of-devops
section: day-75-sli-slo-error-budgets
section_title: "Day 75: SLI, SLO and error budgets"
section_position: 89
title: "Day 75: Measure the SLI, spend the budget, alert on the burn"
position: 0
estimated_minutes: 55
source:
  - original
lab:
  lab_type: terminal
  environment: mindforge/lab-obs:1
  max_duration: 60
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    D=/home/labuser/work/day-75
    mkdir -p "$D/.orig"
    if [ ! -e "$D/.seeded" ]; then
      rm -rf "$D/.orig/data" "$D/data"
      # Two hours of an API (June 1 2025, 12:00-14:00 UTC), one scrape every 15 s, 1000 requests per scrape.
      # 0.1 percent of requests fail, except between minute 80 and minute 100 where 10 percent fail.
      awk -v base=1748779200 'BEGIN{
        print "# TYPE http_requests counter"
        for (i = 0; i <= 480; i++) { ts = base + i * 15
          e = (i >= 320 && i < 400) ? 100 : 1
          if (i > 0) { c500 += e; c200 += 1000 - e }
          printf "http_requests_total{job=\"api\",code=\"200\"} %d %d\n", c200, ts
          printf "http_requests_total{job=\"api\",code=\"500\"} %d %d\n", c500, ts }
        print "# EOF" }' > "$D/.orig/series.om"
      promtool tsdb create-blocks-from openmetrics "$D/.orig/series.om" "$D/.orig/data" >/dev/null
      cp -a "$D/.orig/data" "$D/data"
      touch "$D/.seeded"
    fi
    printf 'global:\n' > "$D/prometheus.yml"
    cat > "$D/start-prom.sh" <<'SH'
    #!/bin/bash
    # Prometheus on the saved two hours of data. Long retention keeps the old samples.
    cd /home/labuser/work/day-75
    exec prometheus --config.file=prometheus.yml --storage.tsdb.path=data \
      --storage.tsdb.retention.time=10y --web.listen-address=127.0.0.1:9090
    SH
    chmod +x "$D/start-prom.sh"
  tasks:
  - id_key: sli
    title: Compute the availability SLI
    points: 25
    is_stateful: true
    description: |
      The saved dataset is two hours of a service (June 1 2025, 12:00 to 14:00 UTC): the counter `http_requests_total` with a `code` label, 0.1 percent failing (status 500) most of the time and 10 percent failing between minute 80 and minute 100. Start Prometheus on it with `./start-prom.sh > prom.log 2>&1 &`. Write a PromQL expression to `/home/labuser/work/day-75/sli.promql` for the availability SLI: the fraction (between 0 and 1) of requests over the previous hour that did **not** fail with a 5xx status, for the whole service as a single value.


      The checker evaluates your expression at three moments of the dataset (`1748782800` at minute 60, `1748784600` at minute 90 and `1748785800` at minute 110) and compares each result with the correct one. The three correct values are different.
    verification_script: |
      D=/home/labuser/work/day-75
      T=$(mktemp -d)
      cp -a "$D/.orig/data" "$T/data"; printf 'global:\n' > "$T/p.yml"
      prometheus --config.file="$T/p.yml" --storage.tsdb.path="$T/data" --storage.tsdb.retention.time=10y --web.listen-address=127.0.0.1:19075 >"$T/log" 2>&1 </dev/null &
      P=$!
      trap 'kill $P 2>/dev/null; wait $P 2>/dev/null; rm -rf "$T"' EXIT
      ready=
      for i in $(seq 1 60); do curl -sf -m 1 http://127.0.0.1:19075/-/ready >/dev/null 2>&1 && { ready=1; break; }; sleep 0.3; done
      [ -n "$ready" ] || exit 1
      ev() {
        curl -s -m 5 http://127.0.0.1:19075/api/v1/query --data-urlencode "query=$1" --data-urlencode "time=$2" |
          jq -c 'if .status=="success" then [.data.result[] | {m: .metric, v: ((.value[1]|tonumber)*1000000|round)}] | sort_by(.m|tostring) else "ERR" end' 2>/dev/null || echo ERR
      }
      f=$D/sli.promql
      [ -s "$f" ] || exit 1
      e=$(grep -v '^[[:space:]]*#' "$f" | tr '\n' ' ')
      grep -q 'http_requests_total' <<<"$e" || exit 1
      want='sum(rate(http_requests_total{code!~"5.."}[1h])) / sum(rate(http_requests_total[1h]))'
      vals=
      for t in 1748782800 1748784600 1748785800; do
        got=$(ev "$e" $t); w=$(ev "$want" $t)
        [ "$w" != '"ERR"' ] && [ "$w" != "[]" ] && [ "$got" = "$w" ] || exit 1
        vals="$vals $(jq -r '.[0].v' <<<"$w")"
      done
      # the three reference values differ, so a constant cannot pass
      [ "$(tr ' ' '\n' <<<"$vals" | grep . | sort -u | wc -l)" = 3 ]
    hint_context: |
      Hint 1: An SLI is good events divided by valid events. Here good = requests whose `code` is not `5xx`, valid = all requests. Both are counters, so use `rate()` over the same window on both sides.
      Hint 2: Select good requests with a regex negation: `http_requests_total{code!~"5.."}`. Sum the rates so both sides have no labels left, otherwise the division has nothing to match on.
      Hint 3: `sum(rate(http_requests_total{code!~"5.."}[1h])) / sum(rate(http_requests_total[1h]))`. You can also compute `1 - errors/total`; the checker compares values, not text.
    explanation_context: |
      A service level indicator is a ratio that says how often the service did its job: good events over valid events. A ratio of rates over a window is the standard way to get it from counters, and because it is a ratio it does not change just because traffic grows. At minute 60 the answer is 99.9 percent; at minute 110 the window contains twenty bad minutes and it drops to roughly 96 percent. The three evaluation times are chosen so that a constant or a wrong window cannot match all of them.
    solution_script: |
      cat > /home/labuser/work/day-75/sli.promql <<'EOF2'
      sum(rate(http_requests_total{code!~"5.."}[1h])) / sum(rate(http_requests_total[1h]))
      EOF2
  - id_key: slo-math
    title: Error budget arithmetic
    points: 25
    is_stateful: true
    description: |
      Write an executable script `/home/labuser/work/day-75/slo.sh` with three subcommands (SLO and SLI are percentages, for example 99.9): `slo.sh budget SLO DAYS` prints how many minutes of complete outage fit into the error budget of a window of DAYS days; `slo.sh burn SLO ERROR_RATIO` prints the burn rate for an observed error ratio (0.0144 means 1.44 percent of requests failed), where 1.0 means the budget is being spent exactly at the planned pace; `slo.sh remaining SLO SLI` prints the percentage of the budget still left when the SLI observed over the window was SLI (negative if overspent). Print one number with one decimal. An SLO that is not strictly between 0 and 100, a wrong number of arguments or an unknown subcommand prints nothing on stdout, a usage line on stderr, and exits non-zero.
    verification_script: |
      D=/home/labuser/work/day-75
      S=$D/slo.sh
      [ -s "$S" ] || exit 1
      chk() { # expected args...
        want=$1; shift
        got=$(timeout 10 bash "$S" "$@" 2>/dev/null </dev/null) || return 1
        [ "$got" = "$want" ]
      }
      chk 43.2 budget 99.9 30 || exit 1
      chk 50.4 budget 99.5 7 || exit 1
      chk 13.0 budget 99.99 90 || exit 1
      chk 5256.0 budget 99 365 || exit 1
      chk 14.4 burn 99.9 0.0144 || exit 1
      chk 5.0 burn 99 0.05 || exit 1
      chk 4.0 burn 99.95 0.002 || exit 1
      chk 0.0 burn 99.9 0 || exit 1
      chk 50.0 remaining 99.9 99.95 || exit 1
      chk -100.0 remaining 99.9 99.8 || exit 1
      chk 40.0 remaining 99 99.4 || exit 1
      chk 0.0 remaining 99.9 99.9 || exit 1
      # invalid input: non-zero exit and nothing on stdout
      for args in "budget 100 30" "burn 100 0.1" "remaining 100 99" "nonsense 1 2" "budget 99.9" ""; do
        out=$(timeout 10 bash "$S" $args 2>/dev/null </dev/null); rc=$?
        [ "$rc" -ne 0 ] && [ -z "$out" ] || exit 1
      done
      exit 0
    hint_context: |
      Hint 1: The error budget is the allowed failure: `100 - SLO` percent. For 99.9 percent that is 0.1 percent of the window; a 30 day window has 30 * 1440 minutes.
      Hint 2: Burn rate = observed error ratio divided by the allowed error ratio `(100 - SLO) / 100`. Remaining budget in percent = `(SLI - SLO) / (100 - SLO) * 100`.
      Hint 3: `awk` does the floating point and the rounding: `awk -v s="$2" -v d="$3" 'BEGIN { printf "%.1f\n", d * 1440 * (100 - s) / 100 }'`. Validate the arguments first and send the usage line to stderr.
    explanation_context: |
      An SLO of 99.9 percent over 30 days allows 43.2 minutes of total outage: that allowance is the error budget, and spending it is normal, not a failure. Burn rate expresses the speed of spending: a burn rate of 1 uses exactly the whole budget by the end of the window, 14.4 uses 2 percent of a 30 day budget in one hour. The check calls your script with many combinations and with invalid input, so a script that prints fixed numbers fails.
    solution_script: |
      cat > /home/labuser/work/day-75/slo.sh <<'SH'
      #!/bin/bash
      # slo.sh budget SLO DAYS       -> allowed bad minutes in the window
      # slo.sh burn SLO ERROR_RATIO  -> burn rate (1.0 = spending the budget exactly on schedule)
      # slo.sh remaining SLO SLI     -> percent of the error budget left (SLO and SLI in percent)
      cmd=${1:-}; slo=${2:-}; x=${3:-}
      if [ $# -ne 3 ] || ! awk -v s="$slo" 'BEGIN { exit !(s + 0 < 100 && s + 0 > 0) }'; then
        echo "usage: slo.sh budget|burn|remaining SLO(0-100, exclusive) VALUE" >&2; exit 2
      fi
      case "$cmd" in
        budget)    awk -v s="$slo" -v d="$x" 'BEGIN { printf "%.1f\n", d * 1440 * (100 - s) / 100 }' ;;
        burn)      awk -v s="$slo" -v e="$x" 'BEGIN { printf "%.1f\n", e / ((100 - s) / 100) }' ;;
        remaining) awk -v s="$slo" -v v="$x" 'BEGIN { printf "%.1f\n", (v - s) / (100 - s) * 100 }' ;;
        *) echo "unknown command $cmd" >&2; exit 2 ;;
      esac
      SH
      chmod +x /home/labuser/work/day-75/slo.sh
  - id_key: fast-burn
    title: Page on a fast burn, with two windows
    points: 25
    is_stateful: true
    description: |
      Write `/home/labuser/work/day-75/slo-rules.yml`, a Prometheus rules file with a group containing the alert `ErrorBudgetBurn`, label `severity: page`, for a 99.9 percent SLO over 30 days. It fires when the burn rate is above 14.4 over the last hour **and** above 14.4 over the last 5 minutes, using `http_requests_total` with `code=~"5.."` for errors, summed over the whole service so the alert carries no labels besides your own. Its `for` is at most a few minutes. The file must pass `promtool check rules`.


      The checker replays six synthetic scenarios with `promtool test rules` (a quiet service, a sustained outage, an outage that just started, a two-minute spike, a recovered outage and a steady 1 percent error rate) and requires the alert to fire in exactly the right ones.
    verification_script: |
      D=/home/labuser/work/day-75
      T=$(mktemp -d)
      trap 'rm -rf "$T"' EXIT
      # promtest FILE: run the burn-rate scenarios against rules FILE; $WITH_TICKET=1 also checks ErrorBudgetSlowBurn
      promtest() {
      python3 - "$1" "${WITH_TICKET:-0}" > "$T/slo-test.yml" <<'PY'
      import sys
      rules, ticket = sys.argv[1], sys.argv[2] == "1"
      N = 481
      def scen(name, err, at, page, tick):
          ok = e = 0.0
          a, b = [], []
          for i in range(N):
              a.append("%g" % ok); b.append("%g" % e)
              r = err(i)
              e += 1000 * r; ok += 1000 * (1 - r)
          out = ["  - interval: 1m", "    name: %s" % name, "    input_series:",
                 "      - series: 'http_requests_total{job=\"api\",code=\"200\"}'", "        values: '%s'" % " ".join(a),
                 "      - series: 'http_requests_total{job=\"api\",code=\"500\"}'", "        values: '%s'" % " ".join(b),
                 "    promql_expr_test:"]
          def q(alert, sev, want):
              out.extend(["      - expr: count(ALERTS{alertname=\"%s\",alertstate=\"firing\",severity=\"%s\"}) or vector(0)" % (alert, sev),
                          "        eval_time: %dm" % at, "        exp_samples:", "          - value: %d" % want])
          q("ErrorBudgetBurn", "page", page)
          if ticket: q("ErrorBudgetSlowBurn", "ticket", tick)
          return "\n".join(out)
      base = 0.0005
      sc = [
       scen("healthy", lambda i: base, 420, 0, 0),
       scen("outage", lambda i: 0.02, 420, 1, 1),
       scen("onset", lambda i: 0.3 if i >= 300 else base, 310, 1, 0),
       scen("blip", lambda i: 0.3 if i in (300, 301) else base, 303, 0, 0),
       scen("recovered", lambda i: 0.2 if 240 <= i < 330 else base, 340, 0, 1),
       scen("below", lambda i: 0.01, 420, 0, 1),
      ]
      print("rule_files:\n  - %s\nevaluation_interval: 1m\ntests:" % rules)
      print("\n".join(sc))
      PY
      promtool check rules "$1" >/dev/null 2>&1 && promtool test rules "$T/slo-test.yml" >"$T/test.out" 2>&1
      }
      F=$D/slo-rules.yml
      [ -s "$F" ] || exit 1
      WITH_TICKET=0 promtest "$F"
    hint_context: |
      Hint 1: A burn rate of 14.4 on a 99.9 percent SLO means an error ratio above `14.4 * 0.001`. Write the error ratio as `sum(rate(errors[W])) / sum(rate(total[W]))`.
      Hint 2: Combine the long and the short window with `and` between two parenthesised comparisons. The long window (1h) keeps a brief spike from paging; the short one (5m) makes the alert stop soon after the problem is fixed.
      Hint 3: `(ratio_1h > 14.4 * 0.001) and (ratio_5m > 14.4 * 0.001)`, then `for: 2m`, `labels: {severity: page}`. Test it yourself with `promtool check rules slo-rules.yml`.
    explanation_context: |
      Alerting on the raw error rate pages for every blip and misses slow leaks. Burn-rate alerts page when the budget is being spent fast enough to matter: 14.4 over an hour is 2 percent of a 30 day budget gone in that hour. The second, short window is the multi-window trick: with only the 1 hour window an alert keeps firing for most of an hour after the incident is over; with only the 5 minute window every spike pages. The scenarios include a two-minute spike (must not page) and a recovered outage (must stop paging), so a single-window rule fails.
    solution_script: |
      cat > /home/labuser/work/day-75/slo-rules.yml <<'YAML'
      groups:
        - name: slo-burn
          rules:
            - alert: ErrorBudgetBurn
              expr: |
                (sum(rate(http_requests_total{code=~"5.."}[1h])) / sum(rate(http_requests_total[1h])) > 14.4 * 0.001)
                and
                (sum(rate(http_requests_total{code=~"5.."}[5m])) / sum(rate(http_requests_total[5m])) > 14.4 * 0.001)
              for: 2m
              labels:
                severity: page
              annotations:
                summary: "Burning the 30 day error budget 14.4x too fast"
      YAML
  - id_key: slow-burn
    title: Open a ticket on a slow burn
    points: 25
    is_stateful: true
    description: |
      A steady 1 percent error rate (burn rate 10) never reaches the paging threshold but empties the budget in three days. Add a second alert `ErrorBudgetSlowBurn`, label `severity: ticket`, to the same file: it fires when the burn rate is above 6 over the last 6 hours **and** above 6 over the last 30 minutes. Keep `ErrorBudgetBurn` working. The checker repeats all six scenarios and now also requires the ticket alert to fire, or stay silent, in the right ones.
    verification_script: |
      D=/home/labuser/work/day-75
      T=$(mktemp -d)
      trap 'rm -rf "$T"' EXIT
      # promtest FILE: run the burn-rate scenarios against rules FILE; $WITH_TICKET=1 also checks ErrorBudgetSlowBurn
      promtest() {
      python3 - "$1" "${WITH_TICKET:-0}" > "$T/slo-test.yml" <<'PY'
      import sys
      rules, ticket = sys.argv[1], sys.argv[2] == "1"
      N = 481
      def scen(name, err, at, page, tick):
          ok = e = 0.0
          a, b = [], []
          for i in range(N):
              a.append("%g" % ok); b.append("%g" % e)
              r = err(i)
              e += 1000 * r; ok += 1000 * (1 - r)
          out = ["  - interval: 1m", "    name: %s" % name, "    input_series:",
                 "      - series: 'http_requests_total{job=\"api\",code=\"200\"}'", "        values: '%s'" % " ".join(a),
                 "      - series: 'http_requests_total{job=\"api\",code=\"500\"}'", "        values: '%s'" % " ".join(b),
                 "    promql_expr_test:"]
          def q(alert, sev, want):
              out.extend(["      - expr: count(ALERTS{alertname=\"%s\",alertstate=\"firing\",severity=\"%s\"}) or vector(0)" % (alert, sev),
                          "        eval_time: %dm" % at, "        exp_samples:", "          - value: %d" % want])
          q("ErrorBudgetBurn", "page", page)
          if ticket: q("ErrorBudgetSlowBurn", "ticket", tick)
          return "\n".join(out)
      base = 0.0005
      sc = [
       scen("healthy", lambda i: base, 420, 0, 0),
       scen("outage", lambda i: 0.02, 420, 1, 1),
       scen("onset", lambda i: 0.3 if i >= 300 else base, 310, 1, 0),
       scen("blip", lambda i: 0.3 if i in (300, 301) else base, 303, 0, 0),
       scen("recovered", lambda i: 0.2 if 240 <= i < 330 else base, 340, 0, 1),
       scen("below", lambda i: 0.01, 420, 0, 1),
      ]
      print("rule_files:\n  - %s\nevaluation_interval: 1m\ntests:" % rules)
      print("\n".join(sc))
      PY
      promtool check rules "$1" >/dev/null 2>&1 && promtool test rules "$T/slo-test.yml" >"$T/test.out" 2>&1
      }
      F=$D/slo-rules.yml
      [ -s "$F" ] || exit 1
      WITH_TICKET=1 promtest "$F"
    hint_context: |
      Hint 1: Same shape as the fast burn: two ratios joined with `and`, thresholds `6 * 0.001`, windows `6h` and `30m`, and a different alert name and severity label.
      Hint 2: A copy of the page rule with only the labels changed does not work: the thresholds and windows must change too, or the 1 percent scenario never fires the ticket.
      Hint 3: Add a second `- alert: ErrorBudgetSlowBurn` item under `rules:` with `expr: (ratio_6h > 6 * 0.001) and (ratio_30m > 6 * 0.001)`, `for: 5m` and `labels: {severity: ticket}`.
    explanation_context: |
      Different burn speeds need different responses: fast burns need a human now, slow burns need a ticket and attention within days. The usual recipe pairs 14.4x over 1 hour (page) and 6x over 6 hours (ticket) for a 30 day SLO, each with a short window a twelfth of the long one to reset quickly. The scenarios make sure the two alerts do not mix: the steady 1 percent rate must create a ticket without a page, and the spike must create neither.
    solution_script: |
      cat > /home/labuser/work/day-75/slo-rules.yml <<'YAML'
      groups:
        - name: slo-burn
          rules:
            - alert: ErrorBudgetBurn
              expr: |
                (sum(rate(http_requests_total{code=~"5.."}[1h])) / sum(rate(http_requests_total[1h])) > 14.4 * 0.001)
                and
                (sum(rate(http_requests_total{code=~"5.."}[5m])) / sum(rate(http_requests_total[5m])) > 14.4 * 0.001)
              for: 2m
              labels:
                severity: page
              annotations:
                summary: "Burning the 30 day error budget 14.4x too fast"
            - alert: ErrorBudgetSlowBurn
              expr: |
                (sum(rate(http_requests_total{code=~"5.."}[6h])) / sum(rate(http_requests_total[6h])) > 6 * 0.001)
                and
                (sum(rate(http_requests_total{code=~"5.."}[30m])) / sum(rate(http_requests_total[30m])) > 6 * 0.001)
              for: 5m
              labels:
                severity: ticket
              annotations:
                summary: "Burning the 30 day error budget 6x too fast"
      YAML
---

Alerts on causes ("CPU above 80 percent") wake people for things users never notice. A service level objective starts from the users: how often should requests succeed, over what period? From that comes an error budget, the amount of failure you are allowed, and from the budget comes an alert that fires when it is being spent too fast.

## SLI, SLO, error budget

A **service level indicator (SLI)** is a measurement of user experience, a ratio of good events to valid events: requests that succeeded divided by all requests; or requests faster than 300 ms divided by all. A **service level objective (SLO)** is the target for that ratio over a window, for example 99.9 percent of requests succeed over 30 days. The **error budget** is the rest: 0.1 percent, which for a 30 day window is 43.2 minutes of total outage. The budget exists to be spent on releases and experiments; when it is gone, reliability work takes priority over features.

Computing an SLI from counters is a ratio of rates over a window: `sum(rate(good[1h])) / sum(rate(total[1h]))`. Use the same window on both sides and aggregate both to the same labels.

[[lab-task:1]]

## Budget arithmetic and burn rate

Everything else follows from three formulas. Budget = `(100 - SLO)` percent of the window. **Burn rate** = observed error ratio divided by the allowed error ratio; 1 means you exhaust exactly the whole budget at the end of the window, 10 means you will exhaust it in a tenth of the window. Remaining budget = `(SLI - SLO) / (100 - SLO)`.

[[lab-task:2]]

## Multi-window burn-rate alerts

Paging on the SLI itself is too slow and too noisy. The practical recipe is to alert on burn rate with two windows joined by `and`. The long window proves the problem is big (a 14.4x burn over one hour has eaten 2 percent of a 30 day budget); the short window, about a twelfth of the long one, proves it is still happening, so the page clears soon after the fix instead of lingering for an hour. A short blip trips only the short window and does not page.

```yaml
- alert: ErrorBudgetBurn
  expr: |
    (sum(rate(http_requests_total{code=~"5.."}[1h])) / sum(rate(http_requests_total[1h])) > 14.4 * 0.001)
    and
    (sum(rate(http_requests_total{code=~"5.."}[5m])) / sum(rate(http_requests_total[5m])) > 14.4 * 0.001)
  for: 2m
  labels: {severity: page}
```

`promtool test rules` replays synthetic series, so you can prove an alert fires for an outage and stays quiet for a spike without waiting for either to happen.

[[lab-task:3]]

## A second, slower alert

A second pair of windows catches the leak that never pages: 6x over 6 hours with a 30 minute short window, routed to a ticket queue instead of a pager. Together the two alerts cover fast and slow spending of the same budget with very little noise.

[[lab-task:4]]

```knowledge-check
{ "questions": [
  { "id": "d75-q1", "type": "mcq",
    "prompt": "A service has a 99.95 percent SLO over 30 days and its observed error ratio over the last hour is 0.5 percent. What is the burn rate?",
    "options": [
      {"id": "a", "text": "10, because 0.5 percent divided by the allowed 0.05 percent is 10"},
      {"id": "b", "text": "0.5"},
      {"id": "c", "text": "99.5"},
      {"id": "d", "text": "1, because any error counts the same"}
    ],
    "correct": "a",
    "explanation": "Burn rate is observed error ratio over allowed error ratio: 0.005 / 0.0005 = 10, so the budget would be gone in a tenth of the window." },
  { "id": "d75-q2", "type": "mcq",
    "prompt": "Why does a burn-rate page require both a long and a short window?",
    "options": [
      {"id": "a", "text": "The long window shows the problem is large; the short one shows it is still happening, so the alert resolves soon after the fix"},
      {"id": "b", "text": "Prometheus cannot evaluate a single window"},
      {"id": "c", "text": "Two windows halve the evaluation cost"},
      {"id": "d", "text": "The short window is only used for the dashboard"}
    ],
    "correct": "a",
    "explanation": "With the long window alone the alert keeps firing long after recovery; with the short window alone every spike pages." }
] }
```
