---
kind: quiz
id_key: 100-days/revision-14/quiz
course: 100-days-of-devops
section: revision-14
section_title: Revision & Test 14
section_position: 84
title: "Test 14: Metrics, Prometheus, PromQL, alerts and Alertmanager"
position: 1
estimated_minutes: 15
source:
  - original
pass_percentage: 70
duration_minutes: 20
questions:
  - id_key: q1
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A dashboard graphs the raw value of a requests counter and shows a sudden cliff to near zero at 03:10, although traffic did not drop. What most likely happened?"
    options:
      - text: "The process restarted and the counter reset to zero; graphing rate() would not show the cliff"
        correct: true
      - text: "Prometheus deleted old samples"
      - text: "The metric type changed to gauge"
      - text: "The histogram buckets became non-cumulative"
    explanation: "A counter restarts from zero with its process. rate() detects the reset and treats the new value as the increase, so the graph stays smooth."
  - id_key: q2
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A developer adds the label customer_id to a metric. The service has 200,000 customers. What is the main risk?"
    options:
      - text: "Up to 200,000 series per metric and instance, which can exhaust Prometheus memory and slow every query"
        correct: true
      - text: "Counters will stop resetting"
      - text: "Prometheus will reject labels that are numbers"
      - text: "Alertmanager will group all alerts into one"
    explanation: "Series count multiplies with every distinct label value. Keep labels bounded and use logs or traces for per-customer detail."
  - id_key: q3
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A new service is deployed but its metrics never appear. In the targets API its health is down with the error connection refused. Which statement is correct?"
    options:
      - text: "Prometheus reached the host but nothing listens on that port, so check the exporter and the address in the scrape config; up is 0 for this target"
        correct: true
      - text: "The metric names are invalid, so the target is dropped"
      - text: "Prometheus pushes metrics, so the service must be reconfigured"
      - text: "The recording rules are failing"
    explanation: "Scraping is a pull: connection errors show up as health down, last error text and up equal to 0. Fix the target or its address."
  - id_key: q4
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "Which query gives the 99th percentile request latency of the whole service from a histogram http_request_duration_seconds?"
    options:
      - text: "histogram_quantile(0.99, sum by (le) (rate(http_request_duration_seconds_bucket[5m])))"
        correct: true
      - text: "histogram_quantile(0.99, http_request_duration_seconds_sum)"
      - text: "quantile(0.99, rate(http_request_duration_seconds_count[5m]))"
      - text: "avg(http_request_duration_seconds_bucket) * 0.99"
    explanation: "The quantile is estimated from bucket rates, summed across instances while keeping the le label. Averages or sums alone carry no distribution."
  - id_key: q5
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "An alert has for: 10m. Its expression is true for 4 minutes, false for one minute, and true again. What is its state after the second true period has lasted 4 minutes?"
    options:
      - text: "Pending, because the for timer restarts when the condition becomes false"
        correct: true
      - text: "Firing, because the total true time exceeds 5 minutes"
      - text: "Inactive, because it flapped"
      - text: "Firing, because the first period counts"
    explanation: "The condition must hold continuously for the full for duration. Any false evaluation resets the pending timer."
  - id_key: q6
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "You changed an alert threshold in a rules file. What best proves the change behaves as intended before it ships?"
    options:
      - text: "Run promtool check rules and promtool test rules with series that sit below and above the threshold"
        correct: true
      - text: "Reload production and wait for the next incident"
      - text: "Check that the file is valid YAML"
      - text: "Lower the evaluation interval"
    explanation: "Syntax checks cannot prove behaviour. Unit tests with healthy and failing series prove that it stays silent and fires where expected."
  - id_key: q7
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "Warnings on a host should stop notifying while a critical alert for the same alert on the same host is firing, but not hide warnings elsewhere. Which Alertmanager feature and setting do you use?"
    options:
      - text: "An inhibit rule with severity matchers and equal: [alertname, instance]"
        correct: true
      - text: "A silence created in advance for all warnings"
      - text: "group_by: [severity]"
      - text: "repeat_interval: 1h on the root route"
    explanation: "Inhibition mutes targets while a source is firing; the equal list restricts it to alerts that share those label values. Silences are manual and time-bound."
  - id_key: q8
    type: subjective
    difficulty: advanced
    points: 4
    prompt: >-
      Scenario: an e-commerce API runs as eight instances. Last week checkout failures went unnoticed for 40 minutes, and the week before a single bad deploy sent 60 separate pages. Design the monitoring and alerting
      path for the checkout error rate. Explain which metric types you would expose and with which labels, the PromQL expression and the rule settings (threshold, for duration, labels) you would alert on and why you prefer a ratio to a count, how you
      would prove the rule fires and does not fire early before shipping it, and how Alertmanager should group, route and inhibit so that the on-call person gets one useful notification and the team channel gets context. Name the commands or
      configuration keys you would use.
    multiple: false
    options: []
    explanation: "A strong answer covers: a counter http_requests_total with bounded labels (code, handler, instance) and a latency histogram; an error ratio sum(rate(errors[5m])) / sum(rate(total[5m])) per service (independent of traffic volume, unlike a raw count) with a threshold and a for duration balancing noise against detection time, severity and team labels, annotations with templates; promtool check rules and promtool test rules with firing, pending and healthy series, ideally a recording rule for the ratio; Alertmanager group_by alertname (and service) with group_wait/group_interval so 60 instance alerts become one notification, a route on severity=critical to the pager with continue to the chat channel, inhibition of warnings by the critical alert with equal labels, amtool check-config and amtool config routes test in CI, silences for planned maintenance. Extra credit for a dead-man's-switch or up-based alert for scrape failures and for linking a runbook in annotations."
---
