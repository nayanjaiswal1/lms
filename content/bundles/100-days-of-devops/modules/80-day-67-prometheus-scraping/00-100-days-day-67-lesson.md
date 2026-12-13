---
kind: lesson
stable_key: 100-days/day-67/lesson
course: 100-days-of-devops
section: day-67-prometheus-scraping
section_title: 'Day 67: Prometheus scraping'
section_position: 80
section_group: 'Block 7: Observability (days 66 to 75)'
title: 'Day 67: Scrape configuration, promtool and the targets API'
estimated_minutes: 45
source:
  - original
---

Prometheus does not receive data; it fetches it. A configuration file tells it where to look and how often. Today you write one, check it with the tool that ships with Prometheus, run the server and prove from its own API that scraping works.

## The scrape configuration

A configuration has a `global` section with defaults and a list of `scrape_configs`. Each scrape config is a job: a name, a way to find targets and optional settings (`metrics_path`, `scrape_interval`, `relabel_configs`). The simplest way to find targets is `static_configs`, a fixed list of `host:port` values, optionally with labels attached to everything scraped from them.

```yaml
global:
  scrape_interval: 15s
scrape_configs:
  - job_name: app
    static_configs:
      - targets: ["localhost:8067"]
        labels:
          env: lab
```

Prometheus adds two labels to every series: `job` (from the job name) and `instance` (the target address). The `scrape_interval` trades resolution for load; 15 s to 1 min is typical, and alert and recording rules are evaluated on their own interval. Write the config described in the task.

[[lab-task:1]]

## Validating before deploying

A typo in a configuration file should never be found by a running server. `promtool` loads the same parser the server uses and reports the location of the first error.

```bash
promtool check config prometheus.yml
```

Durations need the compact form (`15s`, `5m`, `2h`), keys are exact (`scrape_configs`, not `scrape_config`), and `targets` is a list. Put this command in CI for every configuration repository.

[[lab-task:2]]

## Running the server and reading the API

The server needs a configuration file and a place to store its time series database (TSDB). Its web port serves a UI and an HTTP API under `/api/v1/`, which is what dashboards and scripts use.

```bash
prometheus --config.file=prometheus.yml --storage.tsdb.path=data --web.listen-address=127.0.0.1:9090 > prometheus.log 2>&1 &
curl -s localhost:9090/api/v1/targets | jq '.data.activeTargets[] | {job: .labels.job, health, lastError}'
curl -s localhost:9090/api/v1/query --data-urlencode 'query=up' | jq '.data.result'
```

Every target gets a synthetic series `up`: 1 if the last scrape worked, 0 if it failed. The target list shows `health` and the last error text (connection refused, bad status, parse failure), which makes it the first place to look when data is missing.

[[lab-task:3]]

## Adding a target and reloading

Targets change often. Prometheus reloads its configuration on the signal `SIGHUP`, or with `POST /-/reload` if it was started with `--web.enable-lifecycle`. A reload applies the new jobs without restarting, keeps the data and, when the new file is invalid, leaves the old configuration in place and records the failure in `prometheus_config_last_reload_successful`. `node_exporter` is the standard exporter for host metrics (CPU, memory, disk, network) and listens on port 9100 by default.

[[lab-task:4]]

```knowledge-check
{ "questions": [
  { "id": "d67-q1", "type": "mcq",
    "prompt": "A target disappears from your dashboards. Which single metric did Prometheus record for it that tells you whether the last scrape worked?",
    "options": [
      {"id": "a", "text": "up, which is 1 for a successful scrape and 0 for a failed one"},
      {"id": "b", "text": "scrape_ok, which is only created if you add it to the config"},
      {"id": "c", "text": "instance, which counts failures"},
      {"id": "d", "text": "There is none; you have to read the server log"}
    ],
    "correct": "a",
    "explanation": "Prometheus generates up for every target on every scrape. The targets API also shows health and the last error text." },
  { "id": "d67-q2", "type": "mcq",
    "prompt": "You edit prometheus.yml on a running server but make a YAML mistake and send SIGHUP. What happens?",
    "options": [
      {"id": "a", "text": "The reload fails, the old configuration keeps running and the failure is recorded"},
      {"id": "b", "text": "The server exits"},
      {"id": "c", "text": "The server runs with the half-parsed file"},
      {"id": "d", "text": "The data directory is deleted"}
    ],
    "correct": "a",
    "explanation": "A failed reload is not applied. Run promtool check config first so you find the problem before the signal." }
] }
```
