---
kind: lesson
id_key: 100-days/day-41/lesson
course: 100-days-of-devops
section: day-41-scheduling
section_title: "Day 41: Scheduling"
section_position: 49
title: "Day 41: Taints, tolerations, node affinity and topology spread"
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
    # Three simulated worker nodes next to the built-in kwok-node. node-b is the "GPU" machine.
    for n in node-a node-b node-c; do
    kubectl apply -f - >/dev/null <<EOF
    apiVersion: v1
    kind: Node
    metadata:
      name: $n
      labels: {kubernetes.io/hostname: $n, kubernetes.io/os: linux, type: kwok}
      annotations: {kwok.x-k8s.io/node: fake}
    status:
      allocatable: {cpu: "8", memory: 32Gi, pods: "110"}
      capacity: {cpu: "8", memory: 32Gi, pods: "110"}
    EOF
    done
    kubectl label node node-b pool=gpu --overwrite >/dev/null
    kubectl label node kwok-node topology.kubernetes.io/zone=z1 --overwrite >/dev/null
    kubectl label node node-a topology.kubernetes.io/zone=z2 --overwrite >/dev/null
    kubectl label node node-c topology.kubernetes.io/zone=z3 --overwrite >/dev/null
    kubectl create namespace d41 --dry-run=client -o yaml | kubectl apply -f - >/dev/null
    # A general purpose workload that is already running, spread over every node.
    kubectl apply -f /home/labuser/work/web.yaml >/dev/null
  files:
  - path: web.yaml
    content: |
      apiVersion: apps/v1
      kind: Deployment
      metadata:
        name: web
        namespace: d41
      spec:
        replicas: 6
        selector:
          matchLabels: {app: web}
        template:
          metadata:
            labels: {app: web}
          spec:
            containers:
            - name: web
              image: nginx:1.27
  - path: trainer.yaml
    content: |
      apiVersion: apps/v1
      kind: Deployment
      metadata:
        name: trainer
        namespace: d41
      spec:
        replicas: 3
        selector:
          matchLabels: {app: trainer}
        template:
          metadata:
            labels: {app: trainer}
          spec:
            containers:
            - name: trainer
              image: busybox:1.36
              command: ["sleep", "3600"]
  - path: cache.yaml
    content: |
      apiVersion: apps/v1
      kind: Deployment
      metadata:
        name: cache
        namespace: d41
      spec:
        replicas: 2
        selector:
          matchLabels: {app: cache}
        template:
          metadata:
            labels: {app: cache}
          spec:
            containers:
            - name: cache
              image: redis:7
  - path: api.yaml
    content: |
      apiVersion: apps/v1
      kind: Deployment
      metadata:
        name: api
        namespace: d41
      spec:
        replicas: 6
        selector:
          matchLabels: {app: api}
        template:
          metadata:
            labels: {app: api}
          spec:
            containers:
            - name: api
              image: nginx:1.27
  tasks:
  - id_key: reserve-gpu-node
    title: Reserve node-b for the trainer
    points: 25
    is_stateful: true
    description: |
      `node-b` is the GPU machine (it has the label `pool=gpu`). Only the `trainer` Deployment in namespace `d41` may run there, and everything else must stay off it.

      1. Taint `node-b` with `dedicated=gpu:NoSchedule`.
      2. Edit `trainer.yaml` so its pods tolerate that taint and are pinned to nodes labelled `pool=gpu`, then apply it.
      3. The `web` Deployment is already running, and some of its pods landed on `node-b` before you tainted it. Move them off.

      The check wants all three `trainer` pods running on `node-b` and no `web` pod there.
    verification_script: |
      ns=d41
      t=$(kubectl get node node-b -o jsonpath='{range .spec.taints[*]}{.key}={.value}:{.effect}{"\n"}{end}' 2>/dev/null)
      [ "$t" = "dedicated=gpu:NoSchedule" ] || { echo "node-b must carry exactly the taint dedicated=gpu:NoSchedule"; exit 1; }
      tol=$(kubectl get deploy trainer -n $ns -o jsonpath='{range .spec.template.spec.tolerations[*]}{.key}|{.operator}|{.value}|{.effect}{"\n"}{end}' 2>/dev/null) || { echo "deployment trainer not found in namespace d41"; exit 1; }
      echo "$tol" | grep -Eq '^dedicated\|(Equal\|gpu|Exists\|)\|(NoSchedule)?$' || { echo "trainer does not tolerate dedicated=gpu:NoSchedule"; exit 1; }
      sel=$(kubectl get deploy trainer -n $ns -o jsonpath='{.spec.template.spec.nodeSelector.pool}')
      aff=$(kubectl get deploy trainer -n $ns -o jsonpath='{.spec.template.spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[*].matchExpressions[*].key}')
      { [ "$sel" = gpu ] || echo "$aff" | grep -qx pool; } || { echo "trainer must be pinned to pool=gpu nodes (nodeSelector or node affinity)"; exit 1; }
      pods() { kubectl get pods -n $ns -l app=$1 -o go-template='{{range .items}}{{if not .metadata.deletionTimestamp}}{{.spec.nodeName}} {{.status.phase}}{{"\n"}}{{end}}{{end}}'; }
      n=$(pods trainer | grep -c '^node-b Running$')
      [ "$n" = 3 ] || { echo "expected 3 trainer pods Running on node-b, found $n"; exit 1; }
      [ "$(pods trainer | grep -vc '^node-b ')" = 0 ] || { echo "a trainer pod runs on another node"; exit 1; }
      kubectl get deploy web -n $ns -o jsonpath='{.spec.template.spec.tolerations[*].key}' | grep -q dedicated && { echo "web must not tolerate the gpu taint"; exit 1; }
      pods web | grep -q '^node-b ' && { echo "web pods are still on node-b: a NoSchedule taint does not evict pods that already run there"; exit 1; }
      [ "$(pods web | grep -c ' Running$')" = 6 ] || { echo "web should still have 6 running pods"; exit 1; }
    hint_context: |
      Hint 1: `kubectl taint nodes node-b dedicated=gpu:NoSchedule` adds the taint. A pod needs a matching entry under `spec.template.spec.tolerations` to be allowed onto the node.
      Hint 2: A toleration only permits a node, it does not choose it. Add `nodeSelector: {pool: gpu}` as well. For `web`: what kind of taint effect would evict running pods, and what is the gentler way to make them reschedule?
      Hint 3: tolerations: `- {key: dedicated, operator: Equal, value: gpu, effect: NoSchedule}` and `nodeSelector: {pool: gpu}` under the pod spec of `trainer.yaml`, then `kubectl apply -f trainer.yaml`. Restart web with `kubectl rollout restart deployment/web -n d41`.
    explanation_context: |
      A taint repels pods from a node and a toleration lets a pod ignore it. The two halves do different jobs: tainting keeps the wrong pods out, but it never attracts the right ones, which is why the trainer also needs a nodeSelector (or node affinity) for `pool=gpu`. The effect matters: `NoSchedule` only affects new placements, so pods that were already running on `node-b` stay until something recreates them (`NoExecute` would evict them straight away). A rolling restart creates fresh pods, and the scheduler now keeps them off the tainted node. The check reads the node, the Deployment spec and where each pod really runs.
    solution_script: |
      cd /home/labuser/work
      kubectl taint nodes node-b dedicated=gpu:NoSchedule --overwrite
      cat > trainer.yaml <<'EOF'
      apiVersion: apps/v1
      kind: Deployment
      metadata:
        name: trainer
        namespace: d41
      spec:
        replicas: 3
        selector:
          matchLabels: {app: trainer}
        template:
          metadata:
            labels: {app: trainer}
          spec:
            nodeSelector: {pool: gpu}
            tolerations:
            - {key: dedicated, operator: Equal, value: gpu, effect: NoSchedule}
            containers:
            - name: trainer
              image: busybox:1.36
              command: ["sleep", "3600"]
      EOF
      kubectl apply -f trainer.yaml
      kubectl rollout restart deployment/web -n d41
      kubectl rollout status deployment/web -n d41 --timeout=60s
  - id_key: ssd-affinity
    title: Require SSD nodes with node affinity
    points: 25
    is_stateful: true
    description: |
      The `cache` Deployment (`cache.yaml`, namespace `d41`) needs fast disks. Label the nodes `node-a` and `node-c` with `disk=ssd` (and no other node).

      Then make `cache` run only on nodes labelled `disk=ssd` using a **required node affinity** (`requiredDuringSchedulingIgnoredDuringExecution` with `matchExpressions`, operator `In`). A plain `nodeSelector` is not accepted this time. Apply it.
    verification_script: |
      ns=d41
      ssd=$(kubectl get nodes -l disk=ssd -o jsonpath='{range .items[*]}{.metadata.name}{"\n"}{end}' | sort | tr '\n' ' ')
      [ "$ssd" = "node-a node-c " ] || { echo "exactly node-a and node-c must carry disk=ssd, found: $ssd"; exit 1; }
      kubectl get deploy cache -n $ns >/dev/null 2>&1 || { echo "deployment cache not found"; exit 1; }
      ex=$(kubectl get deploy cache -n $ns -o jsonpath='{range .spec.template.spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms[*].matchExpressions[*]}{.key}|{.operator}|{.values}{"\n"}{end}')
      echo "$ex" | grep -Fxq 'disk|In|["ssd"]' || { echo "cache needs a required node affinity: disk In [ssd]"; exit 1; }
      [ -z "$(kubectl get deploy cache -n $ns -o jsonpath='{.spec.template.spec.nodeName}{.spec.template.spec.nodeSelector}')" ] || { echo "use node affinity, not nodeName or nodeSelector"; exit 1; }
      p=$(kubectl get pods -n $ns -l app=cache -o go-template='{{range .items}}{{if not .metadata.deletionTimestamp}}{{.spec.nodeName}} {{.status.phase}}{{"\n"}}{{end}}{{end}}')
      [ "$(echo "$p" | grep -cE '^node-(a|c) Running$')" = 2 ] || { echo "both cache pods must be Running on node-a or node-c, found: $p"; exit 1; }
    hint_context: |
      Hint 1: `kubectl label nodes node-a node-c disk=ssd`. Node affinity lives under `spec.template.spec.affinity.nodeAffinity` in the Deployment's pod template.
      Hint 2: The required form is `requiredDuringSchedulingIgnoredDuringExecution` with a `nodeSelectorTerms` list; each term has `matchExpressions` of `key`, `operator` and `values`.
      Hint 3: `affinity: {nodeAffinity: {requiredDuringSchedulingIgnoredDuringExecution: {nodeSelectorTerms: [{matchExpressions: [{key: disk, operator: In, values: [ssd]}]}]}}}` under the pod spec, then `kubectl apply -f cache.yaml`.
    explanation_context: |
      Node affinity is the expressive version of `nodeSelector`: operators such as `In`, `NotIn`, `Exists` and `Gt`, and two strengths. `required...` is a hard rule (the pod stays Pending if no node fits), `preferred...` is a weighted hint the scheduler tries to honour. The "IgnoredDuringExecution" part says the rule is only checked at scheduling time: relabelling a node later does not move running pods. Labels are the contract between nodes and workloads, so decide them once (here `disk=ssd`) and let manifests ask for them.
    solution_script: |
      cd /home/labuser/work
      kubectl label nodes node-a node-c disk=ssd --overwrite
      cat > cache.yaml <<'EOF'
      apiVersion: apps/v1
      kind: Deployment
      metadata:
        name: cache
        namespace: d41
      spec:
        replicas: 2
        selector:
          matchLabels: {app: cache}
        template:
          metadata:
            labels: {app: cache}
          spec:
            affinity:
              nodeAffinity:
                requiredDuringSchedulingIgnoredDuringExecution:
                  nodeSelectorTerms:
                  - matchExpressions:
                    - {key: disk, operator: In, values: [ssd]}
            containers:
            - name: cache
              image: redis:7
      EOF
      kubectl delete deployment cache -n d41 --ignore-not-found --wait=true >/dev/null
      kubectl apply -f cache.yaml
  - id_key: zone-spread
    title: Spread the API evenly over the zones
    points: 25
    is_stateful: true
    description: |
      The nodes `kwok-node`, `node-a` and `node-c` are in the zones `z1`, `z2` and `z3` (label `topology.kubernetes.io/zone`). The `api` Deployment (`api.yaml`, 6 replicas) must tolerate losing a zone.

      Add a **topology spread constraint** to its pod template: `maxSkew: 1`, topology key `topology.kubernetes.io/zone`, `whenUnsatisfiable: DoNotSchedule`, selecting the pods by `app: api`. Apply it. The check wants 2 pods in each zone.
    verification_script: |
      ns=d41
      c=$(kubectl get deploy api -n $ns -o jsonpath='{range .spec.template.spec.topologySpreadConstraints[*]}{.maxSkew}|{.topologyKey}|{.whenUnsatisfiable}|{.labelSelector.matchLabels.app}{"\n"}{end}' 2>/dev/null) || { echo "deployment api not found"; exit 1; }
      echo "$c" | grep -Fxq '1|topology.kubernetes.io/zone|DoNotSchedule|api' || { echo "api needs a topologySpreadConstraint: maxSkew 1, zone key, DoNotSchedule, labelSelector app=api"; exit 1; }
      zones=$(kubectl get nodes -o go-template='{{range .items}}{{.metadata.name}} {{index .metadata.labels "topology.kubernetes.io/zone"}}{{"\n"}}{{end}}')
      pods=$(kubectl get pods -n $ns -l app=api -o go-template='{{range .items}}{{if not .metadata.deletionTimestamp}}{{.spec.nodeName}} {{.status.phase}}{{"\n"}}{{end}}{{end}}')
      echo "$pods" | grep -vq ' Running$' && { echo "all api pods must be Running"; exit 1; }
      r=$(awk 'NR==FNR{z[$1]=$2;next}{c[z[$1]]++}END{for(k in c)print k"="c[k]}' <(echo "$zones") <(echo "$pods") | sort | tr '\n' ' ')
      [ "$r" = "z1=2 z2=2 z3=2 " ] || { echo "expected 2 api pods in each of z1, z2, z3, found: $r"; exit 1; }
    hint_context: |
      Hint 1: The field is `topologySpreadConstraints` in the pod spec (same level as `containers`). It is a list.
      Hint 2: Each entry has `maxSkew`, `topologyKey`, `whenUnsatisfiable` and a `labelSelector` that picks the pods to count.
      Hint 3: `topologySpreadConstraints: [{maxSkew: 1, topologyKey: topology.kubernetes.io/zone, whenUnsatisfiable: DoNotSchedule, labelSelector: {matchLabels: {app: api}}}]`, then `kubectl apply -f api.yaml`.
    explanation_context: |
      Spreading is about failure domains. `maxSkew` is the largest allowed difference in pod count between the fullest and emptiest domain; `DoNotSchedule` makes it a hard rule (pods wait rather than pile up), `ScheduleAnyway` makes it a preference. The default scheduler already spreads a little, so a healthy-looking result proves nothing: the spec must state the intent, otherwise the next rollout or node drain may concentrate the pods. Topology spread replaced most uses of pod anti-affinity because it scales to many replicas and says "evenly" instead of "never two together".
    solution_script: |
      cd /home/labuser/work
      cat > api.yaml <<'EOF'
      apiVersion: apps/v1
      kind: Deployment
      metadata:
        name: api
        namespace: d41
      spec:
        replicas: 6
        selector:
          matchLabels: {app: api}
        template:
          metadata:
            labels: {app: api}
          spec:
            topologySpreadConstraints:
            - maxSkew: 1
              topologyKey: topology.kubernetes.io/zone
              whenUnsatisfiable: DoNotSchedule
              labelSelector:
                matchLabels: {app: api}
            containers:
            - name: api
              image: nginx:1.27
      EOF
      kubectl delete deployment api -n d41 --ignore-not-found --wait=true >/dev/null
      kubectl apply -f api.yaml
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
