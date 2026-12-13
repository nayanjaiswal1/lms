---
kind: lesson
stable_key: 100-days/day-35/lesson
course: 100-days-of-devops
section: day-35-labels-namespaces
section_title: 'Day 35: Labels, selectors and namespaces'
section_position: 41
section_group: 'Block 4: Kubernetes (days 31 to 45)'
title: 'Day 35: Labels, selectors, namespaces and quotas'
estimated_minutes: 45
source:
  - original
---

A real cluster holds hundreds of objects. Two small mechanisms keep them manageable: **labels** to group objects by meaning, and **namespaces** to split the cluster into scopes with their own names and limits. Today you query by labels, change them on live objects and limit a namespace. As in the other Kubernetes labs, the nodes are simulated and everything is verified through the API.

## Labels and selectors

A **label** is a key/value pair on an object's metadata: `app=shop`, `env=prod`, `tier=frontend`. Labels carry meaning for people and for controllers; they are not unique and have no effect by themselves. A **selector** picks objects by labels, and it is how Kubernetes wires things together: a Service picks pods, a ReplicaSet counts its pods, `kubectl get -l` filters output.

```bash
kubectl get pods --show-labels
kubectl get pods -l env=prod                              # equality
kubectl get pods -l 'env!=dev,tier=frontend'              # AND
kubectl get pods -l 'env in (prod,staging)'               # set based
kubectl get pods -l 'env notin (dev),!debug'              # not in, label absent
kubectl get pods -L env,tier                              # add the labels as columns
```

Keys may have a prefix (`app.kubernetes.io/name`), values are at most 63 characters of letters, digits, `-`, `_` and `.`. The Kubernetes project recommends a standard set under `app.kubernetes.io/` (name, instance, version, component, part-of) so that tools agree. Labels are for selecting; **annotations** hold descriptive data that is never selected on, such as a build URL or a change cause.

[[lab-task:1]]

## Changing labels on live objects

```bash
kubectl label pods p1 owner=alice                 # add
kubectl label pods p1 owner=bob --overwrite       # change
kubectl label pods p1 owner-                      # remove (trailing dash)
kubectl label pods -l tier=frontend release=2 --overwrite   # many at once
```

Because controllers keep re-evaluating their selectors, a label edit is an operation. Remove the label a Service selects on and the pod leaves its endpoints immediately; change the label a ReplicaSet selects on and the set creates a replacement pod while the old one keeps running, outside its control. That is the standard way to isolate one misbehaving pod for debugging without losing capacity. When you change labels in bulk, run the same selector with `get` first to see exactly what it matches.

[[lab-task:2]]

## Namespaces and resource quotas

A **namespace** scopes names (the same name can exist in two namespaces) and attaches policy. A fresh cluster has `default`, `kube-system` (cluster components), `kube-public` and `kube-node-lease`. Most objects are namespaced; nodes, persistent volumes and namespaces themselves are not. Use `-n <ns>`, `-A` for all namespaces, or set a default with `kubectl config set-context --current --namespace=team-a`. Deleting a namespace deletes everything in it.

A **ResourceQuota** limits what a namespace may use: counts of objects (`pods`, `services`, `configmaps`) and sums of compute (`requests.cpu`, `limits.memory`). Creation that would exceed it is rejected with `exceeded quota`. A **LimitRange** sets per-pod defaults and bounds, so pods that forget their requests still fit the quota.

```bash
kubectl create namespace team-a
kubectl create quota pods-quota -n team-a --hard=pods=3
kubectl describe quota -n team-a           # Used and Hard side by side
```

Namespaces separate teams and environments for naming, quotas and access rules. They are not a network or security boundary on their own: add RBAC for who may act and network policies for who may talk.

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d35-q1", "type": "mcq",
    "prompt": "A ReplicaSet selects pods with `app=shop`. You change the label of one of its pods to `app=shop-debug`. What happens?",
    "options": [
      {"id": "a", "text": "The ReplicaSet starts a replacement pod, and the relabelled pod keeps running outside its control"},
      {"id": "b", "text": "The pod is deleted immediately"},
      {"id": "c", "text": "Nothing: selectors are only read at creation time"},
      {"id": "d", "text": "The label change is rejected"}
    ],
    "correct": "a",
    "explanation": "The ReplicaSet counts pods by selector. One fewer match means it creates a new pod; the relabelled pod is no longer owned by it and stays for inspection." },
  { "id": "d35-q2", "type": "mcq",
    "prompt": "Which statement about namespaces is correct?",
    "options": [
      {"id": "a", "text": "They scope names, quotas and access rules, but do not block network traffic between pods by themselves"},
      {"id": "b", "text": "Pods in different namespaces cannot reach each other"},
      {"id": "c", "text": "Nodes belong to exactly one namespace"},
      {"id": "d", "text": "Deleting a namespace keeps its objects"}
    ],
    "correct": "a",
    "explanation": "A namespace is an organisational scope. Isolation of traffic needs network policies, and isolation of access needs RBAC." }
] }
```
