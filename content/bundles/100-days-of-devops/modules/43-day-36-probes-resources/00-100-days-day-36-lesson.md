---
kind: lesson
stable_key: 100-days/day-36/lesson
course: 100-days-of-devops
section: day-36-probes-resources
section_title: 'Day 36: Probes and resources'
section_position: 43
section_group: 'Block 4: Kubernetes (days 31 to 45)'
title: 'Day 36: Requests, limits, QoS classes and health probes'
estimated_minutes: 45
source:
  - original
---

Two things decide whether an app survives on a shared cluster: how much room it asks for, and how the platform finds out it is healthy. Today you set both. The cluster in this lab is a real control plane (scheduler, admission, quota) with simulated nodes, so what you write is stored, validated and scheduled for real. The kubelet part is missing: probes are never executed here, and `kubectl exec` and `kubectl logs` do not work.

## Requests, limits and QoS classes

Every container may declare **requests** (what the scheduler reserves for it) and **limits** (the most it may use). The scheduler adds up requests per node, so a pod without requests is invisible to it. At run time the two behave differently: using more CPU than the limit only **throttles** the process, but using more memory than the limit gets it killed (`OOMKilled`).

From these numbers Kubernetes derives a **QoS class** for the pod. `Guaranteed` means CPU and memory requests equal limits for every container, `Burstable` means something is set but not that, and `BestEffort` means nothing at all. When a node runs out of memory the kubelet evicts in that order: BestEffort first, Guaranteed last.

```bash
kubectl run web --image=nginx:1.27 --restart=Never \
  --requests='cpu=100m,memory=64Mi' --limits='memory=256Mi'
kubectl get pod web -o jsonpath='{.status.qosClass}'
```

CPU is written in cores or millicores (`250m` is a quarter of a core), memory in bytes with binary suffixes (`128Mi`). The resources of a running pod cannot be edited: change the template and let the controller roll new pods.

[[lab-task:1]]

## Quota and defaults for a shared namespace

Teams share a cluster, so a namespace needs a ceiling. A **ResourceQuota** caps the total of requests, limits and object counts in a namespace. Once a quota covers CPU or memory, a pod that states no requests or limits is refused. A **LimitRange** repairs that at admission: it injects default requests and limits into containers that set none, and can enforce a minimum and maximum per container.

```bash
kubectl -n team-a describe resourcequota compute
kubectl -n team-a get pod plain -o jsonpath='{.metadata.annotations}'
```

The order matters: defaults are added when a pod is created, so an existing pod keeps what it has. The pod annotation `kubernetes.io/limit-ranger` records that the defaults were injected.

[[lab-task:2]]

## Probes: startup, liveness, readiness

A **probe** is a check the kubelet runs against a container. There are three, with three different consequences:

| Probe | Question | On failure |
|---|---|---|
| startup | has it finished starting? | the container is restarted; liveness and readiness wait for it |
| liveness | is it stuck? | the container is restarted |
| readiness | can it serve right now? | the pod is removed from Service endpoints, no restart |

Each probe is an HTTP GET, a TCP connect or a command, with `periodSeconds`, `timeoutSeconds`, `successThreshold` and `failureThreshold`. For a slow starter put the patience into the startup probe (`periodSeconds * failureThreshold` is its budget) and keep `initialDelaySeconds` small. Keep liveness cheap and independent of other services; let readiness carry the dependency checks.

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d36-q1", "type": "mcq",
    "prompt": "A container in a pod has a memory limit of 256Mi and a bug makes it allocate 400Mi. What happens?",
    "options": [
      {"id": "a", "text": "The container is killed for exceeding its memory limit (OOMKilled) and restarted according to the restart policy"},
      {"id": "b", "text": "The container is throttled to 256Mi of memory and keeps running"},
      {"id": "c", "text": "The pod is moved to a node with more memory"},
      {"id": "d", "text": "Nothing, limits are only a hint for the scheduler"}
    ],
    "correct": "a",
    "explanation": "Memory cannot be throttled, so exceeding the limit kills the process. CPU over the limit is throttled instead. The scheduler uses requests, not limits." },
  { "id": "d36-q2", "type": "mcq",
    "prompt": "The database a service depends on is down for 30 seconds. Which probe design avoids restarting every pod of the service during that time?",
    "options": [
      {"id": "a", "text": "Liveness checks only the process itself; readiness checks the dependency, so pods leave the Service but are not restarted"},
      {"id": "b", "text": "Both probes call the database"},
      {"id": "c", "text": "Remove the readiness probe"},
      {"id": "d", "text": "Use a startup probe with a long period"}
    ],
    "correct": "a",
    "explanation": "A liveness failure restarts the container and a restart cannot repair someone else's outage. Readiness only stops traffic while the dependency is away." },
  { "id": "d36-q3", "type": "mcq",
    "prompt": "A node is out of memory and holds one Guaranteed, one Burstable and one BestEffort pod, all using more than they requested. Which pod is evicted first?",
    "options": [
      {"id": "a", "text": "The BestEffort pod"},
      {"id": "b", "text": "The Guaranteed pod, because it is the largest"},
      {"id": "c", "text": "The oldest pod"},
      {"id": "d", "text": "All three at the same moment"}
    ],
    "correct": "a",
    "explanation": "Eviction order follows QoS: BestEffort, then Burstable (those furthest above their requests first), then Guaranteed." }
] }
```
