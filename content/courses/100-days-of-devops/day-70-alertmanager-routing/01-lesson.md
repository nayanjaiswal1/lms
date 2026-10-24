---
kind: lesson
id_key: 100-days/day-70/lesson
course: 100-days-of-devops
section: day-70-alertmanager-routing
section_title: "Day 70: Alertmanager routing"
section_position: 83
title: "Day 70: Route trees, receivers, amtool and inhibition"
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
    D=/home/labuser/work/day-70
    mkdir -p "$D/.orig"
    if [ ! -e "$D/.seeded" ]; then
      cat > "$D/broken.yml" <<'EOF'
    route:
      receiver: ops
      group_by: [alertname]
      group_wait: 30 seconds
      routes:
        - match:
            severity: critical
          receiver: oncall
        - matchers:
            - team = "payments"
          receiver: payments-team
    receivers:
      - name: ops
      - name: payments-team
        webhook_configs:
          - url: localhost:5001
    EOF
      cp "$D/broken.yml" "$D/.orig/broken.yml"
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: route-tree
    title: Build a routing tree
    points: 25
    is_stateful: true
    description: |
      Write `/home/labuser/work/day-70/alertmanager.yml`. The root route has the default receiver `default` and groups alerts by `alertname`. Two child routes: alerts with `severity="critical"` go to receiver `pager`, alerts with `team="database"` go to receiver `db-team`. Define the three receivers (give `pager` and `db-team` a `webhook_configs` entry with `url: http://localhost:5001/`; the lab has no outside network, so webhooks stand in for Slack, email and PagerDuty). The file must pass `amtool check-config`.
    verification_script: |
      D=/home/labuser/work/day-70
      A=http://127.0.0.1:19070
      # Run a private Alertmanager on 19070 with config $1 (cluster mode off).
      start_am() {
        T=$(mktemp -d)
        alertmanager --config.file="$1" --storage.path="$T/d" --web.listen-address=127.0.0.1:19070 --cluster.listen-address= >"$T/log" 2>&1 </dev/null &
        P=$!
        trap 'kill $P 2>/dev/null; wait $P 2>/dev/null; rm -rf "$T"' EXIT
        for i in $(seq 1 60); do curl -sf -m 1 $A/-/ready >/dev/null 2>&1 && return 0; sleep 0.3; done
        return 1
      }
      post() { # alertname instance severity [team]
        printf '[{"labels":{"alertname":"%s","instance":"%s","severity":"%s"}}]' "$1" "$2" "$3" |
          curl -s -m 3 -XPOST -H 'Content-Type: application/json' -d @- $A/api/v2/alerts >/dev/null
      }
      rt() { amtool config routes test --config.file="$CFG" "$@" 2>/dev/null; }  # prints receivers

      CFG=$D/alertmanager.yml
      [ -s "$CFG" ] || exit 1
      amtool check-config "$CFG" >/dev/null 2>&1 || exit 1
      [ "$(rt severity=critical)" = "pager" ] || exit 1
      [ "$(rt team=database)" = "db-team" ] || exit 1
      [ "$(rt alertname=Other)" = "default" ] || exit 1
      start_am "$CFG" || exit 1
      post HighErrorRate a critical; post HighErrorRate b critical
      for i in $(seq 1 15); do
        curl -s -m 3 $A/api/v2/alerts/groups | jq -e '[.[] | select(.receiver.name=="pager")] | length==1 and (.[0].alerts|length)==2 and (.[0].labels|keys)==["alertname"]' >/dev/null && exit 0
        sleep 0.5
      done
      exit 1
    hint_context: |
      Hint 1: The structure is `route:` (with `receiver`, `group_by`, and a `routes:` list of children, each with `matchers` and a `receiver`) and a top-level `receivers:` list of `- name: ...` entries.
      Hint 2: A matcher is written `severity="critical"` (equals), `=~` for a regex. In YAML put each in a list item: `matchers: ['severity="critical"']`. The first matching child wins unless it has `continue: true`.
      Hint 3: Test without running anything: `amtool config routes test --config.file=alertmanager.yml severity=critical` prints the receiver that would be used; `amtool config routes show --config.file=alertmanager.yml` draws the tree.
    explanation_context: |
      Alertmanager receives alerts from Prometheus, deduplicates, groups, routes and notifies. Routing is a tree: an alert enters at the root, descends into the first child whose matchers fit (or several, with `continue`) and uses that node's receiver; if none matches, the root's default receiver is used. `group_by` decides which alerts are batched into one notification: all `HighErrorRate` alerts together instead of a page per instance. The check does not just read your file: it runs `amtool` route tests and then starts a real Alertmanager, sends it two alerts and confirms they arrive as one group for the pager.
    solution_script: |
      cat > /home/labuser/work/day-70/alertmanager.yml <<'EOF'
      route:
        receiver: default
        group_by: [alertname]
        routes:
          - matchers: ['severity="critical"']
            receiver: pager
          - matchers: ['team="database"']
            receiver: db-team
      receivers:
        - name: default
        - name: pager
          webhook_configs:
            - url: http://localhost:5001/
        - name: db-team
          webhook_configs:
            - url: http://localhost:5001/
      EOF
  - id_key: fix-config
    title: Fix a broken Alertmanager config
    points: 25
    is_stateful: true
    description: |
      `/home/labuser/work/day-70/broken.yml` does not load: it has a bad duration, a route to a receiver that does not exist, and a URL that is not valid. Use `amtool check-config` to find the problems and fix the file in place. Keep its meaning: critical alerts go to `oncall` (add that receiver, with a webhook), `team="payments"` alerts go to `payments-team`, everything else to `ops`.
    verification_script: |
      D=/home/labuser/work/day-70
      A=http://127.0.0.1:19070
      # Run a private Alertmanager on 19070 with config $1 (cluster mode off).
      start_am() {
        T=$(mktemp -d)
        alertmanager --config.file="$1" --storage.path="$T/d" --web.listen-address=127.0.0.1:19070 --cluster.listen-address= >"$T/log" 2>&1 </dev/null &
        P=$!
        trap 'kill $P 2>/dev/null; wait $P 2>/dev/null; rm -rf "$T"' EXIT
        for i in $(seq 1 60); do curl -sf -m 1 $A/-/ready >/dev/null 2>&1 && return 0; sleep 0.3; done
        return 1
      }
      post() { # alertname instance severity [team]
        printf '[{"labels":{"alertname":"%s","instance":"%s","severity":"%s"}}]' "$1" "$2" "$3" |
          curl -s -m 3 -XPOST -H 'Content-Type: application/json' -d @- $A/api/v2/alerts >/dev/null
      }
      rt() { amtool config routes test --config.file="$CFG" "$@" 2>/dev/null; }  # prints receivers

      CFG=$D/broken.yml
      [ -s "$CFG" ] || exit 1
      amtool check-config "$CFG" >/dev/null 2>&1 || exit 1
      [ "$(rt severity=critical)" = "oncall" ] || exit 1
      [ "$(rt team=payments)" = "payments-team" ] || exit 1
      [ "$(rt alertname=Other)" = "ops" ] || exit 1
      grep -q 'oncall' "$CFG" || exit 1
      start_am "$CFG"
    hint_context: |
      Hint 1: `amtool check-config broken.yml` reports one problem at a time. A duration needs the compact form like `30s`.
      Hint 2: A route may only name a receiver that is defined under `receivers:`. A webhook `url` needs a scheme: `http://` or `https://`.
      Hint 3: Add `- name: oncall` with `webhook_configs: [{url: http://localhost:5001/}]`, change `30 seconds` to `30s`, and make the payments URL `http://localhost:5001/`.
    explanation_context: |
      `amtool check-config` loads the file with the server's own parser and also verifies references between sections, so it finds undefined receivers and unusable URLs before a deploy. Alertmanager with an invalid file refuses to start, and on reload keeps the old one, so a typo found in CI never costs you pages. The check then proves the routing meaning survived (critical to oncall, payments to payments-team, rest to ops) and that a real Alertmanager can load the result.
    solution_script: |
      cat > /home/labuser/work/day-70/broken.yml <<'EOF'
      route:
        receiver: ops
        group_by: [alertname]
        group_wait: 30s
        routes:
          - match:
              severity: critical
            receiver: oncall
          - matchers:
              - team = "payments"
            receiver: payments-team
      receivers:
        - name: ops
        - name: oncall
          webhook_configs:
            - url: http://localhost:5001/
        - name: payments-team
          webhook_configs:
            - url: http://localhost:5001/
      EOF
  - id_key: continue
    title: Notify two receivers with continue
    points: 25
    is_stateful: true
    description: |
      Change `/home/labuser/work/day-70/alertmanager.yml` so that every critical alert notifies both `pager` and a new receiver `slack-all` (a webhook receiver like the others), warning alerts (`severity="warning"`) notify only `slack-all`, `team="database"` alerts still go to `db-team`, and everything else still goes to `default`. Use `amtool config routes test` to prove it, with `--verify.receivers` for the expected list.
    verification_script: |
      D=/home/labuser/work/day-70
      A=http://127.0.0.1:19070
      # Run a private Alertmanager on 19070 with config $1 (cluster mode off).
      start_am() {
        T=$(mktemp -d)
        alertmanager --config.file="$1" --storage.path="$T/d" --web.listen-address=127.0.0.1:19070 --cluster.listen-address= >"$T/log" 2>&1 </dev/null &
        P=$!
        trap 'kill $P 2>/dev/null; wait $P 2>/dev/null; rm -rf "$T"' EXIT
        for i in $(seq 1 60); do curl -sf -m 1 $A/-/ready >/dev/null 2>&1 && return 0; sleep 0.3; done
        return 1
      }
      post() { # alertname instance severity [team]
        printf '[{"labels":{"alertname":"%s","instance":"%s","severity":"%s"}}]' "$1" "$2" "$3" |
          curl -s -m 3 -XPOST -H 'Content-Type: application/json' -d @- $A/api/v2/alerts >/dev/null
      }
      rt() { amtool config routes test --config.file="$CFG" "$@" 2>/dev/null; }  # prints receivers

      CFG=$D/alertmanager.yml
      [ -s "$CFG" ] || exit 1
      amtool check-config "$CFG" >/dev/null 2>&1 || exit 1
      [ "$(rt severity=critical)" = "pager,slack-all" ] || exit 1
      [ "$(rt severity=warning)" = "slack-all" ] || exit 1
      [ "$(rt team=database)" = "db-team" ] || exit 1
      [ "$(rt alertname=Other)" = "default" ] || exit 1
      start_am "$CFG" || exit 1
      post Hi a critical
      for i in $(seq 1 15); do
        curl -s -m 3 $A/api/v2/alerts/groups | jq -e '[.[].receiver.name] | sort == ["pager","slack-all"]' >/dev/null && exit 0
        sleep 0.5
      done
      exit 1
    hint_context: |
      Hint 1: A route stops the search at the first matching child unless it has `continue: true`; with `continue` Alertmanager keeps looking at the following siblings and an alert can use several receivers.
      Hint 2: Order matters: put the `pager` route first with `continue: true`, then a route for `severity=~"warning|critical"` to `slack-all`, then the database route.
      Hint 3: Verify with `amtool config routes test --config.file=alertmanager.yml --verify.receivers=pager,slack-all severity=critical`; it exits 1 and warns when the receivers differ.
    explanation_context: |
      `continue` turns the tree from first-match into a pipeline: the pager route notifies and lets the alert fall through to the chat route. The matcher `severity=~"warning|critical"` is a regular expression, anchored on the whole value. `amtool config routes test` evaluates the tree offline, so you can test every case before shipping. The check also posts a critical alert to a real Alertmanager and requires it to show up for both receivers.
    solution_script: |
      cat > /home/labuser/work/day-70/alertmanager.yml <<'EOF'
      route:
        receiver: default
        group_by: [alertname]
        routes:
          - matchers: ['severity="critical"']
            receiver: pager
            continue: true
          - matchers: ['severity=~"warning|critical"']
            receiver: slack-all
          - matchers: ['team="database"']
            receiver: db-team
      receivers:
        - name: default
        - name: pager
          webhook_configs:
            - url: http://localhost:5001/
        - name: slack-all
          webhook_configs:
            - url: http://localhost:5001/
        - name: db-team
          webhook_configs:
            - url: http://localhost:5001/
      EOF
  - id_key: inhibit
    title: Inhibit noisy alerts
    points: 25
    is_stateful: true
    description: |
      When an instance is critical, its warnings add nothing. Add an `inhibit_rules` entry to `/home/labuser/work/day-70/alertmanager.yml`: a firing alert with `severity="critical"` mutes alerts with `severity="warning"` that have the same `alertname` and `instance`. Keep the routing from the previous tasks working.
    verification_script: |
      D=/home/labuser/work/day-70
      A=http://127.0.0.1:19070
      # Run a private Alertmanager on 19070 with config $1 (cluster mode off).
      start_am() {
        T=$(mktemp -d)
        alertmanager --config.file="$1" --storage.path="$T/d" --web.listen-address=127.0.0.1:19070 --cluster.listen-address= >"$T/log" 2>&1 </dev/null &
        P=$!
        trap 'kill $P 2>/dev/null; wait $P 2>/dev/null; rm -rf "$T"' EXIT
        for i in $(seq 1 60); do curl -sf -m 1 $A/-/ready >/dev/null 2>&1 && return 0; sleep 0.3; done
        return 1
      }
      post() { # alertname instance severity [team]
        printf '[{"labels":{"alertname":"%s","instance":"%s","severity":"%s"}}]' "$1" "$2" "$3" |
          curl -s -m 3 -XPOST -H 'Content-Type: application/json' -d @- $A/api/v2/alerts >/dev/null
      }
      rt() { amtool config routes test --config.file="$CFG" "$@" 2>/dev/null; }  # prints receivers

      CFG=$D/alertmanager.yml
      [ -s "$CFG" ] || exit 1
      amtool check-config "$CFG" >/dev/null 2>&1 || exit 1
      [ "$(rt severity=critical)" = "pager,slack-all" ] || exit 1
      start_am "$CFG" || exit 1
      post Hi a critical; post Hi a warning; post Hi b warning; post Other a warning
      for i in $(seq 1 15); do
        n=$(curl -s -m 3 $A/api/v2/alerts | jq 'length')
        [ "${n:-0}" -ge 4 ] && break
        sleep 0.5
      done
      curl -s -m 3 $A/api/v2/alerts > "$T/alerts.json"
      q() { jq -e --arg n "$1" --arg i "$2" --arg s "$3" --argjson inh "$4" \
        '[.[] | select(.labels.alertname==$n and .labels.instance==$i and .labels.severity==$s) | (.status.inhibitedBy|length>0)] | unique == [$inh]' "$T/alerts.json" >/dev/null; }
      q Hi a critical false && q Hi a warning true && q Hi b warning false && q Other a warning false
    hint_context: |
      Hint 1: An inhibit rule has `source_matchers` (the alert that mutes), `target_matchers` (the alerts that get muted) and `equal` (labels that must have the same value on both).
      Hint 2: `equal: [alertname, instance]` limits the muting to the same alert on the same instance, so a critical alert on instance a does not hide warnings on instance b or other alerts.
      Hint 3: `inhibit_rules:` at the top level, then `- source_matchers: ['severity="critical"']`, `target_matchers: ['severity="warning"']`, `equal: [alertname, instance]`.
    explanation_context: |
      Inhibition suppresses notifications for target alerts while a matching source alert is firing; the muted alerts are still stored and visible (state `suppressed`), they just do not notify. The `equal` list is the safety catch: without it a single critical alert anywhere would silence every warning. The check starts Alertmanager with your file, posts four alerts and reads back exactly which ones were inhibited, so only the warning with the same alertname and instance as the critical one may be muted.
    solution_script: |
      cat > /home/labuser/work/day-70/alertmanager.yml <<'EOF'
      route:
        receiver: default
        group_by: [alertname]
        routes:
          - matchers: ['severity="critical"']
            receiver: pager
            continue: true
          - matchers: ['severity=~"warning|critical"']
            receiver: slack-all
          - matchers: ['team="database"']
            receiver: db-team
      receivers:
        - name: default
        - name: pager
          webhook_configs:
            - url: http://localhost:5001/
        - name: slack-all
          webhook_configs:
            - url: http://localhost:5001/
        - name: db-team
          webhook_configs:
            - url: http://localhost:5001/
      inhibit_rules:
        - source_matchers: ['severity="critical"']
          target_matchers: ['severity="warning"']
          equal: [alertname, instance]
      EOF
---

Prometheus decides that something is wrong; Alertmanager decides who hears about it, how often, and in what form. Without it, ten instances failing at once would produce ten pages. Today you build the routing tree, validate it offline and make a real Alertmanager prove it behaves.

## Routes and receivers

Alertmanager's configuration has two main parts. `receivers` are named notification targets (email, Slack, PagerDuty, a generic webhook). `route` is a tree that picks a receiver for each alert from its labels. The root route is the fallback; children refine it.

```yaml
route:
  receiver: default
  group_by: [alertname]
  routes:
    - matchers: ['severity="critical"']
      receiver: pager
receivers:
  - name: default
  - name: pager
    webhook_configs:
      - url: http://localhost:5001/
```

`group_by` batches alerts that share those labels into one notification. Timing is set by `group_wait` (initial delay to collect a group), `group_interval` (delay between updates to a group) and `repeat_interval` (how often an unchanged firing group is re-sent). Webhook receivers are used here because the lab has no network; a Slack or email receiver differs only in its settings and secrets.

[[lab-task:1]]

## Validating configuration

`amtool` is the command line tool for Alertmanager. `amtool check-config FILE` parses a configuration and checks references between sections, so a route to an undefined receiver or an invalid duration or URL is reported before the server sees it. Alertmanager refuses to start with an invalid file and keeps its old configuration if a reload fails.

[[lab-task:2]]

## Testing a route tree

You do not need a running Alertmanager to learn where an alert would go:

```bash
amtool config routes show --config.file=alertmanager.yml
amtool config routes test --config.file=alertmanager.yml severity=critical team=database
```

The first command draws the tree; the second prints the receivers for a set of labels, and with `--verify.receivers=a,b` it exits non-zero if the list is different. Matching rules to remember: the first matching child wins; `continue: true` makes the search carry on with the next sibling so one alert can notify several receivers; `=~` is a regular expression that must match the whole value; an alert with no matching child uses the parent's receiver.

[[lab-task:3]]

## Inhibition and silences

Two features keep noise down. An **inhibition rule** mutes target alerts while a source alert is firing, for example warnings on an instance that is already critical. List the labels that must be equal (`equal: [alertname, instance]`), or the rule will mute far more than intended. A **silence** is a temporary mute you create at run time, for planned maintenance: `amtool silence add alertname=HighErrorRate --comment "deploy" --duration 1h --alertmanager.url http://localhost:9093`. Silences expire on their own; inhibition rules live in the configuration file.

To see Alertmanager running, start it as you did Prometheus (`alertmanager --config.file=alertmanager.yml --storage.path=amdata --web.listen-address=127.0.0.1:9093 --cluster.listen-address= > am.log 2>&1 &`) and post an alert with `amtool alert add alertname=Test severity=critical --alertmanager.url=http://localhost:9093`.

[[lab-task:4]]

```knowledge-check
{ "questions": [
  { "id": "d70-q1", "type": "mcq",
    "prompt": "Critical alerts must go to both the pager and a chat channel. Which setting makes one alert match two routes?",
    "options": [
      {"id": "a", "text": "continue: true on the first matching route"},
      {"id": "b", "text": "group_by: [severity]"},
      {"id": "c", "text": "repeat_interval: 0"},
      {"id": "d", "text": "Nothing; an alert can only ever use one receiver"}
    ],
    "correct": "a",
    "explanation": "Without continue the search stops at the first match. With it, Alertmanager keeps evaluating the sibling routes after notifying." },
  { "id": "d70-q2", "type": "mcq",
    "prompt": "An inhibit rule has source severity=critical, target severity=warning and no equal list. What happens?",
    "options": [
      {"id": "a", "text": "Any firing critical alert mutes every warning alert in the system"},
      {"id": "b", "text": "Nothing; equal is mandatory and the file is rejected at runtime"},
      {"id": "c", "text": "Only warnings on the same instance are muted"},
      {"id": "d", "text": "The critical alert is muted instead"}
    ],
    "correct": "a",
    "explanation": "Without equal the labels of the two alerts are never compared, so one critical alert anywhere silences all warnings. List the labels that must match, such as alertname and instance." }
] }
```
