---
kind: lesson
stable_key: 100-days/day-41/lesson
course: 100-days-of-devops
section: day-41-scheduling
section_title: 'Day 41: Scheduling'
section_position: 49
section_group: 'Block 4: Kubernetes (days 31 to 45)'
title: 'Day 41: Taints, tolerations, node affinity and topology spread'
estimated_minutes: 50
source:
  - original
---

The scheduler decides which node runs each pod. By default it only checks that the pod fits, but real clusters need more: keep a GPU node for GPU work, put caches on fast disks, survive the loss of a zone. Three mechanisms cover these needs and they combine: taints and tolerations (nodes repel pods), node affinity (pods choose nodes) and topology spread (pods avoid piling up in one failure domain). The sandbox has four simulated nodes, so you can see the placement happen.

## Taints and tolerations

A **taint** on a node is `key=value:effect`. Pods without a matching **toleration** are kept away. The effect sets how strict it is: `NoSchedule` blocks new pods, `PreferNoSchedule` is a soft hint, `NoExecute` also evicts pods that are already there. Control-plane nodes use this to keep ordinary workloads away.

```bash
kubectl taint nodes node-b dedicated=gpu:NoSchedule        # add
kubectl taint nodes node-b dedicated=gpu:NoSchedule-       # trailing minus removes
kubectl describe node node-b | grep -i taint
```

A toleration lets a pod run on the tainted node, but it does not send it there: other nodes stay allowed. To reserve a node for a workload you need both halves, the taint (keep others out) and a selector or affinity (pull the right pods in). The Deployment's pods are created from the pod template, so tolerations go under `spec.template.spec`.

[[lab-task:1]]

## Node affinity

`nodeSelector` matches labels exactly. **Node affinity** adds operators (`In`, `NotIn`, `Exists`, `DoesNotExist`, `Gt`, `Lt`) and a strength. `requiredDuringSchedulingIgnoredDuringExecution` is a hard requirement: if no node matches, the pod stays Pending. `preferredDuringSchedulingIgnoredDuringExecution` adds a weight (1 to 100) to nodes that match and lets the scheduler fall back. "IgnoredDuringExecution" means the rule is evaluated once, at scheduling time.

```yaml
affinity:
  nodeAffinity:
    requiredDuringSchedulingIgnoredDuringExecution:
      nodeSelectorTerms:
      - matchExpressions:
        - {key: disk, operator: In, values: [ssd]}
```

Everything inside one `matchExpressions` list must match (AND); several `nodeSelectorTerms` are alternatives (OR). Use hard rules for real requirements and soft ones for optimisations, because a hard rule that nothing satisfies is an outage.

[[lab-task:2]]

## Topology spread

High availability means replicas in different failure domains. A **topology spread constraint** counts the matching pods per domain (a node label such as the zone) and refuses or discourages placements that make the counts differ by more than `maxSkew`.

```yaml
topologySpreadConstraints:
- maxSkew: 1
  topologyKey: topology.kubernetes.io/zone
  whenUnsatisfiable: DoNotSchedule
  labelSelector:
    matchLabels: {app: api}
```

`DoNotSchedule` is strict, `ScheduleAnyway` only a preference. The `labelSelector` must match the pods of this workload, or the counts are meaningless. Zones are just node labels; on a managed cloud they are filled in for you, here you labelled them yourself.

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d41-q1", "type": "mcq",
    "prompt": "You add a NoSchedule taint to a node that already runs several pods without a toleration. What happens to those pods?",
    "options": [
      {"id": "a", "text": "They keep running; NoSchedule only affects new placements, and NoExecute would evict them"},
      {"id": "b", "text": "They are evicted immediately"},
      {"id": "c", "text": "They are moved to another node by the scheduler"},
      {"id": "d", "text": "The taint is rejected"}
    ],
    "correct": "a",
    "explanation": "NoSchedule is checked when a pod is placed. Existing pods are only removed by NoExecute, or when something recreates them." },
  { "id": "d41-q2", "type": "mcq",
    "prompt": "A pod has a toleration for dedicated=gpu:NoSchedule and nothing else. Where can it run?",
    "options": [
      {"id": "a", "text": "On any node, including the tainted one: a toleration permits a node but does not choose it"},
      {"id": "b", "text": "Only on the tainted node"},
      {"id": "c", "text": "Nowhere, tolerations need an affinity"},
      {"id": "d", "text": "Only on untainted nodes"}
    ],
    "correct": "a",
    "explanation": "Tolerations remove a restriction, they do not add one. Pair them with a nodeSelector or affinity to pin the pod to the reserved nodes." }
] }
```
