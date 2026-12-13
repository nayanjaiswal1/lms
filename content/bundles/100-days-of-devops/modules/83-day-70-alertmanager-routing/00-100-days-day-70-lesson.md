---
kind: lesson
stable_key: 100-days/day-70/lesson
course: 100-days-of-devops
section: day-70-alertmanager-routing
section_title: 'Day 70: Alertmanager routing'
section_position: 83
section_group: 'Block 7: Observability (days 66 to 75)'
title: 'Day 70: Route trees, receivers, amtool and inhibition'
estimated_minutes: 45
source:
  - original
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
