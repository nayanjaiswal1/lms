---
kind: lesson
stable_key: 100-days/day-42/lesson
course: 100-days-of-devops
section: day-42-autoscaling-pdb
section_title: 'Day 42: Autoscaling and disruption budgets'
section_position: 50
section_group: 'Block 4: Kubernetes (days 31 to 45)'
title: 'Day 42: Horizontal Pod Autoscaler and PodDisruptionBudgets'
estimated_minutes: 50
source:
  - original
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
