---
kind: lesson
stable_key: 100-days/day-45/lesson
course: 100-days-of-devops
section: day-45-troubleshooting
section_title: 'Day 45: Troubleshooting'
section_position: 53
section_group: 'Block 4: Kubernetes (days 31 to 45)'
title: 'Day 45: Reading cluster state to find and fix broken workloads'
estimated_minutes: 55
source:
  - original
---

Most Kubernetes debugging is reading state in the right order. A workload that does not behave has a chain behind it: Deployment, ReplicaSet, Pod, Node, Service, Endpoints, volumes, admission. Each link records what happened to it, in its `status` and in **events**. Today's lab seeds a broken environment; your job is to find each cause from the cluster itself, then fix the right object. The sandbox has a real control plane and simulated nodes, so scheduling, quotas, endpoints, volume binding and admission all behave like the real thing; only running containers (and so logs and exec) do not exist.

## Pods that do not start

Start broad and narrow down: `kubectl get pods -n NS` (phase, restarts), then `kubectl describe pod POD` (the **Events** at the bottom say what the scheduler and the kubelet tried), then `kubectl get events -n NS --sort-by=.lastTimestamp`.

```bash
kubectl get pods -n d45
kubectl describe pod report-xxxx -n d45 | tail -8     # Events: why Pending?
kubectl get nodes -o custom-columns=NAME:.metadata.name,CPU:.status.allocatable.cpu
```

Pending means no node was chosen. The event reads like "0/4 nodes are available: 4 node(s) didn't match Pod's node affinity/selector" or "4 Insufficient cpu": one clause per rejection rule. Fix the pod template of the owner (a Deployment replaces its pods), not the individual pod. On a real cluster the next stage has its own signals: `ImagePullBackOff` (image or credentials), `CrashLoopBackOff` (the process exits: `kubectl logs --previous`), `OOMKilled` (memory limit).

[[lab-task:1]]

## Services and storage

When a Service does not deliver, check `kubectl get endpoints NAME`: empty means no ready pod matches the selector. Compare the Service selector with `kubectl get pods --show-labels`; the objects are only connected by labels, so a typo creates a healthy-looking Service with no backends. Next in line are readiness probes (a pod that is not Ready is removed from endpoints) and ports (`targetPort` must match what the container listens on).

A PersistentVolumeClaim stays `Pending` until a PersistentVolume satisfies it: same StorageClass, at least the requested size, a compatible access mode. With a provisioner (any cloud cluster) volumes appear on demand; without one an administrator creates them in advance, as here.

```bash
kubectl get endpoints web -n d45
kubectl describe pvc data -n d45      # Events: why not bound?
kubectl get pv
```

[[lab-task:2]]

## Quotas and admission

Some failures never produce a pod, so nothing is Pending. The ReplicaSet tries to create a pod and the API server refuses, and the only evidence is an event on the **ReplicaSet** (and a `ReplicaFailure` condition on the Deployment). Two admission layers cause this in practice. **ResourceQuota** limits what a namespace may use.

```bash
kubectl describe rs -n d45-batch              # FailedCreate: exceeded quota ...
kubectl describe quota -n d45-batch           # Used / Hard per resource
```

Fix by changing the limit through whoever owns it, not by deleting the quota.

[[lab-task:3]]

**Pod Security Admission** compares every new pod with the namespace label `pod-security.kubernetes.io/enforce` (`privileged`, `baseline`, `restricted`). A rejected pod leaves the same trace: a `FailedCreate` event on the ReplicaSet with the exact fields that violate the standard. The right fix makes the workload comply; lowering the namespace label disables the protection for every team in it.

[[lab-task:4]]

A habit that saves time: say the whole chain out loud (what created what, where each object records its reason), look at the **owner's** events when the pod does not even exist, and change only the object that is wrong.

```knowledge-check
{ "questions": [
  { "id": "d45-q1", "type": "mcq",
    "prompt": "A Deployment shows 2/4 pods Ready, nothing is Pending, and no pod is in an error state. Where do you look next?",
    "options": [
      {"id": "a", "text": "The events of the ReplicaSet: creation of the other pods is probably being refused (quota or Pod Security)"},
      {"id": "b", "text": "kubectl logs of the Running pods"},
      {"id": "c", "text": "The node's CPU"},
      {"id": "d", "text": "Restart the Deployment until it works"}
    ],
    "correct": "a",
    "explanation": "Pods that are refused at admission never exist, so they cannot be Pending. The ReplicaSet records the FailedCreate reason." },
  { "id": "d45-q2", "type": "mcq",
    "prompt": "A Service has no endpoints although its pods are Running and Ready. What is the most likely cause?",
    "options": [
      {"id": "a", "text": "The Service selector does not match the pod labels"},
      {"id": "b", "text": "The cluster has run out of IP addresses"},
      {"id": "c", "text": "The Deployment needs more replicas"},
      {"id": "d", "text": "The namespace has no quota"}
    ],
    "correct": "a",
    "explanation": "A Service picks its backends only by label selector. A typo gives zero endpoints while everything else looks healthy." }
] }
```
