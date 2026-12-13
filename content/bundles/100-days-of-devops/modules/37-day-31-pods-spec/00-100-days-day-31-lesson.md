---
kind: lesson
stable_key: 100-days/day-31/lesson
course: 100-days-of-devops
section: day-31-pods-spec
section_title: 'Day 31: Pods and containers'
section_position: 37
section_group: 'Block 4: Kubernetes (days 31 to 45)'
title: 'Day 31: The pod spec, resource requests and multi-container pods'
estimated_minutes: 45
source:
  - original
---

Everything in Kubernetes starts with the pod. Today you write pod manifests by hand and check them against a real control plane (API server, scheduler and controllers) in the lab. The nodes are simulated: pods become `Running` without a real container process, so `kubectl exec` and `kubectl logs` do not work here, and image names are never pulled. Everything you build today is inspected through the API.

## The pod and its manifest

A **pod** is one or more containers that run together on one node and share a network address and volumes. Every Kubernetes object has the same four top-level fields: `apiVersion` (which API group and version), `kind`, `metadata` (name, namespace, labels) and `spec` (what you want). You send the manifest to the API server, which stores it; the scheduler picks a node and the kubelet on that node starts the containers. Nobody starts a pod directly.

```yaml
apiVersion: v1
kind: Pod
metadata:
  name: web
  labels: {app: web}
spec:
  containers:
  - name: nginx
    image: nginx:1.27
    ports: [{containerPort: 80}]
```

`kubectl run web --image=nginx:1.27 --dry-run=client -o yaml` generates a starting manifest without creating anything. `kubectl explain pod.spec.containers` documents every field. Most pod fields cannot be changed after creation (image is one exception), so the normal way to change a pod is to delete and recreate it; controllers such as Deployments (tomorrow) do that for you.

[[lab-task:1]]

## Requests, limits and QoS

Each container may declare `resources.requests` (what the scheduler reserves for it) and `resources.limits` (the most it may use). CPU is measured in cores (`250m` is a quarter core) and is throttled at the limit; memory is in bytes (`128Mi`) and a container that goes over its limit is killed. From these numbers Kubernetes derives the **QoS class**:

| Class | Rule |
|---|---|
| Guaranteed | every container has requests equal to limits, for cpu and memory |
| Burstable | at least one request or limit is set, but not all equal |
| BestEffort | nothing set |

When a node runs out of memory it evicts BestEffort pods first. Leaving resources out is therefore not "free": the pod is easy to place and first to be evicted. A common safe default is requests close to normal usage and a memory limit with some headroom.

[[lab-task:2]]

## Init containers and sidecars

A pod can hold more than one container when they must share the same network or files. **Init containers** (`spec.initContainers`) run one at a time, each to completion, before the main containers start; use them to wait for a service, fetch a file or set up permissions. **Sidecars** are ordinary extra containers that run alongside the main one, such as a log shipper or a proxy. They reach each other on `localhost` and share any volume that both mount.

```yaml
spec:
  volumes: [{name: workdir, emptyDir: {}}]
  initContainers:
  - {name: prep, image: busybox:1.36, command: ["sh","-c","echo ready > /work/ready"],
     volumeMounts: [{name: workdir, mountPath: /work}]}
  containers:
  - {name: app, image: nginx:1.27, volumeMounts: [{name: workdir, mountPath: /work}]}
```

An `emptyDir` volume is created empty when the pod starts and deleted when the pod goes away. It survives a container restart but not a pod replacement.

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d31-q1", "type": "mcq",
    "prompt": "A pod's containers have no resources section at all. Which QoS class does it get, and what does that mean under memory pressure?",
    "options": [
      {"id": "a", "text": "BestEffort: it is first in line for eviction"},
      {"id": "b", "text": "Guaranteed: it is never evicted"},
      {"id": "c", "text": "Burstable: it is evicted only after Guaranteed pods"},
      {"id": "d", "text": "Pods without resources are rejected by the API server"}
    ],
    "correct": "a",
    "explanation": "With nothing requested or limited the pod is BestEffort. It schedules anywhere but is the first to be evicted when a node is short of memory." },
  { "id": "d31-q2", "type": "mcq",
    "prompt": "You must run a setup step that finishes before the application starts and that can fail the pod when it fails. Where does it go?",
    "options": [
      {"id": "a", "text": "An init container"},
      {"id": "b", "text": "A second regular container in the same pod"},
      {"id": "c", "text": "A label on the pod"},
      {"id": "d", "text": "The resource limits"}
    ],
    "correct": "a",
    "explanation": "Init containers run in order and must complete successfully before any regular container starts; a failure keeps the pod from starting (and it is retried)." }
] }
```
