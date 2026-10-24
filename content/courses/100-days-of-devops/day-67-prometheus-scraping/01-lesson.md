---
kind: lesson
id_key: 100-days/day-67/lesson
course: 100-days-of-devops
section: day-67-prometheus-scraping
section_title: "Day 67: Prometheus scraping"
section_position: 80
title: "Day 67: Scrape configuration, promtool and the targets API"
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
    D=/home/labuser/work/day-67
    mkdir -p "$D/target" "$D/.orig"
    cat > "$D/target/metrics" <<'EOF'
    # HELP shop_orders_total Orders placed.
    # TYPE shop_orders_total counter
    shop_orders_total{region="eu"} 1520
    shop_orders_total{region="us"} 870
    # HELP shop_basket_items Items in open baskets.
    # TYPE shop_basket_items gauge
    shop_basket_items 17
    EOF
    # The scrape target the lesson talks about: a static page on port 8067.
    if ! curl -s -m 1 http://127.0.0.1:8067/metrics >/dev/null 2>&1; then
      setsid python3 -m http.server 8067 --bind 127.0.0.1 --directory "$D/target" >/dev/null 2>&1 </dev/null &
    fi
    if [ ! -e "$D/.seeded" ]; then
      cat > "$D/broken.yml" <<'EOF'
    global:
      scrape_interval: 15 seconds
    scrape_config:
      - job_name: web
        static_configs:
          - targets: ["localhost:8067"]
      - job_name: db
        static_configs:
          - targets: localhost:9100
    EOF
      cp "$D/broken.yml" "$D/.orig/broken.yml"
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: config
    title: Write prometheus.yml
    points: 25
    is_stateful: true
    description: |
      In `/home/labuser/work/day-67/prometheus.yml` write a Prometheus configuration with a global `scrape_interval` of `5s` and two scrape jobs: `prometheus` scraping itself at `localhost:9090`, and `app` scraping `localhost:8067` (a metrics page the lab setup already serves from `target/metrics`) with the extra target label `env: lab`. The file must pass `promtool check config`.
    verification_script: |
      D=/home/labuser/work/day-67
      # Start a private Prometheus on 19067 with CFG; targets appear in the API once discovery has run.
      start_prom() {
        T=$(mktemp -d)
        ( cd "$D" && exec prometheus --config.file="$1" --storage.tsdb.path="$T/d" --web.listen-address=127.0.0.1:19067 ) >"$T/log" 2>&1 </dev/null &
        P=$!
        trap 'kill $P 2>/dev/null; wait $P 2>/dev/null; rm -rf "$T"' EXIT
        for i in $(seq 1 60); do
          n=$(curl -s -m 1 http://127.0.0.1:19067/api/v1/targets 2>/dev/null | jq '.data.activeTargets | length' 2>/dev/null)
          [ "${n:-0}" -gt 0 ] && return 0
          sleep 0.3
        done
        return 1
      }
      has_target() { # job url [label=value]
        curl -s -m 3 http://127.0.0.1:19067/api/v1/targets | jq -e --arg j "$1" --arg u "$2" '.data.activeTargets[] | select(.labels.job==$j and .scrapeUrl==$u)' >/dev/null
      }

      cd "$D" || exit 1
      [ -s prometheus.yml ] || exit 1
      promtool check config prometheus.yml >/dev/null 2>&1 || exit 1
      start_prom prometheus.yml || exit 1
      has_target prometheus http://localhost:9090/metrics || exit 1
      curl -s http://127.0.0.1:19067/api/v1/targets | jq -e '.data.activeTargets[] | select(.labels.job=="app" and .scrapeUrl=="http://localhost:8067/metrics" and .labels.env=="lab" and .scrapeInterval=="5s")' >/dev/null
    hint_context: |
      Hint 1: The top-level keys are `global:` (defaults such as `scrape_interval`) and `scrape_configs:` (a list; each item has a `job_name` and `static_configs`).
      Hint 2: `static_configs` is a list of `{targets: [...], labels: {...}}`. Targets are `host:port`; the path defaults to `/metrics`. Labels set here are added to every series from those targets.
      Hint 3: `global:` then `  scrape_interval: 5s`, then `scrape_configs:` with `- job_name: app`, `static_configs:`, `- targets: ["localhost:8067"]`, `labels: {env: lab}`. Validate with `promtool check config prometheus.yml`.
    explanation_context: |
      A scrape job is a name plus a way to find targets; Prometheus adds `job` and `instance` labels automatically. The check runs a real Prometheus on a private port with your file and reads its target list from the API, so what it verifies is what Prometheus actually understood: the jobs, the scrape URLs, the `env` label and the 5 second interval, not just valid YAML.
    solution_script: |
      cat > /home/labuser/work/day-67/prometheus.yml <<'EOF'
      global:
        scrape_interval: 5s
      scrape_configs:
        - job_name: prometheus
          static_configs:
            - targets: ["localhost:9090"]
        - job_name: app
          static_configs:
            - targets: ["localhost:8067"]
              labels:
                env: lab
      EOF
  - id_key: validate
    title: Fix a broken config with promtool
    points: 25
    is_stateful: true
    description: |
      The setup left `/home/labuser/work/day-67/broken.yml`, a configuration with several mistakes. Run `promtool check config broken.yml`, fix the file in place until it passes, and keep its intent: a job `web` scraping `localhost:8067` and a job `db` scraping `localhost:9100`.
    verification_script: |
      D=/home/labuser/work/day-67
      # Start a private Prometheus on 19067 with CFG; targets appear in the API once discovery has run.
      start_prom() {
        T=$(mktemp -d)
        ( cd "$D" && exec prometheus --config.file="$1" --storage.tsdb.path="$T/d" --web.listen-address=127.0.0.1:19067 ) >"$T/log" 2>&1 </dev/null &
        P=$!
        trap 'kill $P 2>/dev/null; wait $P 2>/dev/null; rm -rf "$T"' EXIT
        for i in $(seq 1 60); do
          n=$(curl -s -m 1 http://127.0.0.1:19067/api/v1/targets 2>/dev/null | jq '.data.activeTargets | length' 2>/dev/null)
          [ "${n:-0}" -gt 0 ] && return 0
          sleep 0.3
        done
        return 1
      }
      has_target() { # job url [label=value]
        curl -s -m 3 http://127.0.0.1:19067/api/v1/targets | jq -e --arg j "$1" --arg u "$2" '.data.activeTargets[] | select(.labels.job==$j and .scrapeUrl==$u)' >/dev/null
      }

      cd "$D" || exit 1
      [ -s broken.yml ] || exit 1
      promtool check config broken.yml >/dev/null 2>&1 || exit 1
      start_prom broken.yml || exit 1
      has_target web http://localhost:8067/metrics || exit 1
      has_target db http://localhost:9100/metrics
    hint_context: |
      Hint 1: `promtool check config` reports the first problem it finds; fix it and run it again until it says SUCCESS. Read the line number in the message.
      Hint 2: Three things are wrong: a duration is written with a space and a long unit, the list key has the wrong name, and one `targets` value is a string where a list is required.
      Hint 3: Durations are like `15s` or `1m`. The key is `scrape_configs`. A list in YAML flow style is `["localhost:9100"]`.
    explanation_context: |
      `promtool check config` uses the same parser as the server, so a file that passes will load; running it before every deploy or reload is cheap insurance, and a failed reload keeps the old configuration running. The check also starts Prometheus with your fixed file and confirms both jobs resolve to the expected scrape URLs, so deleting a job to make the check pass fails.
    solution_script: |
      cat > /home/labuser/work/day-67/broken.yml <<'EOF'
      global:
        scrape_interval: 15s
      scrape_configs:
        - job_name: web
          static_configs:
            - targets: ["localhost:8067"]
        - job_name: db
          static_configs:
            - targets: ["localhost:9100"]
      EOF
  - id_key: run
    title: Run Prometheus and confirm the target is up
    points: 25
    is_stateful: true
    description: |
      Start Prometheus in the background from `/home/labuser/work/day-67` with your `prometheus.yml`, its data in the directory `data`, listening on `127.0.0.1:9090`. Within a few seconds the `app` target must be healthy. Confirm it yourself through the HTTP API (`/api/v1/targets` and the query `up`). Leave it running.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-67
      A=http://127.0.0.1:9090
      curl -s -m 3 $A/api/v1/status/buildinfo | jq -e '.data.version' >/dev/null || exit 1
      curl -s -m 3 $A/api/v1/status/config | jq -er '.data.yaml' | grep -q 'job_name: app' || exit 1
      [ -d "$D/data" ] && ls "$D/data" | grep -q . || exit 1
      for i in $(seq 1 15); do
        v=$(curl -s -m 3 $A/api/v1/query --data-urlencode 'query=up{job="app"}' | jq -r '.data.result[0].value[1] // empty')
        [ "$v" = "1" ] && break
        sleep 1
      done
      [ "$v" = "1" ] || exit 1
      curl -s -m 3 $A/api/v1/targets | jq -e '.data.activeTargets[] | select(.labels.job=="app" and .health=="up" and .lastError=="")' >/dev/null
    hint_context: |
      Hint 1: Prometheus needs two flags in practice: `--config.file=` and `--storage.tsdb.path=`. Run it with `&` so you keep the terminal, and send its output to a file.
      Hint 2: `prometheus --config.file=prometheus.yml --storage.tsdb.path=data --web.listen-address=127.0.0.1:9090 > prometheus.log 2>&1 &`
      Hint 3: Check: `curl -s localhost:9090/api/v1/targets | jq '.data.activeTargets[] | {job: .labels.job, health}'` and `curl -s localhost:9090/api/v1/query --data-urlencode 'query=up' | jq '.data.result'`. Look at `prometheus.log` if it does not start.
    explanation_context: |
      The metric `up` is created by Prometheus itself for every target: 1 when the last scrape succeeded, 0 when it failed. It is the first thing to alert on. The check talks to your running server (the one on 9090), confirms it loaded a config containing the `app` job, and waits for a successful scrape, so a server on that port that is not Prometheus, or a target that does not respond, fails.
    solution_script: |
      cd /home/labuser/work/day-67
      setsid prometheus --config.file=prometheus.yml --storage.tsdb.path=data --web.listen-address=127.0.0.1:9090 >prometheus.log 2>&1 </dev/null &
      sleep 1
  - id_key: reload
    title: Add a target and reload without restarting
    points: 25
    is_stateful: true
    description: |
      Start `node_exporter` (already installed) in the background on `127.0.0.1:9100`, add a third job `node` that scrapes `localhost:9100` to `prometheus.yml`, and make the running Prometheus pick up the change without stopping it. Both `up{job="node"}` and `up{job="app"}` must be 1 afterwards, and the server must report that its last config reload succeeded.
    verification_script: |
      #!/bin/bash
      A=http://127.0.0.1:9090
      curl -s -m 3 $A/api/v1/status/runtimeinfo | jq -e '.data.reloadConfigSuccess == true' >/dev/null || exit 1
      s=$(date -d "$(curl -s -m 3 $A/api/v1/status/runtimeinfo | jq -r .data.startTime)" +%s) || exit 1
      c=$(date -d "$(curl -s -m 3 $A/api/v1/status/runtimeinfo | jq -r .data.lastConfigTime)" +%s) || exit 1
      [ $((c - s)) -ge 2 ] || exit 1
      for i in $(seq 1 20); do
        n=$(curl -s -m 3 $A/api/v1/query --data-urlencode 'query=up{job="node"}' | jq -r '.data.result[0].value[1] // empty')
        a=$(curl -s -m 3 $A/api/v1/query --data-urlencode 'query=up{job="app"}' | jq -r '.data.result[0].value[1] // empty')
        [ "$n" = "1" ] && [ "$a" = "1" ] && exit 0
        sleep 1
      done
      exit 1
    hint_context: |
      Hint 1: `node_exporter --web.listen-address=127.0.0.1:9100 > node.log 2>&1 &` starts it. Prometheus rereads its configuration when it gets the signal SIGHUP.
      Hint 2: Edit `prometheus.yml` first and run `promtool check config prometheus.yml`. Then send the signal to the process: `kill -HUP $(pgrep -x prometheus)`. (A `--web.enable-lifecycle` server could also take `POST /-/reload`, but you did not start yours with it.)
      Hint 3: Add under `scrape_configs:` the job `- job_name: node` with `static_configs` `- targets: ["localhost:9100"]`, then reload and wait one scrape interval.
    explanation_context: |
      A reload is how configuration changes reach a running server without losing its in-memory state and with no gap in scraping. If the new file is invalid the reload fails and the old configuration stays active, which is why you validate first. The check requires a successful reload that happened well after the process started, so starting a second server or restarting it does not count as a reload of the same one.
    solution_script: |
      cd /home/labuser/work/day-67
      setsid node_exporter --web.listen-address=127.0.0.1:9100 >node.log 2>&1 </dev/null &
      cat > prometheus.yml <<'EOF'
      global:
        scrape_interval: 5s
      scrape_configs:
        - job_name: prometheus
          static_configs:
            - targets: ["localhost:9090"]
        - job_name: app
          static_configs:
            - targets: ["localhost:8067"]
              labels:
                env: lab
        - job_name: node
          static_configs:
            - targets: ["localhost:9100"]
      EOF
      promtool check config prometheus.yml >/dev/null
      sleep 3
      kill -HUP "$(pgrep -x prometheus | head -n1)"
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
