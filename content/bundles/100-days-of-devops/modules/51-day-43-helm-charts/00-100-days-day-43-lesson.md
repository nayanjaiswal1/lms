---
kind: lesson
stable_key: 100-days/day-43/lesson
course: 100-days-of-devops
section: day-43-helm-charts
section_title: 'Day 43: Helm charts'
section_position: 51
section_group: 'Block 4: Kubernetes (days 31 to 45)'
title: 'Day 43: Helm charts, releases, upgrades and template debugging'
estimated_minutes: 55
source:
  - original
---

Raw manifests copy well and parametrize badly: dev and prod differ in replicas, image tags and hostnames, and soon you maintain several near-identical files. Helm is the package manager for Kubernetes. A **chart** is a directory of templates and default values, a **release** is one installed instance of a chart, and `helm` talks to the cluster through the same API as `kubectl`. The sandbox has Helm 3 and no internet, so every chart in this lab is a local directory.

## Charts, values and releases

`helm create shop` writes a complete example: `Chart.yaml` (name, chart version, app version), `values.yaml` (the defaults) and `templates/` (Go templates that render to YAML). Templates read values as `{{ .Values.image.tag }}`, the release name as `{{ .Release.Name }}` and chart metadata as `{{ .Chart.AppVersion }}`.

```bash
helm create shop
helm template shop ./shop -f prod-values.yaml     # render only, nothing is sent
helm install shop ./shop -n d43 -f prod-values.yaml
helm list -n d43
helm get values shop -n d43                        # what you supplied
```

Precedence, lowest to highest: chart `values.yaml`, each `-f` file in order, then `--set`. Keep one values file per environment next to the chart's source and use `--set` only for a one-off. `helm upgrade --install` creates the release when it is missing and upgrades it otherwise, which is the idempotent form for pipelines.

[[lab-task:1]]

## Revisions, upgrade and rollback

Each install or upgrade is a numbered **revision**, saved in the cluster (as a Secret in the release's namespace) with the rendered manifest and the values. `helm history` lists them; `helm rollback NAME REVISION` applies an old one as a new revision.

```bash
helm upgrade legacy ./legacy -n d43 --set image.tag=1.99
helm history legacy -n d43
helm rollback legacy 1 -n d43
```

Use `--atomic --wait --timeout 5m` in automation: Helm waits for the objects to become ready and rolls back by itself on failure. `helm uninstall` deletes the release and its history, so it is not a rollback. Rollback restores objects, not data.

[[lab-task:2]]

## Linting and debugging templates

`helm lint` checks the chart structure and obvious template errors. `helm template` and `helm install --dry-run --debug` print what would be applied, with the values merged in. Missing keys render as empty text rather than failing, so read the output: look for `replicas:` with nothing after it, an image like `:1.27`, or labels that differ between a Service selector and the pods it should select.

```bash
helm lint ./inventory
helm template inventory ./inventory | less
kubectl get endpoints inventory -n d43     # empty means the selector matches nothing
```

Two good habits: keep names and labels in one helper (`_helpers.tpl`, as `helm create` does) so templates cannot drift apart, and use `required "message" .Values.x` for values that must be set, so a forgotten value fails loudly at render time.

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d43-q1", "type": "mcq",
    "prompt": "A chart template reads .Values.replicaCnt but values.yaml defines replicaCount. What does helm template do?",
    "options": [
      {"id": "a", "text": "It renders the field empty without an error, so the problem shows up later as a wrong replica count"},
      {"id": "b", "text": "It stops with an error naming the missing key"},
      {"id": "c", "text": "It uses the nearest similar key"},
      {"id": "d", "text": "It sets replicas to 0"}
    ],
    "correct": "a",
    "explanation": "Missing values render as nothing. Use helm lint, read the rendered output, and use required for mandatory values." },
  { "id": "d43-q2", "type": "mcq",
    "prompt": "A release is broken after an upgrade. Which command restores the previous working manifest while keeping an audit trail?",
    "options": [
      {"id": "a", "text": "helm rollback RELEASE REVISION, which records a new revision"},
      {"id": "b", "text": "helm uninstall RELEASE followed by a fresh install"},
      {"id": "c", "text": "kubectl delete the Deployment and wait"},
      {"id": "d", "text": "helm history RELEASE"}
    ],
    "correct": "a",
    "explanation": "Rollback applies an old revision as a new one, so the history shows what happened. Uninstalling erases the history, and history only lists." }
] }
```
