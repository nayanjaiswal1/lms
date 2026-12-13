---
kind: lesson
stable_key: 100-days/day-71/lesson
course: 100-days-of-devops
section: day-71-grafana-dashboards-as-code
section_title: 'Day 71: Grafana dashboards as code'
section_position: 85
section_group: 'Block 7: Observability (days 66 to 75)'
title: 'Day 71: Dashboard JSON, validation and provisioning'
estimated_minutes: 45
source:
  - original
---

A dashboard that exists only in a web UI has no history, no review and no way back. Grafana stores dashboards as JSON and loads datasources and dashboards from files at start, so the whole thing can live in git. There is no Grafana in this lab; you will write and test the same JSON and YAML, and check the queries against a real Prometheus.

## A dashboard is a JSON document

The top level holds `uid` (stable identity, used in URLs and provisioning), `title`, `schemaVersion` (the format version Grafana migrates from) and `panels`. A panel has a unique `id`, a `type` (`timeseries`, `stat`, `table`), a `title`, a `datasource`, a `gridPos` and `targets`. Each target carries the query in `expr`.

```json
{"uid": "api-overview", "title": "API overview", "schemaVersion": 39,
 "panels": [
  {"id": 1, "type": "timeseries", "title": "Request rate",
   "datasource": {"type": "prometheus", "uid": "prom"},
   "gridPos": {"h": 8, "w": 12, "x": 0, "y": 0},
   "targets": [{"refId": "A", "expr": "sum(rate(http_requests_total[5m]))"}]}]}
```

The grid is 24 columns wide and each unit of height is a row of about 30 pixels. `x` and `w` are columns, `y` and `h` are rows. Panels that overlap are pushed down by the UI, which is rarely what the author meant. Grafana expands variables such as `$__rate_interval` at render time; in this lab use fixed windows because nothing expands them.

[[lab-task:1]]

## Finding and fixing structural problems

Dashboards exported from a UI and edited by hand accumulate defects: missing uids, duplicate ids after a copy and paste, panels sitting on top of each other, queries with a typo. `jq` is the right tool to inspect them (`jq '.panels[] | {id, title, gridPos}'`), and a running Prometheus is the right tool to test an expression: the HTTP API returns an `error` field for a bad one.

[[lab-task:2]]

## A validator for the pipeline

Write the rules down once and run them on every change. A few lines of `jq` with `-e` is enough: `-e` makes the exit code follow the result, so `jq -e 'EXPRESSION' file && echo valid` works in a shell or a CI job. A good validator tests many different mistakes, not just the one that happened last week.

[[lab-task:3]]

## Provisioning

Grafana reads `provisioning/datasources/*.yml` and `provisioning/dashboards/*.yml` at start. A datasource file lists connections (name, type, `uid`, `url`, `isDefault`). A dashboard provider names a folder to watch (`type: file`, `options.path`), and every JSON file in it becomes a dashboard. Because dashboards refer to the datasource `uid`, rename one without the other and every panel breaks.

```yaml
apiVersion: 1
datasources:
  - name: Prometheus
    type: prometheus
    uid: prom
    url: http://prometheus:9090
```

[[lab-task:4]]

```knowledge-check
{ "questions": [
  { "id": "d71-q1", "type": "mcq",
    "prompt": "A teammate renames the Prometheus datasource in the provisioning file but leaves its uid alone. What happens to the dashboards?",
    "options": [
      {"id": "a", "text": "They keep working, because panels refer to the datasource by uid"},
      {"id": "b", "text": "Every panel shows an error because the name changed"},
      {"id": "c", "text": "Grafana deletes the dashboards"},
      {"id": "d", "text": "Only panels in the first row are affected"}
    ],
    "correct": "a",
    "explanation": "Dashboards reference the datasource uid, which stays the same. Changing the uid is what breaks every panel." },
  { "id": "d71-q2", "type": "mcq",
    "prompt": "Why does a CI job that runs a dashboard validator help more than reviewing the JSON by eye?",
    "options": [
      {"id": "a", "text": "It catches duplicate ids, missing uids and empty queries that are easy to miss in a large diff"},
      {"id": "b", "text": "It makes the dashboards load faster"},
      {"id": "c", "text": "It removes the need for a Prometheus server"},
      {"id": "d", "text": "It converts the dashboards to YAML"}
    ],
    "correct": "a",
    "explanation": "Mechanical rules are checked the same way every time; reviewers are better spent on what the panels should show." }
] }
```
