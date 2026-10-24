---
kind: lesson
id_key: 100-days/day-36/lesson
course: 100-days-of-devops
section: day-36-probes-resources
section_title: "Day 36: Probes and resources"
section_position: 43
title: "Day 36: Requests, limits, QoS classes and health probes"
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
    D=/home/labuser/work/day-36
    for i in $(seq 1 60); do kubectl cluster-info >/dev/null 2>&1 && break; sleep 1; done
    kubectl cluster-info >/dev/null 2>&1 || { echo "cluster not ready"; exit 1; }
    mkdir -p "$D"
    kubectl create namespace qos --dry-run=client -o yaml | kubectl apply -f - >/dev/null
    kubectl create namespace team-a --dry-run=client -o yaml | kubectl apply -f - >/dev/null
    if [ ! -e "$D/.seeded" ]; then
      cat > "$D/README.txt" <<'EOF'
    Day 36 runs on a real Kubernetes control plane whose nodes are simulated.
    The scheduler, quota and limit admission, and QoS classification are real.
    Probes are stored and validated but never run: nothing here executes a container.
    The shop app (task 3) needs up to 50 seconds to start, then answers /ready and /healthz on port 8080.
    EOF
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: qos
    title: Create one pod for each QoS class
    points: 25
    is_stateful: true
    description: |
      In the namespace `qos`, create three pods, each with one container (image `nginx:1.27`):

      - `guaranteed`: requests and limits are set for CPU (`250m`) and memory (`128Mi`) and are equal
      - `burstable`: requests CPU `100m` and memory `64Mi`, with a memory limit of `256Mi` and no CPU limit
      - `besteffort`: no requests and no limits at all

      Kubernetes decides the QoS class itself from what you wrote. Check it with `kubectl get pod -o jsonpath='{.status.qosClass}'`.
    verification_script: |
      for p in guaranteed:Guaranteed burstable:Burstable besteffort:BestEffort; do
        n=${p%%:*}; want=${p##*:}
        got=$(kubectl -n qos get pod "$n" -o jsonpath='{.status.qosClass}' 2>/dev/null) || { echo "pod $n not found in namespace qos"; exit 1; }
        [ "$got" = "$want" ] || { echo "pod $n has QoS class '$got', expected $want"; exit 1; }
      done
      r() { kubectl -n qos get pod "$1" -o jsonpath="$2"; }
      [ "$(r guaranteed '{.spec.containers[0].resources.requests.cpu}/{.spec.containers[0].resources.limits.cpu}/{.spec.containers[0].resources.requests.memory}/{.spec.containers[0].resources.limits.memory}')" = "250m/250m/128Mi/128Mi" ] || { echo "guaranteed needs cpu 250m and memory 128Mi as both request and limit"; exit 1; }
      [ "$(r burstable '{.spec.containers[0].resources.requests.cpu}/{.spec.containers[0].resources.requests.memory}/{.spec.containers[0].resources.limits.memory}/{.spec.containers[0].resources.limits.cpu}')" = "100m/64Mi/256Mi/" ] || { echo "burstable needs requests 100m/64Mi, a 256Mi memory limit and no CPU limit"; exit 1; }
    hint_context: |
      Hint 1: A pod is Guaranteed only when every container has CPU and memory requests equal to its limits. BestEffort means nothing is set. Everything else is Burstable.
      Hint 2: Write a manifest with `resources: {requests: {cpu: 250m, memory: 128Mi}, limits: {cpu: 250m, memory: 128Mi}}` for the first pod, and apply all three with `kubectl apply -n qos -f`.
      Hint 3: For `burstable` use `requests: {cpu: 100m, memory: 64Mi}` and `limits: {memory: 256Mi}` only. You cannot change the resources of a running pod: delete and create it again if you got one wrong.
    explanation_context: |
      The QoS class is derived, never chosen: the API server computes it on creation from the requests and limits of all containers. Guaranteed pods (requests equal limits for CPU and memory) are the last to be evicted when a node runs short of memory, Burstable pods come next, ordered by how far they exceed their requests, and BestEffort pods go first. The scheduler places pods by their requests, not by their limits or real usage, so a pod without requests looks free to the scheduler and is the first to suffer on a crowded node.
    solution_script: |
      kubectl -n qos delete pod guaranteed burstable besteffort --ignore-not-found --wait=false >/dev/null
      sleep 1
      kubectl apply -n qos -f - <<'EOF'
      apiVersion: v1
      kind: Pod
      metadata: {name: guaranteed}
      spec:
        containers:
        - name: app
          image: nginx:1.27
          resources:
            requests: {cpu: 250m, memory: 128Mi}
            limits: {cpu: 250m, memory: 128Mi}
      ---
      apiVersion: v1
      kind: Pod
      metadata: {name: burstable}
      spec:
        containers:
        - name: app
          image: nginx:1.27
          resources:
            requests: {cpu: 100m, memory: 64Mi}
            limits: {memory: 256Mi}
      ---
      apiVersion: v1
      kind: Pod
      metadata: {name: besteffort}
      spec:
        containers:
        - name: app
          image: nginx:1.27
      EOF
  - id_key: quota
    title: Protect a namespace with a LimitRange and a ResourceQuota
    points: 25
    is_stateful: true
    description: |
      The namespace `team-a` is shared by one team. In it, create:

      1. a ResourceQuota `compute` allowing at most `4` pods, `1` CPU of total requests (`requests.cpu`), `2` CPUs of total limits (`limits.cpu`) and `1Gi` of total memory requests (`requests.memory`)
      2. a LimitRange `defaults` that gives every container without its own settings a default request of CPU `100m` and memory `128Mi` and a default limit of CPU `500m` and memory `256Mi`
      3. a pod `plain` (image `nginx:1.27`) that sets **no** resources in its manifest

      Create the quota first and try the pod before the LimitRange exists to see what the quota does to a pod without requests.
    verification_script: |
      q() { kubectl -n team-a get resourcequota compute -o jsonpath="$1" 2>/dev/null; }
      [ "$(q '{.spec.hard.pods}/{.spec.hard.requests\.cpu}/{.spec.hard.limits\.cpu}/{.spec.hard.requests\.memory}')" = "4/1/2/1Gi" ] || { echo "ResourceQuota compute must allow pods=4, requests.cpu=1, limits.cpu=2, requests.memory=1Gi"; exit 1; }
      l() { kubectl -n team-a get limitrange defaults -o jsonpath="$1" 2>/dev/null; }
      [ "$(l '{.spec.limits[0].type}/{.spec.limits[0].default.cpu}/{.spec.limits[0].default.memory}/{.spec.limits[0].defaultRequest.cpu}/{.spec.limits[0].defaultRequest.memory}')" = "Container/500m/256Mi/100m/128Mi" ] || { echo "LimitRange defaults must be type Container: default 500m/256Mi, defaultRequest 100m/128Mi"; exit 1; }
      p() { kubectl -n team-a get pod plain -o jsonpath="$1" 2>/dev/null; }
      [ -n "$(p '{.metadata.name}')" ] || { echo "pod plain not found in team-a"; exit 1; }
      [ "$(p '{.spec.containers[0].resources.requests.cpu}/{.spec.containers[0].resources.limits.memory}')" = "100m/256Mi" ] || { echo "pod plain did not receive the LimitRange defaults (was the LimitRange created before the pod?)"; exit 1; }
      case "$(p '{.metadata.annotations.kubernetes\.io/limit-ranger}')" in *LimitRanger*) ;; *) echo "pod plain was not defaulted by the LimitRanger plugin: do not set resources by hand"; exit 1;; esac
      [ "$(q '{.status.used.pods}')" -ge 1 ] 2>/dev/null || { echo "the quota does not count any pod yet"; exit 1; }
    hint_context: |
      Hint 1: Both objects are namespaced, so put `namespace: team-a` in the metadata or pass `-n team-a`. The quota keys are `pods`, `requests.cpu`, `limits.cpu`, `requests.memory` under `spec.hard`.
      Hint 2: A LimitRange limit entry looks like `type: Container`, `default:` (the limits), `defaultRequest:` (the requests). Defaults are applied when the pod is created, so a pod that already exists is not changed.
      Hint 3: If `plain` already exists without defaults, run `kubectl -n team-a delete pod plain` and apply it again after the LimitRange exists. `kubectl -n team-a describe resourcequota compute` shows what is used.
    explanation_context: |
      A ResourceQuota limits the total a namespace may use and an API request that would exceed it is refused. When a quota covers CPU or memory, every pod must state requests and limits for them or it is rejected with "must specify". A LimitRange fills that gap: at admission it adds default requests and limits to containers that set none (and can also set minimum and maximum per container). The LimitRanger plugin records what it did in the pod annotation `kubernetes.io/limit-ranger`, which is how you can tell a defaulted pod from one that was written with values. Defaults only apply to pods created after the LimitRange exists.
    solution_script: |
      kubectl -n team-a delete pod plain --ignore-not-found --wait=false >/dev/null
      kubectl apply -n team-a -f - <<'EOF'
      apiVersion: v1
      kind: ResourceQuota
      metadata: {name: compute}
      spec:
        hard:
          pods: "4"
          requests.cpu: "1"
          limits.cpu: "2"
          requests.memory: 1Gi
      ---
      apiVersion: v1
      kind: LimitRange
      metadata: {name: defaults}
      spec:
        limits:
        - type: Container
          default: {cpu: 500m, memory: 256Mi}
          defaultRequest: {cpu: 100m, memory: 128Mi}
      EOF
      sleep 1
      kubectl -n team-a run plain --image=nginx:1.27 --restart=Never
  - id_key: probes
    title: Add readiness, liveness and startup probes to a slow app
    points: 25
    is_stateful: true
    description: |
      The app `shop` takes up to 50 seconds to start, then answers `GET /ready` (true when it can take traffic) and `GET /healthz` (true while it is not stuck) on port `8080`.

      Create the Deployment `shop` in the namespace `default` with `2` replicas and one container (image `nginx:1.27`, container port `8080`) and give it three probes:

      - a `startupProbe` on `/healthz` that allows the app **at least 60 seconds** to start (period times failure threshold)
      - a `livenessProbe` on `/healthz` with a `failureThreshold` of at least `3`
      - a `readinessProbe` on `/ready` with a `periodSeconds` of at most `10`

      All three are HTTP GET probes on port `8080`. Do not use a long `initialDelaySeconds` to cover the slow start.
    verification_script: |
      d() { kubectl get deployment shop -o jsonpath="$1" 2>/dev/null; }
      [ "$(d '{.spec.replicas}')" = 2 ] || { echo "deployment shop with 2 replicas not found"; exit 1; }
      c='{.spec.template.spec.containers[0]'
      [ "$(d "$c.ports[0].containerPort}")" = 8080 ] || { echo "container port 8080 is not declared"; exit 1; }
      [ "$(d "$c.startupProbe.httpGet.path}:$c.startupProbe.httpGet.port}")" = "/healthz:8080" ] || { echo "startupProbe must be an HTTP GET on /healthz port 8080"; exit 1; }
      sp=$(d "$c.startupProbe.periodSeconds}"); sf=$(d "$c.startupProbe.failureThreshold}")
      [ "$(( ${sp:-10} * ${sf:-3} ))" -ge 60 ] || { echo "startup budget is $(( ${sp:-10} * ${sf:-3} ))s (period x failureThreshold), it must be at least 60s"; exit 1; }
      [ "$(d "$c.livenessProbe.httpGet.path}:$c.livenessProbe.httpGet.port}")" = "/healthz:8080" ] || { echo "livenessProbe must be an HTTP GET on /healthz port 8080"; exit 1; }
      lf=$(d "$c.livenessProbe.failureThreshold}"); [ "${lf:-3}" -ge 3 ] || { echo "livenessProbe failureThreshold must be at least 3"; exit 1; }
      [ "$(d "$c.readinessProbe.httpGet.path}:$c.readinessProbe.httpGet.port}")" = "/ready:8080" ] || { echo "readinessProbe must be an HTTP GET on /ready port 8080"; exit 1; }
      rp=$(d "$c.readinessProbe.periodSeconds}"); [ "${rp:-10}" -le 10 ] || { echo "readinessProbe periodSeconds must be at most 10"; exit 1; }
      li=$(d "$c.livenessProbe.initialDelaySeconds}"); [ "${li:-0}" -le 10 ] || { echo "do not cover the slow start with initialDelaySeconds: that is what the startupProbe is for"; exit 1; }
      [ "$(kubectl get pods -l app=shop --no-headers 2>/dev/null | grep -c ' Running ')" -ge 2 ] || { echo "the shop pods are not running yet (label them app=shop)"; exit 1; }
    hint_context: |
      Hint 1: The probes sit under the container, next to `image`. A probe has `httpGet: {path: ..., port: 8080}` plus timing fields `periodSeconds`, `failureThreshold`, `initialDelaySeconds`.
      Hint 2: The startup budget is `periodSeconds * failureThreshold`: `periodSeconds: 5` with `failureThreshold: 12` gives 60 seconds. The other probes do not start until the startup probe has succeeded.
      Hint 3: Remember `selector.matchLabels` and the pod template labels must both be `app: shop`. Use `kubectl apply -f shop.yaml`, then `kubectl get deploy shop -o yaml | grep -A8 Probe`.
    explanation_context: |
      The three probes answer different questions. The startup probe says "has the app finished starting?" and holds off the other two until it succeeds, so a slow starter gets a generous budget without a long delay that would also slow down detection later. The liveness probe says "is it stuck?" and a failure makes the kubelet restart the container, so it must not check dependencies that a restart cannot repair. The readiness probe says "can it take traffic right now?" and a failure removes the pod from the Service endpoints without restarting it. Using one path for both liveness and readiness is a common mistake: a short database hiccup then restarts every pod at the same time. This sandbox stores the probes but never runs them; on a real cluster the same manifest is what the kubelet executes.
    solution_script: |
      kubectl apply -f - <<'EOF'
      apiVersion: apps/v1
      kind: Deployment
      metadata: {name: shop}
      spec:
        replicas: 2
        selector: {matchLabels: {app: shop}}
        template:
          metadata: {labels: {app: shop}}
          spec:
            containers:
            - name: shop
              image: nginx:1.27
              ports: [{containerPort: 8080}]
              startupProbe:
                httpGet: {path: /healthz, port: 8080}
                periodSeconds: 5
                failureThreshold: 12
              livenessProbe:
                httpGet: {path: /healthz, port: 8080}
                periodSeconds: 10
                failureThreshold: 3
              readinessProbe:
                httpGet: {path: /ready, port: 8080}
                periodSeconds: 5
      EOF
      kubectl rollout status deployment/shop --timeout=60s >/dev/null 2>&1 || sleep 5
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
