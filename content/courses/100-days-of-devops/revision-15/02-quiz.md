---
kind: quiz
id_key: 100-days/revision-15/quiz
course: 100-days-of-devops
section: revision-15
section_title: Revision & Test 15
section_position: 90
title: "Test 15: Dashboards, logs, tracing and SLOs"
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
    prompt: "Someone copies a panel in a dashboard JSON file and forgets to change its id. What is the most likely consequence?"
    options:
      - text: "Edits and links that rely on the panel id can hit the wrong panel, so a validator should reject duplicate ids"
        correct: true
      - text: "Grafana merges the two panels into one"
      - text: "Prometheus refuses to evaluate both queries"
      - text: "The dashboard uid changes"
    explanation: "Panel ids identify a panel inside a dashboard; duplicates make the UI and tooling confuse them. This is exactly the kind of mistake a CI check catches."
  - id_key: q2
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A user id is a good field in a log line but a bad label on a metric. Why?"
    options:
      - text: "Every distinct label value creates a new time series, so unbounded values exhaust metric storage; a log line just carries the value"
        correct: true
      - text: "Logs cannot hold numbers"
      - text: "Metrics are not allowed to contain strings"
      - text: "Labels are encrypted and cannot be queried"
    explanation: "Series count multiplies with each distinct label value. Logs and traces store per-event detail; metrics store aggregates with bounded labels."
  - id_key: q3
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A service logs the incoming X-Request-Id header verbatim, and an attacker sends a value containing a double quote and a newline. What is the right defence?"
    options:
      - text: "Accept only the expected format (for example 16 lowercase hex characters) and generate a fresh id otherwise, and encode logs with a real JSON encoder"
        correct: true
      - text: "Lower the log level"
      - text: "Truncate every header to 255 characters"
      - text: "Stop logging request ids"
    explanation: "Headers are untrusted input. Validating the shape keeps ids meaningful, and an encoder keeps the line valid even if something odd gets through."
  - id_key: q4
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "You keep 1 percent of traces chosen at random when the request starts. A rare request that took 30 seconds is missing. What would help?"
    options:
      - text: "Tail-based sampling: decide after the trace is complete and always keep slow or failed traces"
        correct: true
      - text: "A longer retention for metrics"
      - text: "Logging the trace id in lower case"
      - text: "Making the root span longer"
    explanation: "Random head sampling decides before anyone knows the request is interesting. Tail sampling keeps the traces that matter, at the cost of buffering spans until the trace ends."
  - id_key: q5
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A team promises a 99.99 percent SLO to its customers, but its only database dependency offers 99.9 percent availability and is used by every request. What follows?"
    options:
      - text: "The promise cannot be kept by design: the service is at best as available as its hard dependencies, so lower the SLO, add redundancy or remove the dependency from the critical path"
        correct: true
      - text: "Nothing; availabilities add up"
      - text: "The error budget doubles"
      - text: "It works if the alert thresholds are lowered"
    explanation: "Serial hard dependencies multiply availabilities, so the result cannot exceed the weakest one. An alert cannot fix an impossible objective."
  - id_key: q6
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "The error budget for the quarter is used up in week six. What does a sensible error budget policy say?"
    options:
      - text: "Pause risky feature releases and spend the team's time on reliability until the budget recovers"
        correct: true
      - text: "Raise the SLO so that the budget is bigger"
      - text: "Delete the alerts that fired"
      - text: "Continue as planned; budgets are only a report"
    explanation: "The budget is how reliability and feature work are balanced. Agreeing in advance what happens when it runs out removes the argument during an incident."
  - id_key: q7
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "An alert uses only the 1 hour burn-rate window. The incident is fixed at 10:00, yet the alert keeps firing until almost 11:00. Why, and what fixes it?"
    options:
      - text: "The hour-long window still contains the bad period; add a short window (for example 5 minutes) with and so it resets soon after recovery"
        correct: true
      - text: "Alertmanager is slow; raise group_wait"
      - text: "The for duration is too short"
      - text: "The SLO is too high"
    explanation: "A long window averages the past hour, so the average stays high after the fix. The short window tracks the present and ends the alert quickly."
  - id_key: q8
    type: subjective
    difficulty: advanced
    points: 4
    prompt: >-
      Scenario: you inherit a checkout API. The only alert is "CPU above 80 percent", the dashboard was built by hand in the Grafana UI, logs are free text, and last month customers saw failed payments for 25 minutes before anyone noticed. Describe how
      you would make the service observable and the next incident short. Cover how dashboards and datasources are stored, reviewed and loaded; what the log lines and request ids should look like and how you would use them to follow one failing payment across the gateway,
      orders and payments services; what a trace adds and what you would look at in it (self time, critical path); and how you would define an SLI and SLO for payment success, which burn-rate alerts you would write (windows, thresholds, severities), and how you would
      test them before shipping. Name the tools, commands or keys you would use.
    multiple: false
    options: []
    explanation: "A strong answer covers: dashboards as JSON/provisioning files in git with a CI validator (unique ids, uid, valid queries, datasource uid) and provisioned datasources; structured JSON logs (ts, level, msg, request_id) produced by an encoder, a schema checked in CI, a request id created at the edge, validated and propagated, jq/grep by id across services; traces with context propagation, reading self time to find the slow span and the critical path (the last-ending child) to find what to optimise; an SLI as good/valid ratio (non-5xx payments over all payments), an SLO such as 99.9 percent over 30 days and the resulting budget; multi-window burn-rate alerts (14.4x over 1h and 5m paging, 6x over 6h and 30m ticketing), alertmanager routing and inhibition, promtool check rules and promtool test rules with outage, spike and recovery scenarios; an error budget policy. Extra credit for symptom-based rather than cause-based alerting, tail sampling, and linking trace ids from logs."
---
