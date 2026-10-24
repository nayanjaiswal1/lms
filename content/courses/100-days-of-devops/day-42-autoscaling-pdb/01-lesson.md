---
kind: lesson
id_key: 100-days/day-42/lesson
course: 100-days-of-devops
section: day-42-autoscaling-pdb
section_title: "Day 42: Autoscaling and disruption budgets"
section_position: 50
title: "Day 42: Horizontal Pod Autoscaler and PodDisruptionBudgets"
position: 0
estimated_minutes: 50
source:
  - original
lab:
  lab_type: terminal
  environment: mindforge/lab-k8s:1.31
  max_duration: 50
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    kubectl cluster-info >/dev/null 2>&1 || { echo "cluster not ready"; exit 1; }
    kubectl create namespace d42 --dry-run=client -o yaml | kubectl apply -f - >/dev/null
    # Three workloads already running. The web PodDisruptionBudget was written by someone cautious.
    kubectl apply -f /home/labuser/work/shop.yaml -f /home/labuser/work/db.yaml -f /home/labuser/work/web.yaml >/dev/null
  files:
  - path: shop.yaml
    content: |
      apiVersion: apps/v1
      kind: Deployment
      metadata:
        name: shop
        namespace: d42
      spec:
        replicas: 3
        selector:
          matchLabels: {app: shop}
        template:
          metadata:
            labels: {app: shop}
          spec:
            containers:
            - name: shop
              image: nginx:1.27
  - path: db.yaml
    content: |
      apiVersion: apps/v1
      kind: Deployment
      metadata:
        name: db
        namespace: d42
      spec:
        replicas: 4
        selector:
          matchLabels: {app: db}
        template:
          metadata:
            labels: {app: db}
          spec:
            containers:
            - name: db
              image: postgres:16
  - path: web.yaml
    content: |
      apiVersion: apps/v1
      kind: Deployment
      metadata:
        name: web
        namespace: d42
      spec:
        replicas: 3
        selector:
          matchLabels: {app: web}
        template:
          metadata:
            labels: {app: web}
          spec:
            containers:
            - name: web
              image: nginx:1.27
      ---
      apiVersion: policy/v1
      kind: PodDisruptionBudget
      metadata:
        name: web-pdb
        namespace: d42
      spec:
        minAvailable: "100%"
        selector:
          matchLabels: {app: web}
  tasks:
  - id_key: hpa
    title: Autoscale the shop on CPU
    points: 25
    is_stateful: true
    description: |
      The `shop` Deployment in namespace `d42` should follow its load. This sandbox has no metrics server, so the autoscaler shows `<unknown>` for the current value, but the objects are validated and stored exactly as on a real cluster.

      1. CPU based autoscaling is a percentage of the pod's CPU **request**, and `shop` has none. Add `resources.requests.cpu: 100m` to the container in `shop.yaml` and apply it.
      2. Create a HorizontalPodAutoscaler named `shop` for that Deployment: at least 2 and at most 10 replicas, target average CPU utilization 60 percent.
    verification_script: |
      ns=d42
      req=$(kubectl get deploy shop -n $ns -o jsonpath='{.spec.template.spec.containers[0].resources.requests.cpu}' 2>/dev/null)
      [ -n "$req" ] || { echo "the shop container has no cpu request: utilization needs one"; exit 1; }
      h=$(kubectl get hpa.v2.autoscaling shop -n $ns -o jsonpath='{.spec.scaleTargetRef.kind}/{.spec.scaleTargetRef.name} {.spec.minReplicas}-{.spec.maxReplicas} {range .spec.metrics[*]}{.type}:{.resource.name}:{.resource.target.type}:{.resource.target.averageUtilization};{end}' 2>/dev/null) || { echo "HorizontalPodAutoscaler shop not found"; exit 1; }
      [ "$h" = "Deployment/shop 2-10 Resource:cpu:Utilization:60;" ] || { echo "hpa must target Deployment/shop, 2 to 10 replicas, cpu Utilization 60; found: $h"; exit 1; }
    hint_context: |
      Hint 1: Under the container add `resources: {requests: {cpu: 100m}}`, then `kubectl apply -f shop.yaml`. The autoscaler computes utilization as usage divided by the request.
      Hint 2: `kubectl autoscale deployment shop -n d42 --min=2 --max=10 --cpu-percent=60` creates it, or write an `autoscaling/v2` manifest with `scaleTargetRef`, `minReplicas`, `maxReplicas` and `metrics`.
      Hint 3: metrics: `- type: Resource` / `resource: {name: cpu, target: {type: Utilization, averageUtilization: 60}}`. Check with `kubectl get hpa -n d42 -o yaml`.
    explanation_context: |
      The Horizontal Pod Autoscaler compares an observed metric with a target and changes the replica count of a Deployment: desired = ceil(current * observed / target), kept between min and max. For CPU the observed value is the average usage divided by each pod's request, so a pod with no request cannot be measured and the autoscaler reports an error. Requests also drive scheduling, which makes them the most important number on a container. The autoscaler never changes the pod size (that is the vertical autoscaler), it only changes how many pods run.
    solution_script: |
      cd /home/labuser/work
      cat > shop.yaml <<'EOF'
      apiVersion: apps/v1
      kind: Deployment
      metadata:
        name: shop
        namespace: d42
      spec:
        replicas: 3
        selector:
          matchLabels: {app: shop}
        template:
          metadata:
            labels: {app: shop}
          spec:
            containers:
            - name: shop
              image: nginx:1.27
              resources:
                requests: {cpu: 100m}
      EOF
      kubectl apply -f shop.yaml
      cat > hpa.yaml <<'EOF'
      apiVersion: autoscaling/v2
      kind: HorizontalPodAutoscaler
      metadata:
        name: shop
        namespace: d42
      spec:
        scaleTargetRef: {apiVersion: apps/v1, kind: Deployment, name: shop}
        minReplicas: 2
        maxReplicas: 10
        metrics:
        - type: Resource
          resource:
            name: cpu
            target: {type: Utilization, averageUtilization: 60}
      EOF
      kubectl apply -f hpa.yaml
  - id_key: hpa-behavior
    title: Scale up fast, scale down slowly
    points: 25
    is_stateful: true
    description: |
      Flapping is the classic autoscaling problem. Extend the `shop` autoscaler (edit `hpa.yaml` and apply it) with a `behavior` section:

      - scale **down**: wait for a stabilization window of 300 seconds and remove at most 50 percent of the pods per 60 seconds (policy type `Percent`)
      - scale **up**: add at most 4 pods per 60 seconds (policy type `Pods`)

      Keep the replica limits and the CPU target from the previous task.
    verification_script: |
      ns=d42
      g() { kubectl get hpa.v2.autoscaling shop -n $ns -o jsonpath="$1" 2>/dev/null; }
      [ "$(g '{.spec.minReplicas}-{.spec.maxReplicas}')" = "2-10" ] || { echo "keep min 2 and max 10 on the shop autoscaler"; exit 1; }
      [ "$(g '{.spec.behavior.scaleDown.stabilizationWindowSeconds}')" = 300 ] || { echo "scaleDown.stabilizationWindowSeconds must be 300"; exit 1; }
      g '{range .spec.behavior.scaleDown.policies[*]}{.type}={.value}/{.periodSeconds}{"\n"}{end}' | grep -Fxq 'Percent=50/60' || { echo "scaleDown needs a policy Percent 50 per 60 seconds"; exit 1; }
      g '{range .spec.behavior.scaleUp.policies[*]}{.type}={.value}/{.periodSeconds}{"\n"}{end}' | grep -Fxq 'Pods=4/60' || { echo "scaleUp needs a policy Pods 4 per 60 seconds"; exit 1; }
    hint_context: |
      Hint 1: `behavior` is a field of the HPA `spec` (next to `metrics`), with `scaleUp` and `scaleDown` children.
      Hint 2: Each direction has `stabilizationWindowSeconds` (optional) and a list `policies` of `{type, value, periodSeconds}`.
      Hint 3: `behavior: {scaleDown: {stabilizationWindowSeconds: 300, policies: [{type: Percent, value: 50, periodSeconds: 60}]}, scaleUp: {policies: [{type: Pods, value: 4, periodSeconds: 60}]}}`
    explanation_context: |
      Without a `behavior` the autoscaler reacts to every wobble in the metric. The stabilization window makes scaling down use the highest recommendation of the last N seconds, so a short dip does not remove capacity just before the next burst. Policies cap the speed of change: pods are expensive to start and cheap to keep, so the usual shape is aggressive up and cautious down. Both limits are per period, and when several policies apply the one that changes the most wins (`selectPolicy`, default Max).
    solution_script: |
      cd /home/labuser/work
      cat > hpa.yaml <<'EOF'
      apiVersion: autoscaling/v2
      kind: HorizontalPodAutoscaler
      metadata:
        name: shop
        namespace: d42
      spec:
        scaleTargetRef: {apiVersion: apps/v1, kind: Deployment, name: shop}
        minReplicas: 2
        maxReplicas: 10
        metrics:
        - type: Resource
          resource:
            name: cpu
            target: {type: Utilization, averageUtilization: 60}
        behavior:
          scaleDown:
            stabilizationWindowSeconds: 300
            policies:
            - {type: Percent, value: 50, periodSeconds: 60}
          scaleUp:
            policies:
            - {type: Pods, value: 4, periodSeconds: 60}
      EOF
      kubectl apply -f hpa.yaml
  - id_key: db-pdb
    title: Protect the database from voluntary evictions
    points: 25
    is_stateful: true
    description: |
      The `db` Deployment (4 replicas, label `app=db`) must never drop below 3 running pods during node drains and upgrades. Create a PodDisruptionBudget named `db-pdb` in namespace `d42` for it.

      The check reads what the cluster computed from your budget: it must cover the 4 pods and allow exactly one voluntary disruption at a time.
    verification_script: |
      ns=d42
      s=$(kubectl get pdb db-pdb -n $ns -o jsonpath='{.spec.selector.matchLabels.app} {.status.expectedPods} {.status.currentHealthy} {.status.disruptionsAllowed}' 2>/dev/null) || { echo "PodDisruptionBudget db-pdb not found"; exit 1; }
      [ "$s" = "db 4 4 1" ] || { echo "db-pdb must select app=db and allow exactly 1 disruption of 4 healthy pods (selector expectedPods healthy allowed): $s"; exit 1; }
    hint_context: |
      Hint 1: `kubectl create pdb db-pdb -n d42 --selector=app=db --min-available=3` or a `policy/v1` manifest.
      Hint 2: Use either `minAvailable: 3` or `maxUnavailable: 1`; not both. The selector is a label selector on the pods, like a Service.
      Hint 3: `kubectl get pdb -n d42` shows ALLOWED DISRUPTIONS: it should be 1 for 4 pods when 3 must stay.
    explanation_context: |
      A PodDisruptionBudget limits **voluntary** disruptions: drains, rolling node upgrades, the autoscaler removing a node. The eviction API refuses an eviction that would break the budget, so a drain waits instead of taking the database down. It does not protect against crashes or node failures. `minAvailable` and `maxUnavailable` say the same thing from two sides; percentages are rounded in the safe direction. The controller publishes `disruptionsAllowed` in the status, which is what drains consult, so reading the status shows whether the budget does what you intended.
    solution_script: |
      cd /home/labuser/work
      cat > db-pdb.yaml <<'EOF'
      apiVersion: policy/v1
      kind: PodDisruptionBudget
      metadata:
        name: db-pdb
        namespace: d42
      spec:
        minAvailable: 3
        selector:
          matchLabels: {app: db}
      EOF
      kubectl apply -f db-pdb.yaml
  - id_key: fix-blocking-pdb
    title: Unblock node drains for the web tier
    points: 25
    is_stateful: true
    description: |
      A node upgrade is stuck: draining a node that runs `web` pods never finishes. Look at the budget `web-pdb` in namespace `d42` and its `ALLOWED DISRUPTIONS`.

      Fix it so that exactly one or two of the three web pods may be disrupted at a time, but do not delete the budget and do not change what it selects.
    verification_script: |
      ns=d42
      s=$(kubectl get pdb web-pdb -n $ns -o jsonpath='{.spec.selector.matchLabels.app} {.status.expectedPods} {.status.disruptionsAllowed}' 2>/dev/null) || { echo "PodDisruptionBudget web-pdb must still exist"; exit 1; }
      set -- $s
      [ "$1" = web ] && [ "$2" = 3 ] || { echo "web-pdb must still select the 3 web pods: $s"; exit 1; }
      [ "${3:-0}" -ge 1 ] && [ "${3:-0}" -le 2 ] || { echo "web-pdb allows ${3:-0} disruptions; it must allow 1 or 2 (not 0, and not all 3)"; exit 1; }
    hint_context: |
      Hint 1: `kubectl get pdb web-pdb -n d42` shows ALLOWED DISRUPTIONS 0: `minAvailable: 100%` of 3 pods means none may ever be evicted.
      Hint 2: Lower the minimum: `minAvailable` 1 or 2, or set `maxUnavailable` instead (you cannot have both fields at once).
      Hint 3: `kubectl patch pdb web-pdb -n d42 --type merge -p '{"spec":{"minAvailable":2}}'` or edit and re-apply `web.yaml`.
    explanation_context: |
      A budget that allows zero disruptions blocks every drain, every node upgrade and every cluster autoscaler scale-down for that workload: the safety net becomes an outage of the operations team. The right value keeps enough pods for the service to work (here, at least one) while leaving room to move the rest. Deleting the budget is the wrong fix because it also removes the protection, and setting it so loosely that all pods may go (`minAvailable: 0`) is the same thing in disguise. Always check `ALLOWED DISRUPTIONS` after creating a budget.
    solution_script: |
      kubectl patch pdb web-pdb -n d42 --type merge -p '{"spec":{"minAvailable":2}}'
---

Real traffic is not constant, and nodes need maintenance. Two Kubernetes features deal with that: the Horizontal Pod Autoscaler changes **how many** pods run, and the PodDisruptionBudget limits **how many may be taken away at once** while you change the cluster. Today you configure both in the sandbox. There is no metrics server here, so the autoscaler cannot measure real load; what you practise is the part you write and review: the manifests, and the status the cluster computes from them.

## The Horizontal Pod Autoscaler

The HPA is a control loop. Every 15 seconds it reads a metric, compares it with the target and computes `desired = ceil(current * observed / target)`, clamped between `minReplicas` and `maxReplicas`. The common metric is CPU **utilization**, which is the pod's usage as a percentage of its CPU request, averaged over all pods.

```yaml
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata: {name: shop, namespace: d42}
spec:
  scaleTargetRef: {apiVersion: apps/v1, kind: Deployment, name: shop}
  minReplicas: 2
  maxReplicas: 10
  metrics:
  - type: Resource
    resource: {name: cpu, target: {type: Utilization, averageUtilization: 60}}
```

Two prerequisites trip people up: pods must declare a CPU request (no request, no percentage), and a metrics source must exist (metrics-server for CPU and memory, a custom or external metrics adapter for anything else). `kubectl get hpa` shows `<unknown>` for the current value when either is missing. Pick a target that leaves headroom: at 60 percent a burst has room while new pods start.

[[lab-task:1]]

## Behaviour: stabilization and rate limits

Scaling on raw numbers oscillates: load dips, pods are removed, load returns, pods are started again. The `behavior` field has separate rules for each direction. The **stabilization window** makes the controller use the extreme recommendation of the last N seconds (the highest for scale down), so a dip must last before capacity goes. **Policies** limit the speed: at most N pods or N percent per period.

```yaml
behavior:
  scaleDown:
    stabilizationWindowSeconds: 300
    policies: [{type: Percent, value: 50, periodSeconds: 60}]
  scaleUp:
    policies: [{type: Pods, value: 4, periodSeconds: 60}]
```

The default for scale up is fast (double or add 4 per 15 seconds) and for scale down it is 300 seconds of stabilization, which fits most services. Change it when a workload starts slowly (scale up earlier, tolerate more) or when capacity is expensive and a short burst is cheap to carry.

[[lab-task:2]]

## PodDisruptionBudgets

Pods can disappear for reasons you control (a drain before a node upgrade, a rollout, the cluster autoscaler) and reasons you do not (a crash). A **PodDisruptionBudget** (PDB) covers the first kind: it states how many pods of a workload must stay up, and the eviction API refuses evictions that would break it. A drain simply waits and retries until a replacement pod is ready somewhere else.

```yaml
apiVersion: policy/v1
kind: PodDisruptionBudget
metadata: {name: db-pdb, namespace: d42}
spec:
  minAvailable: 3        # or: maxUnavailable: 1
  selector:
    matchLabels: {app: db}
```

`kubectl get pdb` shows `ALLOWED DISRUPTIONS`, computed from the healthy pods. Check it every time: a value of 0 means the next drain will hang. Budgets only make sense for workloads with several replicas; a single-replica Deployment with `minAvailable: 1` can never be drained.

[[lab-task:3]]

The opposite failure is a budget that is too strict. If every node upgrade stalls on one workload, find the PDB with zero allowed disruptions and give it room instead of deleting it.

[[lab-task:4]]

```knowledge-check
{ "questions": [
  { "id": "d42-q1", "type": "mcq",
    "prompt": "An HPA targets 50 percent CPU. Three pods use 90 percent of their requests on average. How many replicas does it ask for (no limits hit)?",
    "options": [
      {"id": "a", "text": "6, because ceil(3 * 90 / 50) = 6"},
      {"id": "b", "text": "4, it adds one pod at a time"},
      {"id": "c", "text": "3, utilization is above the limit but replicas are fixed"},
      {"id": "d", "text": "9, it triples"}
    ],
    "correct": "a",
    "explanation": "desired = ceil(current * observed / target) = ceil(3 * 90 / 50) = ceil(5.4) = 6. The behavior policies may slow how quickly it gets there." },
  { "id": "d42-q2", "type": "mcq",
    "prompt": "Which event does a PodDisruptionBudget NOT protect against?",
    "options": [
      {"id": "a", "text": "A node crashing and taking its pods with it"},
      {"id": "b", "text": "kubectl drain during a node upgrade"},
      {"id": "c", "text": "The cluster autoscaler removing an underused node"},
      {"id": "d", "text": "An eviction requested through the eviction API"}
    ],
    "correct": "a",
    "explanation": "Budgets apply to voluntary disruptions that go through the eviction API. Involuntary failures such as a crash cannot be refused." }
] }
```
