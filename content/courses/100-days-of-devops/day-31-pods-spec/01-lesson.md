---
kind: lesson
id_key: 100-days/day-31/lesson
course: 100-days-of-devops
section: day-31-pods-spec
section_title: "Day 31: Pods and containers"
section_position: 37
title: "Day 31: The pod spec, resource requests and multi-container pods"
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
    mkdir -p /home/labuser/work/day-31
  tasks:
  - id_key: pod-spec
    title: Write a pod with labels, a port and an environment variable
    points: 25
    is_stateful: true
    description: |
      Create a pod named `web` in the `default` namespace:

      - one container with the image `nginx:1.27`
      - labels `app=web` and `tier=frontend`
      - container port `80`
      - the environment variable `APP_ENV` set to `dev`

      Write the manifest in `/home/labuser/work/day-31/web.yaml` and apply it, or generate it with `kubectl run ... --dry-run=client -o yaml`.
    verification_script: |
      #!/bin/bash
      out=$(kubectl get pod web -o jsonpath='{.status.phase}|{.spec.containers[0].image}|{.metadata.labels.app}|{.metadata.labels.tier}|{.spec.containers[0].ports[0].containerPort}|{.spec.containers[0].env[?(@.name=="APP_ENV")].value}' 2>/dev/null) || { echo "pod web not found"; exit 1; }
      test "$out" = "Running|nginx:1.27|web|frontend|80|dev" || { echo "pod web does not match the description (phase|image|app|tier|port|APP_ENV = $out)"; exit 1; }
    hint_context: |
      Hint 1: `kubectl run web --image=nginx:1.27 --dry-run=client -o yaml` prints a manifest you can edit.
      Hint 2: Labels go under `metadata.labels`; ports and env go under the container: `ports: [{containerPort: 80}]` and `env: [{name: APP_ENV, value: dev}]`.
      Hint 3: `kubectl run web --image=nginx:1.27 --labels=app=web,tier=frontend --port=80 --env=APP_ENV=dev`.
    explanation_context: |
      A pod is the smallest thing Kubernetes schedules: one or more containers that share a network namespace and volumes. The manifest has four top-level fields (`apiVersion`, `kind`, `metadata`, `spec`). Labels are free-form key/value pairs on the metadata that selectors use later (services, deployments); `containerPort` is documentation for humans and tools, it does not open or close anything. The check reads the pod from the API server, so it passes only when the object really exists with those values.
    solution_script: |
      kubectl delete pod web --ignore-not-found --now >/dev/null
      kubectl run web --image=nginx:1.27 --labels=app=web,tier=frontend --port=80 --env=APP_ENV=dev
      for i in $(seq 1 30); do [ "$(kubectl get pod web -o jsonpath='{.status.phase}')" = Running ] && break; sleep 1; done
  - id_key: qos
    title: Create a Guaranteed and a Burstable pod
    points: 25
    is_stateful: true
    description: |
      Create two pods with the image `nginx:1.27`:

      - `guard`: requests and limits both `cpu: 250m` and `memory: 128Mi`
      - `burst`: requests `cpu: 100m`, limit `cpu: 500m`, no memory settings

      Then run `kubectl get pod guard burst -o custom-columns=NAME:.metadata.name,QOS:.status.qosClass` and read the classes Kubernetes assigned.
    verification_script: |
      #!/bin/bash
      g=$(kubectl get pod guard -o jsonpath='{.status.qosClass}|{.spec.containers[0].resources.requests.cpu}|{.spec.containers[0].resources.limits.cpu}|{.spec.containers[0].resources.requests.memory}|{.spec.containers[0].resources.limits.memory}' 2>/dev/null) || { echo "pod guard not found"; exit 1; }
      test "$g" = "Guaranteed|250m|250m|128Mi|128Mi" || { echo "guard must be Guaranteed with cpu 250m and memory 128Mi as both request and limit (got $g)"; exit 1; }
      b=$(kubectl get pod burst -o jsonpath='{.status.qosClass}|{.spec.containers[0].resources.requests.cpu}|{.spec.containers[0].resources.limits.cpu}' 2>/dev/null) || { echo "pod burst not found"; exit 1; }
      test "$b" = "Burstable|100m|500m" || { echo "burst must be Burstable with request 100m and limit 500m cpu (got $b)"; exit 1; }
    hint_context: |
      Hint 1: Resources are set per container under `resources.requests` and `resources.limits`.
      Hint 2: A pod is Guaranteed only when every container has requests equal to limits for both cpu and memory.
      Hint 3: Write a manifest with `resources: {requests: {cpu: 250m, memory: 128Mi}, limits: {cpu: 250m, memory: 128Mi}}` for `guard`, and `{requests: {cpu: 100m}, limits: {cpu: 500m}}` for `burst`, then `kubectl apply -f`.
    explanation_context: |
      Requests are what the scheduler reserves on a node; limits are the ceiling the kernel enforces (cpu is throttled, memory over the limit gets the container killed). The QoS class is derived, not set: Guaranteed (requests equal limits everywhere), Burstable (some request or limit), BestEffort (none). Under node pressure the kubelet evicts BestEffort first, then Burstable pods that exceed their requests, and Guaranteed pods last. A pod without any resources is easy to schedule and first to die.
    solution_script: |
      kubectl delete pod guard burst --ignore-not-found --now >/dev/null
      kubectl apply -f - <<'YAML'
      apiVersion: v1
      kind: Pod
      metadata: {name: guard}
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
      metadata: {name: burst}
      spec:
        containers:
        - name: app
          image: nginx:1.27
          resources:
            requests: {cpu: 100m}
            limits: {cpu: 500m}
      YAML
  - id_key: multi-container
    title: Build a pod with an init container and a shared volume
    points: 25
    is_stateful: true
    description: |
      Create a pod named `shared` with:

      - an init container `prep` (image `busybox:1.36`) that runs `sh -c "echo ready > /work/ready"`
      - two regular containers: `app` (`nginx:1.27`) and `logger` (`busybox:1.36`, command `sleep 3600`)
      - one `emptyDir` volume named `workdir`, mounted at `/work` in all three containers
    verification_script: |
      #!/bin/bash
      p=$(kubectl get pod shared -o jsonpath='{.spec.initContainers[*].name}|{.spec.containers[*].name}|{.spec.volumes[*].name}|{.spec.volumes[0].emptyDir}' 2>/dev/null) || { echo "pod shared not found"; exit 1; }
      case "$p" in "prep|app logger|workdir|{}"|"prep|logger app|workdir|{}") ;; *) echo "names or volume wrong (init|containers|volumes|emptyDir = $p)"; exit 1;; esac
      m=$(kubectl get pod shared -o jsonpath='{range .spec.initContainers[*]}{.image}:{.volumeMounts[*].name}:{.volumeMounts[*].mountPath} {end}{range .spec.containers[*]}{.name}={.image}:{.volumeMounts[*].name}:{.volumeMounts[*].mountPath} {end}')
      for want in "busybox:1.36:workdir:/work" "app=nginx:1.27:workdir:/work" "logger=busybox:1.36:workdir:/work"; do
        case " $m" in *"$want"*) ;; *) echo "every container needs the right image and workdir mounted at /work (got: $m)"; exit 1;; esac
      done
      c=$(kubectl get pod shared -o jsonpath='{.spec.initContainers[0].command[*]} {.spec.initContainers[0].args[*]}')
      case "$c" in *"echo ready > /work/ready"*) ;; *) echo "the init container must run: echo ready > /work/ready (got: $c)"; exit 1;; esac
    hint_context: |
      Hint 1: Init containers live under `spec.initContainers`, with the same fields as `containers`. They run one after another, to completion, before the main containers start.
      Hint 2: Declare the volume once under `spec.volumes` (`- name: workdir` / `emptyDir: {}`) and add `volumeMounts` to every container that needs it.
      Hint 3: The init command is `command: ["sh", "-c", "echo ready > /work/ready"]`.
    explanation_context: |
      Containers in one pod share the network (they reach each other on `localhost`) and any volumes you mount. Init containers run first, in order, and must succeed for the pod to start: a good place to wait for a dependency or prepare files. A sidecar such as a log shipper shares the main container's volume. An `emptyDir` lives as long as the pod and is deleted with it, so it is scratch space, not storage. The check reads the stored spec, since this lab's nodes do not run real container processes.
    solution_script: |
      kubectl delete pod shared --ignore-not-found --now >/dev/null
      kubectl apply -f - <<'YAML'
      apiVersion: v1
      kind: Pod
      metadata: {name: shared}
      spec:
        volumes:
        - name: workdir
          emptyDir: {}
        initContainers:
        - name: prep
          image: busybox:1.36
          command: ["sh", "-c", "echo ready > /work/ready"]
          volumeMounts: [{name: workdir, mountPath: /work}]
        containers:
        - name: app
          image: nginx:1.27
          volumeMounts: [{name: workdir, mountPath: /work}]
        - name: logger
          image: busybox:1.36
          command: ["sleep", "3600"]
          volumeMounts: [{name: workdir, mountPath: /work}]
      YAML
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
