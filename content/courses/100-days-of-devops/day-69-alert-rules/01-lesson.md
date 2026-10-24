---
kind: lesson
id_key: 100-days/day-69/lesson
course: 100-days-of-devops
section: day-69-alert-rules
section_title: "Day 69: Alert rules"
section_position: 82
title: "Day 69: Alerting and recording rules, tested with promtool"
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
    D=/home/labuser/work/day-69
    mkdir -p "$D/rules" "$D/tests" "$D/.orig"
    if [ ! -e "$D/.seeded" ]; then
      cat > "$D/rules/broken.yml" <<'EOF'
    groups:
      - name: host
        rules:
          - alert: DiskAlmostFull
            expr: node_filesystem_avail_bytes / node_filesystem_size_bytes < 0.1
            for: 10 minutes
            labels:
              severity: warning
          - alert: InstanceDown
            expression: up == 0
            for: 2m
            labels:
              severity: critical
          - alert: HighCPU
            expr: 1 - avg by (instance) (rate(node_cpu_seconds_total{mode="idle"}[5m]) > 0.9
            for: 15m
            labels:
              severity: warning
    EOF
      cp "$D/rules/broken.yml" "$D/.orig/broken.yml"
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: alert-rule
    title: Write an alerting rule
    points: 25
    is_stateful: true
    description: |
      In `/home/labuser/work/day-69/rules/alerts.yml` write a rule group `app` with one alerting rule `HighErrorRate`. It fires when, for any instance, the share of `http_requests_total` samples with a status code starting with 5 (`code=~"5.."`) is above 5% of that instance's requests, both measured as a 5 minute `rate`. Write the threshold as the literal `0.05`. The condition must hold for 5 minutes before the alert fires. Give it the label `severity: critical` and two annotations: `summary` (any text) and `description` containing the template `{{ $labels.instance }}`. The file must pass `promtool check rules`.
    verification_script: |
      D=/home/labuser/work/day-69
      # Load rule file $1 into a private Prometheus (port 19069) and print its /api/v1/rules JSON.
      rules_json() {
        local j
        T=$(mktemp -d)
        printf 'rule_files:\n  - %s\n' "$1" > "$T/p.yml"
        prometheus --config.file="$T/p.yml" --storage.tsdb.path="$T/d" --web.listen-address=127.0.0.1:19069 >"$T/log" 2>&1 </dev/null &
        P=$!
        trap 'kill $P 2>/dev/null; wait $P 2>/dev/null; rm -rf "$T"' EXIT
        for i in $(seq 1 60); do
          j=$(curl -s -m 2 http://127.0.0.1:19069/api/v1/rules 2>/dev/null)
          [ "$(jq '.data.groups | length' <<<"$j" 2>/dev/null)" -gt 0 ] 2>/dev/null && { echo "$j"; return 0; }
          sleep 0.3
        done
        return 1
      }

      cd "$D" || exit 1
      [ -s rules/alerts.yml ] || exit 1
      promtool check rules rules/alerts.yml >/dev/null 2>&1 || exit 1
      J=$(rules_json "$D/rules/alerts.yml") || exit 1
      jq -e '.data.groups[] | select(.name=="app") | .rules[] | select(.name=="HighErrorRate" and .type=="alerting")
        | (.duration==300 and .labels.severity=="critical" and ((.annotations.summary // "")|length>0)
           and ((.annotations.description // "")|test("\\{\\{ *\\$labels\\.instance *\\}\\}"))
           and (.query|test("http_requests_total")) and (.query|test("0\\.05")) and (.query|test("rate\\(")) and (.query|test("instance")))' <<<"$J" >/dev/null
    hint_context: |
      Hint 1: An alerting rule is a map under `rules:` with `alert:` (the name), `expr:` (a PromQL expression that is non-empty when the alert is active), `for:`, `labels:` and `annotations:`. The group has a `name:`.
      Hint 2: Reuse your day 68 error-ratio query: `sum by (instance) (rate(http_requests_total{code=~"5.."}[5m])) / sum by (instance) (rate(http_requests_total[5m])) > 0.05`.
      Hint 3: `for: 5m`; `labels: {severity: critical}`; `annotations:` with `summary: High error rate` and `description: 'Error ratio above 5% on {{ $labels.instance }}'`. Quote values that contain `{{`. Check: `promtool check rules rules/alerts.yml`.
    explanation_context: |
      An alert is a PromQL expression plus a waiting time. While the expression returns series the alert is *pending*; after it has been true for the whole `for` duration it becomes *firing* and is sent to Alertmanager. Labels are used for routing (tomorrow), annotations carry text for humans and may use templates such as `{{ $labels.instance }}` and `{{ $value }}`. The check loads your file into a real Prometheus and reads the rule back from its API, so the duration, labels, annotation template and expression are verified as Prometheus understood them.
    solution_script: |
      cat > /home/labuser/work/day-69/rules/alerts.yml <<'EOF'
      groups:
        - name: app
          rules:
            - alert: HighErrorRate
              expr: >-
                sum by (instance) (rate(http_requests_total{code=~"5.."}[5m]))
                / sum by (instance) (rate(http_requests_total[5m])) > 0.05
              for: 5m
              labels:
                severity: critical
              annotations:
                summary: High error rate
                description: 'Error ratio above 5% on {{ $labels.instance }}'
      EOF
  - id_key: fix-rules
    title: Fix a broken rule file
    points: 25
    is_stateful: true
    description: |
      `/home/labuser/work/day-69/rules/broken.yml` contains three alerts with mistakes in the syntax, in a field name and in a PromQL expression. Use `promtool check rules` to find them one at a time and fix the file in place. All three alerts (`DiskAlmostFull`, `InstanceDown`, `HighCPU`) must still exist, and `DiskAlmostFull` must still wait 10 minutes.
    verification_script: |
      D=/home/labuser/work/day-69
      # Load rule file $1 into a private Prometheus (port 19069) and print its /api/v1/rules JSON.
      rules_json() {
        local j
        T=$(mktemp -d)
        printf 'rule_files:\n  - %s\n' "$1" > "$T/p.yml"
        prometheus --config.file="$T/p.yml" --storage.tsdb.path="$T/d" --web.listen-address=127.0.0.1:19069 >"$T/log" 2>&1 </dev/null &
        P=$!
        trap 'kill $P 2>/dev/null; wait $P 2>/dev/null; rm -rf "$T"' EXIT
        for i in $(seq 1 60); do
          j=$(curl -s -m 2 http://127.0.0.1:19069/api/v1/rules 2>/dev/null)
          [ "$(jq '.data.groups | length' <<<"$j" 2>/dev/null)" -gt 0 ] 2>/dev/null && { echo "$j"; return 0; }
          sleep 0.3
        done
        return 1
      }

      cd "$D" || exit 1
      [ -s rules/broken.yml ] || exit 1
      promtool check rules rules/broken.yml >/dev/null 2>&1 || exit 1
      J=$(rules_json "$D/rules/broken.yml") || exit 1
      for a in DiskAlmostFull InstanceDown HighCPU; do
        jq -e --arg a "$a" '[.data.groups[].rules[] | select(.name==$a and .type=="alerting")] | length == 1' <<<"$J" >/dev/null || exit 1
      done
      jq -e '.data.groups[].rules[] | select(.name=="DiskAlmostFull") | .duration==600' <<<"$J" >/dev/null || exit 1
      jq -e '.data.groups[].rules[] | select(.name=="InstanceDown") | .query|test("up")' <<<"$J" >/dev/null || exit 1
      jq -e '.data.groups[].rules[] | select(.name=="HighCPU") | .query|test("node_cpu_seconds_total")' <<<"$J" >/dev/null
    hint_context: |
      Hint 1: `promtool check rules rules/broken.yml` stops at the first problem and names the rule. Fix, run again, repeat.
      Hint 2: The problems: a duration written as `10 minutes`, a field called `expression` instead of the real name, and a bracket that is never closed in the CPU expression.
      Hint 3: Use `for: 10m`, `expr:` and make the parentheses match: `1 - avg by (instance) (rate(node_cpu_seconds_total{mode="idle"}[5m])) > 0.9`.
    explanation_context: |
      Rule files are strictly parsed, so unknown fields are errors rather than being ignored; `promtool check rules` parses YAML, durations and PromQL, so it catches all three kinds of mistakes without a running server. Prometheus refuses to load a group with an invalid rule, which silently disables every alert in it, so this command belongs in CI. The check also loads the corrected file into Prometheus and confirms that nothing was deleted to get a green result.
    solution_script: |
      cat > /home/labuser/work/day-69/rules/broken.yml <<'EOF'
      groups:
        - name: host
          rules:
            - alert: DiskAlmostFull
              expr: node_filesystem_avail_bytes / node_filesystem_size_bytes < 0.1
              for: 10m
              labels:
                severity: warning
            - alert: InstanceDown
              expr: up == 0
              for: 2m
              labels:
                severity: critical
            - alert: HighCPU
              expr: 1 - avg by (instance) (rate(node_cpu_seconds_total{mode="idle"}[5m])) > 0.9
              for: 15m
              labels:
                severity: warning
      EOF
  - id_key: recording
    title: Add a recording rule
    points: 25
    is_stateful: true
    description: |
      Dashboards and alerts that repeat a heavy expression are slow. In `/home/labuser/work/day-69/rules/recording.yml` write a group `rates` with a recording rule named `job:http_requests:rate5m` that precomputes the total request rate per job: `sum by (job) (rate(http_requests_total[5m]))`. It must pass `promtool check rules`, and when evaluated on sample data it must produce the right value.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-69
      cd "$D" || exit 1
      [ -s rules/recording.yml ] || exit 1
      promtool check rules rules/recording.yml >/dev/null 2>&1 || exit 1
      T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
      cat > "$T/t.yml" <<EOF
      rule_files:
        - $D/rules/recording.yml
      evaluation_interval: 1m
      tests:
        - interval: 1m
          input_series:
            - series: 'http_requests_total{job="api",instance="a",code="200"}'
              values: '0+60x20'
            - series: 'http_requests_total{job="api",instance="b",code="500"}'
              values: '0+120x20'
            - series: 'http_requests_total{job="web",instance="c",code="200"}'
              values: '0+30x20'
          promql_expr_test:
            - expr: 'job:http_requests:rate5m'
              eval_time: 10m
              exp_samples:
                - labels: 'job:http_requests:rate5m{job="api"}'
                  value: 3
                - labels: 'job:http_requests:rate5m{job="web"}'
                  value: 0.5
      EOF
      promtool test rules "$T/t.yml" >/dev/null 2>&1
    hint_context: |
      Hint 1: Recording rules sit in a group like alerts, but each item has `record:` (the new series name) and `expr:` instead of `alert:`.
      Hint 2: The convention for the name is `level:metric:operations`: here `job:http_requests:rate5m` means aggregated to job level, from `http_requests`, as a 5 minute rate.
      Hint 3: `groups:` then `- name: rates`, `rules:` then `- record: job:http_requests:rate5m` and `expr: sum by (job) (rate(http_requests_total[5m]))`.
    explanation_context: |
      A recording rule evaluates its expression on a schedule and stores the result as a new series, so a dashboard reads one precomputed value instead of aggregating thousands of series each time, and alerts can build on it. The check feeds your rule file synthetic samples through `promtool test rules` and requires the exact per-job rates (3 and 0.5 requests per second), so the name and the expression both have to be right.
    solution_script: |
      cat > /home/labuser/work/day-69/rules/recording.yml <<'EOF'
      groups:
        - name: rates
          rules:
            - record: job:http_requests:rate5m
              expr: sum by (job) (rate(http_requests_total[5m]))
      EOF
  - id_key: unit-test
    title: Unit-test the alert
    points: 25
    is_stateful: true
    description: |
      Write `/home/labuser/work/day-69/tests/alerts_test.yml`, a `promtool test rules` file for `rules/alerts.yml` (use `rule_files: [../rules/alerts.yml]`). Feed it two instances: `a` with a 10% error ratio and `b` with a healthy 1%. Assert that `HighErrorRate` is not firing early (before the `for` time has elapsed) and that later it fires for `a` only, with the right labels and annotations. The test must pass, and it must be strict enough to fail if someone changes the rule's `for` duration, its threshold or its severity.
    verification_script: |
      D=/home/labuser/work/day-69

      cd "$D/tests" 2>/dev/null || exit 1
      [ -s alerts_test.yml ] || exit 1
      grep -q 'alert_rule_test' alerts_test.yml && grep -q 'exp_alerts' alerts_test.yml || exit 1
      promtool test rules alerts_test.yml >/dev/null 2>&1 || exit 1
      mutate() { # sed expression: the changed rule file must make the test fail
        local T; T=$(mktemp -d); mkdir "$T/rules" "$T/tests"
        cp "$D/rules/alerts.yml" "$T/rules/alerts.yml"; cp "$D/tests/alerts_test.yml" "$T/tests/"
        sed -i -E "$1" "$T/rules/alerts.yml"
        if cmp -s "$D/rules/alerts.yml" "$T/rules/alerts.yml"; then rm -rf "$T"; return 2; fi
        promtool test rules "$T/tests/alerts_test.yml" >/dev/null 2>&1; local rc=$?
        rm -rf "$T"; [ $rc -ne 0 ]
      }
      mutate 's/^( *for:).*/\1 30m/' || exit 1
      mutate 's/0\.05/0.0000001/' || exit 1
      mutate 's/severity: critical/severity: page/' || exit 1
    hint_context: |
      Hint 1: The test file has `rule_files`, an `evaluation_interval`, and `tests:` with `input_series` (each `series:` and `values:`) and `alert_rule_test` (each `eval_time`, `alertname`, `exp_alerts`).
      Hint 2: `values: '0+900x20'` means start at 0 and add 900 each interval, 20 times. 900 successes and 100 errors per minute is a 10% error ratio. An empty `exp_alerts: []` asserts the alert is not firing. Each expected alert lists `exp_labels` (all labels the alert has, including `instance` and `severity`) and `exp_annotations`.
      Hint 3: Check at `4m` that nothing fires yet (the rate window and the 5 minute `for` have not both passed) and at `10m` that `a` fires. Include instance `b` with a 1% ratio so that an always-true rule would be caught. Run `promtool test rules tests/alerts_test.yml`; mismatches print the expected and actual alerts.
    explanation_context: |
      `promtool test rules` replays synthetic samples through the rule engine on a simulated clock, so you can prove in seconds that an alert fires after the right delay, for the right series, with the right labels, which would take hours to see with real traffic. A test that only passes today is not enough: the check mutates your rule file three ways (a longer `for`, a threshold that is always exceeded, a different severity) and requires your test to fail for each, which is only possible if it contains both a not-firing and a firing assertion with exact labels.
    solution_script: |
      cat > /home/labuser/work/day-69/tests/alerts_test.yml <<'EOF'
      rule_files:
        - ../rules/alerts.yml
      evaluation_interval: 1m
      tests:
        - interval: 1m
          input_series:
            - series: 'http_requests_total{job="api",instance="a",code="200"}'
              values: '0+900x20'
            - series: 'http_requests_total{job="api",instance="a",code="500"}'
              values: '0+100x20'
            - series: 'http_requests_total{job="api",instance="b",code="200"}'
              values: '0+990x20'
            - series: 'http_requests_total{job="api",instance="b",code="500"}'
              values: '0+10x20'
          alert_rule_test:
            - eval_time: 4m
              alertname: HighErrorRate
              exp_alerts: []
            - eval_time: 10m
              alertname: HighErrorRate
              exp_alerts:
                - exp_labels:
                    instance: a
                    severity: critical
                  exp_annotations:
                    summary: High error rate
                    description: 'Error ratio above 5% on a'
      EOF
---

A dashboard needs someone to look at it. An alert looks for you. Today you write alert rules, check them with `promtool`, precompute a heavy expression with a recording rule and, most valuable of all, test alerts without waiting for a real outage.

## Anatomy of an alerting rule

Rules live in YAML files that Prometheus loads through `rule_files:` in its configuration. They are grouped; the rules of one group are evaluated in order on the group's interval (default: the global `evaluation_interval`).

```yaml
groups:
  - name: app
    rules:
      - alert: HighErrorRate
        expr: <PromQL, true while there are results>
        for: 5m
        labels: {severity: critical}
        annotations:
          summary: High error rate
          description: 'Error ratio above 5% on {{ $labels.instance }}'
```

While the expression returns series the alert is *pending*; after `for` of continuous truth it is *firing* and Prometheus sends it to Alertmanager every evaluation. Without `for`, a single noisy scrape pages someone; with a too long `for`, you learn about an outage late. Labels classify the alert and drive routing; annotations carry the text, and can use `{{ $labels.x }}` and `{{ $value }}`.

[[lab-task:1]]

## Checking rule files

`promtool check rules FILE` parses the YAML, the durations and every expression. Loading is all or nothing for a group, so one typo disables the alerts next to it. Run the check in CI and before every deploy.

[[lab-task:2]]

## Recording rules

A recording rule evaluates an expression regularly and stores the result as a new series with the name you give it. Use it when the same aggregation appears in many dashboards or alerts, or when a query is too slow to run on demand. The naming convention `level:metric:operations` (for example `job:http_requests:rate5m`) tells readers the aggregation level and what was done to the raw metric.

[[lab-task:3]]

## Unit-testing alerts

`promtool test rules` runs rules over synthetic series in simulated time. Series are written in a compact notation: `'0+900x20'` is "start at 0, add 900 each interval, 20 times"; `'1 1 0 0 _ 1'` is explicit values, `_` for a missing sample. For each `eval_time` you assert which alerts are active, with their exact labels and annotations (or none, with `exp_alerts: []`). Test both directions: it must fire when it should, and stay quiet when the data is healthy or the `for` time has not yet passed. Tests like these are what let you change a rule later without fear.

[[lab-task:4]]

```knowledge-check
{ "questions": [
  { "id": "d69-q1", "type": "mcq",
    "prompt": "An alert expression becomes true at 12:00 and stays true. The rule has for: 5m. What does Prometheus do at 12:03?",
    "options": [
      {"id": "a", "text": "The alert is pending and nothing is sent to Alertmanager yet"},
      {"id": "b", "text": "The alert is firing and sent to Alertmanager"},
      {"id": "c", "text": "The alert is deleted"},
      {"id": "d", "text": "It waits for the next config reload"}
    ],
    "correct": "a",
    "explanation": "for requires the condition to hold continuously for the whole period, 12:05 here. If it turns false before that, the pending state is dropped, which filters out short spikes." },
  { "id": "d69-q2", "type": "mcq",
    "prompt": "Why do teams write promtool unit tests for alerts instead of just checking that the file is valid?",
    "options": [
      {"id": "a", "text": "A valid file can still fire at the wrong time, for the wrong series, or never; tests prove the behaviour on controlled data"},
      {"id": "b", "text": "Valid files are rejected by Alertmanager"},
      {"id": "c", "text": "Tests make alerts evaluate faster"},
      {"id": "d", "text": "check rules does not parse PromQL"}
    ],
    "correct": "a",
    "explanation": "Syntax checks cannot tell whether an alert is correct. Simulated series let you assert pending, firing and silent cases without waiting for an outage." }
] }
```
