---
kind: lesson
id_key: 100-days/day-32/lesson
course: 100-days-of-devops
section: day-32-deployments-rollouts
section_title: "Day 32: Deployments and rollouts"
section_position: 38
title: "Day 32: Deployments, rolling updates and rollbacks"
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
    for i in $(seq 1 60); do kubectl cluster-info >/dev/null 2>&1 && break; sleep 1; done
    kubectl cluster-info >/dev/null 2>&1 || { echo "cluster not ready"; exit 1; }
    mkdir -p /home/labuser/work/day-32
    # The platform team's service: revision 1 is good, revision 2 is a bad release. Seeded once.
    if ! kubectl get deployment api >/dev/null 2>&1; then
      kubectl create deployment api --image=nginx:1.25 --replicas=2
      kubectl rollout status deployment/api --timeout=90s
      kubectl set image deployment/api nginx=nginx:1.99-broken
      kubectl rollout status deployment/api --timeout=90s
    fi
  tasks:
  - id_key: create-deployment
    title: Create a Deployment with three replicas
    points: 25
    is_stateful: true
    description: |
      Create a Deployment named `shop` with three replicas of the image `nginx:1.26`. Its pods must carry the label `app=shop`, and the Deployment's selector must match that label.

      Afterwards run `kubectl get deployment,rs,pods -l app=shop` and follow the chain Deployment, ReplicaSet, Pods.
    verification_script: |
      #!/bin/bash
      d=$(kubectl get deployment shop -o jsonpath='{.spec.replicas}|{.status.readyReplicas}|{.spec.template.spec.containers[0].image}|{.spec.selector.matchLabels.app}|{.spec.template.metadata.labels.app}' 2>/dev/null) || { echo "deployment shop not found"; exit 1; }
      test "$d" = "3|3|nginx:1.26|shop|shop" || { echo "shop must have 3 ready replicas of nginx:1.26 selecting app=shop (replicas|ready|image|selector|pod label = $d)"; exit 1; }
      n=$(kubectl get pods -l app=shop -o name | wc -l)
      test "$n" = 3 || { echo "expected 3 pods labelled app=shop, found $n"; exit 1; }
    hint_context: |
      Hint 1: `kubectl create deployment --help` shows the flags; the name is the first argument.
      Hint 2: `kubectl create deployment shop --image=nginx:1.26 --replicas=3` already labels the pods `app=shop`.
      Hint 3: Wait for it with `kubectl rollout status deployment/shop`.
    explanation_context: |
      A Deployment owns a ReplicaSet, and the ReplicaSet owns the pods and keeps their count equal to `replicas`. The selector ties them together: the ReplicaSet manages every pod whose labels match it, which is why the pod template labels must satisfy the selector (the API refuses a Deployment where they do not). Delete a pod and the ReplicaSet creates a new one; that reconcile loop is the reason you almost never run bare pods.
    solution_script: |
      kubectl delete deployment shop --ignore-not-found >/dev/null
      kubectl create deployment shop --image=nginx:1.26 --replicas=3
      kubectl rollout status deployment/shop --timeout=90s
  - id_key: rolling-update
    title: Roll out a new version without losing capacity
    points: 25
    is_stateful: true
    description: |
      Update `shop` to `nginx:1.27` as a real rolling update that never goes below three available pods: strategy `RollingUpdate` with `maxSurge: 1` and `maxUnavailable: 0`.

      The rollout must finish, and the old ReplicaSet must remain (scaled to zero) so that a rollback is possible. Look at it with `kubectl rollout history deployment/shop`.
    verification_script: |
      #!/bin/bash
      d=$(kubectl get deployment shop -o jsonpath='{.spec.template.spec.containers[0].image}|{.spec.strategy.type}|{.spec.strategy.rollingUpdate.maxSurge}|{.spec.strategy.rollingUpdate.maxUnavailable}|{.status.updatedReplicas}|{.status.readyReplicas}|{.metadata.annotations.deployment\.kubernetes\.io/revision}' 2>/dev/null) || { echo "deployment shop not found"; exit 1; }
      IFS='|' read -r img typ surge unav upd ready rev <<<"$d"
      test "$img" = "nginx:1.27" || { echo "shop must run nginx:1.27 (it runs $img)"; exit 1; }
      test "$typ|$surge|$unav" = "RollingUpdate|1|0" || { echo "strategy must be RollingUpdate with maxSurge 1 and maxUnavailable 0 (got $typ|$surge|$unav)"; exit 1; }
      test "$upd|$ready" = "3|3" || { echo "the rollout is not finished (updated=$upd ready=$ready)"; exit 1; }
      test "${rev:-0}" -ge 2 || { echo "no second revision exists: this was a recreate, not a rollout"; exit 1; }
      r=$(kubectl get rs -l app=shop -o jsonpath='{range .items[*]}{.spec.replicas} {end}' | tr ' ' '\n' | sort -n | tr '\n' ' ')
      test "$r" = "0 3 " || { echo "expected one ReplicaSet with 3 replicas and the old one scaled to 0 (got: $r)"; exit 1; }
    hint_context: |
      Hint 1: The strategy is part of the Deployment spec: `kubectl patch deployment shop -p '{"spec":{"strategy":...}}'` or `kubectl edit deployment shop`.
      Hint 2: The image changes with `kubectl set image deployment/shop nginx=nginx:1.27` (the container is named `nginx`).
      Hint 3: `kubectl rollout status deployment/shop` blocks until the rollout is complete.
    explanation_context: |
      A rolling update creates a new ReplicaSet and moves pods over gradually. `maxSurge` is how many pods above `replicas` may exist during the update, `maxUnavailable` how many may be missing. With `0` unavailable and `1` surge Kubernetes starts one new pod, waits until it is ready, then removes one old pod: capacity never dips, at the cost of one extra pod and a slower rollout. The old ReplicaSet stays at zero replicas as history, which is exactly what `rollout undo` uses. Deleting and recreating the Deployment would leave no history and a downtime window; the check looks for the history to tell the two apart.
    solution_script: |
      kubectl delete deployment shop --ignore-not-found >/dev/null
      kubectl create deployment shop --image=nginx:1.26 --replicas=3
      kubectl rollout status deployment/shop --timeout=90s
      kubectl patch deployment shop -p '{"spec":{"strategy":{"type":"RollingUpdate","rollingUpdate":{"maxSurge":1,"maxUnavailable":0}}}}'
      kubectl set image deployment/shop nginx=nginx:1.27
      kubectl rollout status deployment/shop --timeout=90s
  - id_key: rollback
    title: Roll the broken release of api back
    points: 25
    is_stateful: true
    description: |
      The Deployment `api` was updated to the image `nginx:1.99-broken` and is the current release. Look at `kubectl rollout history deployment/api`, then return it to the previous good revision with a rollback command (not by deleting it).

      It must end up running `nginx:1.25` with both replicas ready.
    verification_script: |
      #!/bin/bash
      d=$(kubectl get deployment api -o jsonpath='{.spec.template.spec.containers[0].image}|{.status.readyReplicas}|{.status.updatedReplicas}|{.metadata.annotations.deployment\.kubernetes\.io/revision}' 2>/dev/null) || { echo "deployment api not found"; exit 1; }
      IFS='|' read -r img ready upd rev <<<"$d"
      test "$img" = "nginx:1.25" || { echo "api must be back on nginx:1.25 (it runs $img)"; exit 1; }
      test "$ready|$upd" = "2|2" || { echo "api must have 2 ready, updated replicas (ready=$ready updated=$upd)"; exit 1; }
      test "${rev:-0}" -ge 3 || { echo "api has not been rolled forward through a new revision (revision $rev): do not delete and recreate it"; exit 1; }
    hint_context: |
      Hint 1: `kubectl rollout history deployment/api` lists the revisions; `--revision=1` shows what one contained.
      Hint 2: `kubectl rollout undo deployment/api` goes back one revision; `--to-revision=N` picks one.
      Hint 3: Confirm with `kubectl rollout status deployment/api` and `kubectl get deployment api -o wide`.
    explanation_context: |
      Rollbacks work because every change to the pod template is a new revision backed by an old ReplicaSet kept at zero replicas. `rollout undo` scales the old ReplicaSet up and the broken one down using the same rolling strategy, and the result is recorded as a new revision (here revision 3 holds the old template again), it does not rewind the counter. The default history limit is ten revisions, so it is a short-term safety net, not an archive; the real fix is a pipeline that deploys a known image tag, not `latest`.
    solution_script: |
      if [ "$(kubectl get deployment api -o jsonpath='{.spec.template.spec.containers[0].image}')" != nginx:1.25 ]; then kubectl rollout undo deployment/api --to-revision=1; fi
      kubectl rollout status deployment/api --timeout=90s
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
