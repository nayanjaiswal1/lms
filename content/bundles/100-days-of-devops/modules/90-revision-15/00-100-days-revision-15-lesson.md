---
kind: lesson
stable_key: 100-days/revision-15/lesson
course: 100-days-of-devops
section: revision-15
section_title: 'Revision & Test 15: days 71 to 75'
section_position: 90
section_group: 'Block 7: Observability (days 66 to 75)'
title: 'Revision 15: Dashboards, logs, tracing and SLOs (days 71 to 75)'
estimated_minutes: 15
source:
  - original
---

The second half of the Observability block: how to keep dashboards in git, how to read and structure logs, how to follow a request across services, and how to turn all of it into an objective with an alert on the budget. Skim the recap, redo any lab you found slow, then take the test.

## Day 71: Dashboards as code

- A Grafana dashboard is JSON: `uid` (stable identity), `title`, `schemaVersion`, `panels` with unique `id`, `datasource`, `gridPos` on a 24 column grid and `targets[].expr`. Duplicate ids, missing uids, overlapping or overflowing panels and invalid queries are the usual defects.
- Validate in CI (`jq -e`), test queries against the data source, and provision: `provisioning/datasources/*.yml` and a dashboard provider (`type: file`, `options.path`). Dashboards reference the datasource by `uid`.

## Day 72: Logs

- Access logs are columns (`awk -F'"'`), application logs are JSONL (`jq 'select(.level == "ERROR")'`), system logs have a time and a tag (`journalctl --since --until -u` on a real host).
- Top-N is `sort | uniq -c | sort -rn`; narrow by time, then by component. Work backwards from the symptom to the first unusual event: the cause is often in a different log, earlier.

## Day 73: Structured logging

- One JSON object per line with fixed keys (`ts` in UTC ISO 8601, `level`, `msg`) plus context. Build JSON with an encoder (`jq --arg`), never string concatenation.
- Enforce a schema (types, enums, formats), not only key presence. A request id is created at the edge, passed on in a header, copied into every line, and validated when it comes from outside.

## Day 74: Tracing

- A trace is a tree of spans sharing a `traceId`; each span has `spanId`, `parentSpanId` (empty for the root), start and end time, status, attributes. Context propagation (`traceparent`) links services.
- Self time = duration minus the union of children. The critical path follows the child that ends last; only spans on it shorten the request.

## Day 75: SLI, SLO, error budget

- SLI = good / valid events (ratio of rates over a window). SLO = target over a period. Error budget = `100 - SLO`. Burn rate = observed error ratio / allowed error ratio.
- Page on a multi-window burn rate (14.4x over 1h and 5m for a 30 day SLO), ticket on a slow one (6x over 6h and 30m). `promtool test rules` proves an alert fires for an outage and stays quiet for a spike.
