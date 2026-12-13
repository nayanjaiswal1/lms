---
kind: lesson
stable_key: 100-days/day-69/lesson
course: 100-days-of-devops
section: day-69-alert-rules
section_title: 'Day 69: Alert rules'
section_position: 82
section_group: 'Block 7: Observability (days 66 to 75)'
title: 'Day 69: Alerting and recording rules, tested with promtool'
estimated_minutes: 45
source:
  - original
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
