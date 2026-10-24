---
kind: lesson
id_key: 100-days/day-35/lesson
course: 100-days-of-devops
section: day-35-labels-namespaces
section_title: "Day 35: Labels, selectors and namespaces"
section_position: 41
title: "Day 35: Labels, selectors, namespaces and quotas"
position: 0
estimated_minutes: 45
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
    D=/home/labuser/work/day-35
    mkdir -p "$D/.orig"
    # Nine pods with mixed labels, created once so a re-run keeps the student's relabelling.
    if [ ! -e "$D/.seeded" ]; then
      mk() { kubectl run "$1" --image=nginx:1.27 --labels="$2" >/dev/null; }
      mk p1 env=prod,tier=frontend
      mk p2 env=prod,tier=frontend,debug=true
      mk p3 env=prod,tier=db
      mk p4 env=staging,tier=frontend
      mk p5 env=staging,tier=frontend,debug=true
      mk p6 env=staging,tier=backend
      mk p7 env=dev,tier=frontend
      mk p8 env=dev,tier=backend,debug=true
      mk p9 env=prod,tier=backend
      printf 'p1\np2\np4\np5\np6\np9\n' > "$D/.orig/expected-selected.txt"
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: select
    title: Select pods with a set-based label selector
    points: 25
    is_stateful: true
    description: |
      Nine pods `p1` to `p9` run in the `default` namespace with labels `env`, `tier` and sometimes `debug`. Using ONE label selector, list every pod whose `env` is `prod` or `staging` and whose `tier` is not `db`, and write the pod names, one per line, to `/home/labuser/work/day-35/selected.txt`.

      Use `kubectl get pods --show-labels` to look at the data first. The selector must use set-based syntax (`in`, `!=`), not a list of names.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-35
      test -s "$D/selected.txt" || { echo "$D/selected.txt is missing or empty"; exit 1; }
      got=$(sed 's|^pod/||' "$D/selected.txt" | grep -v '^$' | sort | tr '\n' ' ')
      want=$(sort "$D/.orig/expected-selected.txt" | tr '\n' ' ')
      test "$got" = "$want" || { echo "the file lists the wrong pods (listed: $got)"; exit 1; }
    hint_context: |
      Hint 1: `-l` takes a selector. A comma means AND.
      Hint 2: Set-based selectors look like `env in (prod,staging)` and `tier!=db`; quote them so the shell leaves them alone.
      Hint 3: `kubectl get pods -l 'env in (prod,staging),tier!=db' -o name | sed 's|pod/||' > /home/labuser/work/day-35/selected.txt`.
    explanation_context: |
      Labels are the only way Kubernetes groups objects: services find pods, Deployments own ReplicaSets and `kubectl` filters by them. A selector can be equality based (`env=prod`, `tier!=db`) or set based (`env in (prod,staging)`, `env notin (dev)`, `debug` for "has the label", `!debug` for "does not"). Several requirements separated by commas must all hold. The same syntax is used in `matchExpressions` inside Deployments and Services' newer cousins, so it is worth knowing well.
    solution_script: |
      kubectl get pods -l 'env in (prod,staging),tier!=db' -o name | sed 's|pod/||' > /home/labuser/work/day-35/selected.txt
  - id_key: relabel
    title: Promote the staging frontends and remove the debug label
    points: 25
    is_stateful: true
    description: |
      Change the labels of the running pods in place, without deleting any pod:

      1. every pod with `env=staging` AND `tier=frontend` must get `env=prod`
      2. the label `debug` must be removed from ALL pods

      Use selectors so that one command changes several pods. All nine pods must still exist afterwards, and pods that did not match (for example `p6`, `p7`, `p8`) must keep their `env`.
    verification_script: |
      #!/bin/bash
      n=$(kubectl get pods -o name | wc -l)
      test "$n" = 9 || { echo "expected the 9 original pods, found $n: relabel the pods, do not delete them"; exit 1; }
      l=$(kubectl get pods -l debug -o name | wc -l)
      test "$l" = 0 || { echo "$l pods still have the debug label"; exit 1; }
      e=$(kubectl get pods -o jsonpath='{range .items[*]}{.metadata.name}={.metadata.labels.env} {end}' | tr ' ' '\n' | sort | tr '\n' ' ')
      want="p1=prod p2=prod p3=prod p4=prod p5=prod p6=staging p7=dev p8=dev p9=prod "
      test "$e" = "$want" || { echo "env labels are wrong (got: $e)"; exit 1; }
    hint_context: |
      Hint 1: `kubectl label pods -l <selector> key=value` changes every pod the selector matches. An existing label needs `--overwrite`.
      Hint 2: A label is removed by naming it with a trailing dash: `kubectl label pods --all debug-`.
      Hint 3: `kubectl label pods -l env=staging,tier=frontend env=prod --overwrite` and `kubectl label pods --all debug-`.
    explanation_context: |
      Labels can be changed on live objects, and everything that selects by label reacts at once: relabel a pod and a Service starts or stops sending it traffic, relabel it so that a ReplicaSet no longer matches and the ReplicaSet creates a replacement while the old pod keeps running (a classic way to pull one pod out for debugging). Selecting with `-l` and acting on all matches is safer than naming pods one by one, but check what the selector matches first with `kubectl get -l ...` before you change anything.
    solution_script: |
      kubectl label pods -l env=staging,tier=frontend env=prod --overwrite
      kubectl label pods --all debug- >/dev/null
  - id_key: namespace-quota
    title: Create a namespace with a pod quota
    points: 25
    is_stateful: true
    description: |
      Create the namespace `team-a` with the label `team=a`. In it create the ResourceQuota `pods-quota` that allows at most `3` pods, and run three pods in the namespace (any names, image `nginx:1.27`).

      A fourth pod must then be refused. You can try it: `kubectl run extra -n team-a --image=nginx:1.27` should fail with "exceeded quota".
    verification_script: |
      #!/bin/bash
      l=$(kubectl get namespace team-a -o jsonpath='{.metadata.labels.team}' 2>/dev/null) || { echo "namespace team-a not found"; exit 1; }
      test "$l" = a || { echo "namespace team-a needs the label team=a (got '$l')"; exit 1; }
      q=$(kubectl get resourcequota pods-quota -n team-a -o jsonpath='{.spec.hard.pods}' 2>/dev/null) || { echo "ResourceQuota pods-quota not found in team-a"; exit 1; }
      test "$q" = 3 || { echo "pods-quota must allow 3 pods (got '$q')"; exit 1; }
      n=$(kubectl get pods -n team-a -o name | wc -l)
      test "$n" = 3 || { echo "team-a must run exactly 3 pods (found $n)"; exit 1; }
      if kubectl run quota-probe -n team-a --image=nginx:1.27 >/dev/null 2>&1; then
        kubectl delete pod quota-probe -n team-a --now >/dev/null 2>&1
        echo "a fourth pod was accepted: the quota does not limit pods yet (it counts new pods after a few seconds, wait and retry)"; exit 1
      fi
    hint_context: |
      Hint 1: `kubectl create namespace team-a`, then `kubectl label namespace team-a team=a`.
      Hint 2: `kubectl create quota pods-quota -n team-a --hard=pods=3`. Create the quota before the pods, or the controller counts them later.
      Hint 3: `for i in 1 2 3; do kubectl run web$i -n team-a --image=nginx:1.27; done`. The quota may need a few seconds to count them before it rejects the fourth.
    explanation_context: |
      A namespace is a scope for names and for policy: two teams can both have a pod called `web`, and quotas, RBAC roles and network policies attach to the namespace. A ResourceQuota caps what the namespace may consume (object counts such as pods or services, or the sum of cpu and memory requests); creation is refused with `exceeded quota` once the limit is reached. A quota on cpu or memory also forces every pod to declare requests, which is why it is usually paired with a LimitRange that supplies defaults. Namespaces are a soft boundary, not a security one: without network policies pods in different namespaces can still talk to each other.
    solution_script: |
      kubectl create namespace team-a --dry-run=client -o yaml | kubectl apply -f - >/dev/null
      kubectl label namespace team-a team=a --overwrite
      kubectl create quota pods-quota -n team-a --hard=pods=3 --dry-run=client -o yaml | kubectl apply -f - >/dev/null
      for i in 1 2 3; do kubectl get pod web$i -n team-a >/dev/null 2>&1 || kubectl run web$i -n team-a --image=nginx:1.27 >/dev/null; done
      for i in $(seq 1 30); do [ "$(kubectl get resourcequota pods-quota -n team-a -o jsonpath='{.status.used.pods}')" = 3 ] && break; sleep 1; done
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
