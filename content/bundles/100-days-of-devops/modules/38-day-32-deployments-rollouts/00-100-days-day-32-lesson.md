---
kind: lesson
stable_key: 100-days/day-32/lesson
course: 100-days-of-devops
section: day-32-deployments-rollouts
section_title: 'Day 32: Deployments and rollouts'
section_position: 38
section_group: 'Block 4: Kubernetes (days 31 to 45)'
title: 'Day 32: Deployments, rolling updates and rollbacks'
estimated_minutes: 50
source:
  - original
---

A pod by itself is not replaced when it dies and cannot be updated without downtime. Real applications run under a controller. The Deployment is the one you use for stateless services: it keeps a number of identical pods alive and rolls out new versions gradually. The lab nodes are simulated, so pods become ready without running a real process, but the control plane does exactly the reconciliation it would do anywhere else.

## Deployments and ReplicaSets

A **Deployment** declares the pod template and the number of `replicas`. It creates a **ReplicaSet**, and the ReplicaSet creates and watches the pods. The chain is Deployment, ReplicaSet, Pod, and each level has a name derived from the previous one (`shop-5d7c9b6f4-x2k8q`). The **selector** tells the ReplicaSet which pods are its own, and the pod template's labels must match it.

```bash
kubectl create deployment shop --image=nginx:1.26 --replicas=3
kubectl get deployment,rs,pods -l app=shop
kubectl scale deployment shop --replicas=5
```

Delete one of the pods and a new one appears within a second: the ReplicaSet controller compares the desired count with the pods it finds and fills the gap. This reconcile loop is the pattern behind every Kubernetes controller.

[[lab-task:1]]

## Rolling updates

Change the pod template (usually the image) and the Deployment creates a new ReplicaSet, then moves replicas from the old to the new in steps. The pace is set by the **strategy**: `RollingUpdate` (default) with `maxSurge` and `maxUnavailable`, or `Recreate`, which kills all old pods first and accepts downtime. Both numbers can be counts or percentages (default 25% each).

```bash
kubectl set image deployment/shop nginx=nginx:1.27
kubectl rollout status deployment/shop
kubectl rollout history deployment/shop
```

Choosing `maxUnavailable: 0` with a surge of 1 keeps full capacity during the update. Pods must report ready before they count, which is why readiness probes matter: without one, a broken new version is "ready" the moment it starts and the rollout proceeds. Editing only `replicas` is not a rollout and creates no revision.

[[lab-task:2]]

## Revisions and rollbacks

Each template change is a **revision**, and the old ReplicaSets are kept (scaled to zero, up to `revisionHistoryLimit`, 10 by default). That history is what makes a rollback fast: no rebuild, just a scale-up of a ReplicaSet that already exists.

```bash
kubectl rollout history deployment/api
kubectl rollout undo deployment/api                  # previous revision
kubectl rollout undo deployment/api --to-revision=1  # a specific one
kubectl rollout pause deployment/api                 # batch several edits, then resume
```

A rollback is itself a new revision. If a rollout is stuck (new pods never become ready) Kubernetes does not undo it for you: after `progressDeadlineSeconds` the Deployment is marked as not progressing, and it is a human or a pipeline that decides to roll back.

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d32-q1", "type": "mcq",
    "prompt": "A Deployment with 4 replicas uses maxSurge 1 and maxUnavailable 1. What is the range of pods during an update?",
    "options": [
      {"id": "a", "text": "At most 5 pods exist and at least 3 are available"},
      {"id": "b", "text": "Exactly 4 pods at all times"},
      {"id": "c", "text": "At most 4 pods exist and at least 4 are available"},
      {"id": "d", "text": "All pods are replaced at once"}
    ],
    "correct": "a",
    "explanation": "Surge allows one pod above the desired count (5), unavailable allows one below (3 available). The two numbers trade speed against capacity." },
  { "id": "d32-q2", "type": "mcq",
    "prompt": "You run `kubectl scale deployment shop --replicas=6`. What happens to the rollout history?",
    "options": [
      {"id": "a", "text": "Nothing: scaling is not a change of the pod template, so no new revision is created"},
      {"id": "b", "text": "A new revision is created and the old one is deleted"},
      {"id": "c", "text": "All pods are restarted"},
      {"id": "d", "text": "The Deployment is rolled back"}
    ],
    "correct": "a",
    "explanation": "Revisions are created only when the pod template changes. Replica count lives outside the template." }
] }
```
