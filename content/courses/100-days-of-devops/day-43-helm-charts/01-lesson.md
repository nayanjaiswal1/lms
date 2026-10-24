---
kind: lesson
id_key: 100-days/day-43/lesson
course: 100-days-of-devops
section: day-43-helm-charts
section_title: "Day 43: Helm charts"
section_position: 51
title: "Day 43: Helm charts, releases, upgrades and template debugging"
position: 0
estimated_minutes: 55
source:
  - original
lab:
  lab_type: terminal
  environment: mindforge/lab-k8s:1.31
  max_duration: 55
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    kubectl cluster-info >/dev/null 2>&1 || { echo "cluster not ready"; exit 1; }
    kubectl create namespace d43 --dry-run=client -o yaml | kubectl apply -f - >/dev/null
    cd /home/labuser/work
    # "legacy": an older chart that is already installed as release 1 with nginx 1.25.
    if [ ! -d legacy ]; then
      mkdir -p legacy/templates
      cat > legacy/Chart.yaml <<'EOF'
    apiVersion: v2
    name: legacy
    version: 0.1.0
    appVersion: "1.25"
    EOF
      cat > legacy/values.yaml <<'EOF'
    replicaCount: 2
    image:
      repository: nginx
      tag: "1.25"
    EOF
      cat > legacy/templates/deployment.yaml <<'EOF'
    apiVersion: apps/v1
    kind: Deployment
    metadata:
      name: {{ .Release.Name }}
    spec:
      replicas: {{ .Values.replicaCount }}
      selector:
        matchLabels:
          app: {{ .Release.Name }}
      template:
        metadata:
          labels:
            app: {{ .Release.Name }}
        spec:
          containers:
          - name: app
            image: "{{ .Values.image.repository }}:{{ .Values.image.tag }}"
    EOF
    fi
    helm status legacy -n d43 >/dev/null 2>&1 || helm install legacy ./legacy -n d43 >/dev/null
    # "inventory": a chart someone published without testing it.
    if [ ! -d inventory ]; then
      mkdir -p inventory/templates
      cat > inventory/Chart.yaml <<'EOF'
    apiVersion: v2
    name: inventory
    version: 0.1.0
    appVersion: "1.27"
    EOF
      cat > inventory/values.yaml <<'EOF'
    replicaCount: 2
    image:
      repository: nginx
      tag: "1.27"
    service:
      port: 80
    EOF
      cat > inventory/templates/deployment.yaml <<'EOF'
    apiVersion: apps/v1
    kind: Deployment
    metadata:
      name: {{ .Release.Name }}
    spec:
      replicas: {{ .Values.replicaCnt }}
      selector:
        matchLabels:
          app.kubernetes.io/name: {{ .Release.Name }}
      template:
        metadata:
          labels:
            app.kubernetes.io/name: {{ .Release.Name }}
        spec:
          containers:
          - name: app
            image: "{{ .Values.image.repo }}:{{ .Values.image.tag }}"
    EOF
      cat > inventory/templates/service.yaml <<'EOF'
    apiVersion: v1
    kind: Service
    metadata:
      name: {{ .Release.Name }}
    spec:
      selector:
        app: {{ .Release.Name }}
      ports:
      - port: {{ .Values.service.port }}
    EOF
    fi
  tasks:
  - id_key: own-chart
    title: Package an application as a chart and install it
    points: 34
    is_stateful: true
    description: |
      Create a new chart named `shop` in `/home/labuser/work` with `helm create`. Write a values file `prod-values.yaml` that sets:

      - `replicaCount: 3`
      - the image to `nginx` with tag `1.27`
      - the service port to `8080`

      Install the chart as the release `shop` in namespace `d43`, using that values file (`-f`), not by editing the chart's own `values.yaml`.
    verification_script: |
      cd /home/labuser/work
      grep -q '^name: shop$' shop/Chart.yaml 2>/dev/null || { echo "chart directory shop with Chart.yaml name: shop not found (use helm create shop)"; exit 1; }
      grep -q 'replicaCount' prod-values.yaml 2>/dev/null && grep -q '8080' prod-values.yaml || { echo "prod-values.yaml with your overrides not found"; exit 1; }
      helm status shop -n d43 >/dev/null 2>&1 || { echo "release shop is not installed in namespace d43"; exit 1; }
      v=$(helm get values shop -n d43 -o yaml 2>/dev/null)
      echo "$v" | grep -Eq '^replicaCount: 3$' || { echo "release shop was not installed with replicaCount 3 from a values file (helm get values shop -n d43)"; exit 1; }
      d=$(kubectl get deploy shop -n d43 -o jsonpath='{.spec.replicas} {.spec.template.spec.containers[0].image}' 2>/dev/null)
      [ "$d" = "3 nginx:1.27" ] || { echo "deployment shop must have 3 replicas and image nginx:1.27, found: $d"; exit 1; }
      p=$(kubectl get svc shop -n d43 -o jsonpath='{.spec.ports[0].port}' 2>/dev/null)
      [ "$p" = 8080 ] || { echo "service shop must listen on 8080, found: $p"; exit 1; }
      grep -Eq '^replicaCount: 1$' shop/values.yaml || { echo "leave the chart defaults alone: environment settings belong in prod-values.yaml"; exit 1; }
    hint_context: |
      Hint 1: `helm create shop` writes a working example chart (Chart.yaml, values.yaml, templates/). The settings you need are keys of its values: `replicaCount`, `image.repository`, `image.tag`, `service.port`.
      Hint 2: A values file is plain YAML with the same structure as `values.yaml`, containing only what you override. Pass it with `helm install shop ./shop -n d43 -f prod-values.yaml`.
      Hint 3: prod-values.yaml: `replicaCount: 3`, `image: {repository: nginx, tag: "1.27"}`, `service: {port: 8080}`. Verify with `helm get values shop -n d43` and `kubectl get deploy,svc -n d43`.
    explanation_context: |
      A chart is a package of templates plus default values; a release is one installation of it with a name and a revision history, stored in the cluster as Secrets. Defaults describe the application, a values file per environment describes where it runs, so the same chart serves dev and prod and the differences are small and reviewable. Overriding with `-f` (or `--set` for a single key) leaves `values.yaml` untouched; the check compares the release's own stored values, so a changed default does not count.
    solution_script: |
      cd /home/labuser/work
      [ -d shop ] || helm create shop >/dev/null
      cat > prod-values.yaml <<'EOF'
      replicaCount: 3
      image:
        repository: nginx
        tag: "1.27"
      service:
        port: 8080
      EOF
      helm upgrade --install shop ./shop -n d43 -f prod-values.yaml >/dev/null
  - id_key: rollback
    title: Upgrade the release, then roll it back
    points: 33
    is_stateful: true
    description: |
      The release `legacy` (chart in `legacy/`, namespace `d43`) runs nginx 1.25. Upgrade it to image tag `1.99` with `--set image.tag=1.99`. A tag like that does not exist, so pretend the upgrade is bad, and roll the release back to revision 1.

      Do not uninstall it: the release history must show the upgrade and the rollback, and the Deployment must run nginx 1.25 again.
    verification_script: |
      h=$(helm history legacy -n d43 --max 20 -o yaml 2>/dev/null) || { echo "release legacy not found in namespace d43"; exit 1; }
      n=$(echo "$h" | grep -c '^- ')
      [ "$n" -ge 3 ] || { echo "the history has $n revisions; an upgrade followed by a rollback makes at least 3"; exit 1; }
      echo "$h" | grep -Fq 'description: Upgrade complete' || { echo "no upgrade in the history of legacy"; exit 1; }
      echo "$h" | grep -Fq 'description: Rollback to 1' || { echo "the history has no 'Rollback to 1' entry"; exit 1; }
      [ "$(kubectl get deploy legacy -n d43 -o jsonpath='{.spec.template.spec.containers[0].image}')" = "nginx:1.25" ] || { echo "legacy must run nginx:1.25 again"; exit 1; }
      [ "$(helm status legacy -n d43 -o yaml | grep -c '^  status: deployed')" = 1 ] || { echo "release legacy is not in the deployed state"; exit 1; }
    hint_context: |
      Hint 1: `helm upgrade legacy ./legacy -n d43 --set image.tag=1.99` creates revision 2. `helm history legacy -n d43` lists the revisions.
      Hint 2: `helm rollback legacy 1 -n d43` restores revision 1's manifest.
      Hint 3: A rollback does not rewind the history, it adds a new revision (3) that copies revision 1. Check with `helm history legacy -n d43` and `kubectl get deploy legacy -n d43 -o wide`.
    explanation_context: |
      Every `helm upgrade` stores a new revision with the chart and values it used, which is what makes `helm rollback` a one-command, auditable recovery: the history keeps both the bad upgrade and the rollback, with their descriptions. Rolling back restores the Kubernetes objects, not your data, so databases and volumes need their own plan. In CI, `helm upgrade --atomic --wait` rolls back by itself when the new pods do not become ready, which is usually the better default for pipelines.
    solution_script: |
      cd /home/labuser/work
      helm upgrade legacy ./legacy -n d43 --set image.tag=1.99 >/dev/null
      helm rollback legacy 1 -n d43 >/dev/null
  - id_key: fix-chart
    title: Debug a broken chart
    points: 33
    is_stateful: true
    description: |
      The chart in `inventory/` was published without testing. Installing it as is fails or produces a service that reaches nothing. Find the mistakes with `helm lint`, `helm template` and `kubectl`, fix the **chart files** (not the cluster objects, and no `--set` workarounds) and install it as the release `inventory` in namespace `d43`.

      The result must run 2 replicas of `nginx:1.27`, and the Service must have endpoints.
    verification_script: |
      cd /home/labuser/work
      helm lint inventory >/dev/null 2>&1 || { echo "helm lint inventory still reports errors"; exit 1; }
      helm status inventory -n d43 >/dev/null 2>&1 || { echo "release inventory is not installed in namespace d43"; exit 1; }
      [ "$(helm get values inventory -n d43 -o yaml 2>/dev/null)" = "null" ] || { echo "the release uses --set or -f overrides: fix the chart instead"; exit 1; }
      d=$(kubectl get deploy inventory -n d43 -o jsonpath='{.spec.replicas} {.spec.template.spec.containers[0].image}' 2>/dev/null)
      [ "$d" = "2 nginx:1.27" ] || { echo "deployment inventory must have 2 replicas and image nginx:1.27, found: $d"; exit 1; }
      e=$(kubectl get endpoints inventory -n d43 -o jsonpath='{.subsets[*].addresses[*].ip}' 2>/dev/null)
      [ -n "$e" ] || { echo "service inventory has no endpoints: does its selector match the pod labels?"; exit 1; }
    hint_context: |
      Hint 1: `helm template inventory ./inventory` prints the manifests the chart renders. Compare `replicas:` and `image:` with what `values.yaml` says. Which keys do the templates read?
      Hint 2: Two templates read keys that do not exist in `values.yaml` (a typo and a shortened name), and a missing key renders as nothing. Third: compare the Service `selector` with the pod template `labels`.
      Hint 3: `replicaCnt` should be `replicaCount`, `image.repo` should be `image.repository`, and the Service selector must be `app.kubernetes.io/name: {{ .Release.Name }}`. Then `helm upgrade --install inventory ./inventory -n d43 --reset-values` (a plain upgrade keeps the values of the previous revision, so earlier `--set` flags would stay).
    explanation_context: |
      Helm templates fail silently where it hurts: a value that does not exist renders as an empty string, so a typo becomes a missing replica count or a half-built image name, and the API server (or nobody) complains later. The reliable loop is `helm lint` (structure), `helm template` or `helm install --dry-run --debug` (what would be sent) and then checks on the live objects. Selectors are the classic mismatch: the Service and the Deployment each have their own copy of the labels, and they must agree. Fix the chart, not the cluster: the next upgrade would undo a hand edit.
    solution_script: |
      cd /home/labuser/work
      sed -i 's/replicaCnt/replicaCount/' inventory/templates/deployment.yaml
      sed -i 's/\.Values\.image\.repo }}/.Values.image.repository }}/' inventory/templates/deployment.yaml
      sed -i 's/^    app: {{ .Release.Name }}$/    app.kubernetes.io\/name: {{ .Release.Name }}/' inventory/templates/service.yaml
      helm upgrade --install inventory ./inventory -n d43 --reset-values >/dev/null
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
