---
kind: lesson
id_key: 100-days/day-45/lesson
course: 100-days-of-devops
section: day-45-troubleshooting
section_title: "Day 45: Troubleshooting"
section_position: 53
title: "Day 45: Reading cluster state to find and fix broken workloads"
position: 0
estimated_minutes: 55
source:
  - original
lab:
  lab_type: terminal
  environment: mindforge/lab-k8s:1.31
  max_duration: 55
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    kubectl cluster-info >/dev/null 2>&1 || { echo "cluster not ready"; exit 1; }
    # Seed the broken environment once; the state is the cluster, so a second run must not undo repairs.
    if ! kubectl get namespace d45 >/dev/null 2>&1; then
      kubectl create namespace d45 >/dev/null
      kubectl create namespace d45-batch >/dev/null
      kubectl create namespace d45-secure >/dev/null
      kubectl label namespace d45-secure pod-security.kubernetes.io/enforce=restricted >/dev/null
      kubectl apply -f - >/dev/null <<'EOF'
    apiVersion: apps/v1
    kind: Deployment
    metadata: {name: report, namespace: d45}
    spec:
      replicas: 2
      selector: {matchLabels: {app: report}}
      template:
        metadata: {labels: {app: report}}
        spec:
          nodeSelector: {disk: nvme}
          containers:
          - {name: report, image: "busybox:1.36", command: ["sleep", "3600"]}
    ---
    apiVersion: apps/v1
    kind: Deployment
    metadata: {name: worker, namespace: d45}
    spec:
      replicas: 2
      selector: {matchLabels: {app: worker}}
      template:
        metadata: {labels: {app: worker}}
        spec:
          containers:
          - name: worker
            image: busybox:1.36
            command: ["sleep", "3600"]
            resources:
              requests: {cpu: "64", memory: 1Gi}
    ---
    apiVersion: apps/v1
    kind: Deployment
    metadata: {name: web, namespace: d45}
    spec:
      replicas: 2
      selector: {matchLabels: {app: web}}
      template:
        metadata: {labels: {app: web}}
        spec:
          containers:
          - {name: web, image: "nginx:1.27"}
    ---
    apiVersion: v1
    kind: Service
    metadata: {name: web, namespace: d45}
    spec:
      selector: {app: webb}
      ports:
      - {port: 80}
    ---
    apiVersion: v1
    kind: PersistentVolumeClaim
    metadata: {name: data, namespace: d45}
    spec:
      accessModes: [ReadWriteOnce]
      storageClassName: manual
      resources: {requests: {storage: 5Gi}}
    ---
    apiVersion: v1
    kind: ResourceQuota
    metadata: {name: pods-quota, namespace: d45-batch}
    spec:
      hard: {pods: "2"}
    ---
    apiVersion: apps/v1
    kind: Deployment
    metadata: {name: batch, namespace: d45-batch}
    spec:
      replicas: 4
      selector: {matchLabels: {app: batch}}
      template:
        metadata: {labels: {app: batch}}
        spec:
          containers:
          - {name: batch, image: "busybox:1.36", command: ["sleep", "3600"]}
    ---
    apiVersion: apps/v1
    kind: Deployment
    metadata: {name: secure, namespace: d45-secure}
    spec:
      replicas: 2
      selector: {matchLabels: {app: secure}}
      template:
        metadata: {labels: {app: secure}}
        spec:
          containers:
          - {name: secure, image: "nginx:1.27"}
    EOF
    fi
  tasks:
  - id_key: pending-pods
    title: Find out why two Deployments never start
    points: 25
    is_stateful: true
    description: |
      In namespace `d45` the Deployments `report` and `worker` each want 2 replicas, but their pods are stuck. Find the reason for each with `kubectl get pods`, `kubectl describe pod` and the events, and fix both:

      - `report`: the scheduler has no node that satisfies the pod
      - `worker`: the pod asks for more than any node has

      Keep both Deployments and both replica counts. `worker` must keep a CPU request (a sensible one, 4 cores or less). Both must end with 2 Running pods.
    verification_script: |
      ns=d45
      run() { kubectl get pods -n $ns -l app=$1 -o go-template='{{range .items}}{{if not .metadata.deletionTimestamp}}{{.status.phase}}{{"\n"}}{{end}}{{end}}' | grep -c '^Running$'; }
      for a in report worker; do
        [ "$(kubectl get deploy $a -n $ns -o jsonpath='{.spec.replicas}' 2>/dev/null)" = 2 ] || { echo "deployment $a must exist with 2 replicas"; exit 1; }
        [ "$(run $a)" = 2 ] || { echo "$a: expected 2 Running pods, found $(run $a)"; exit 1; }
      done
      cpu=$(kubectl get deploy worker -n $ns -o jsonpath='{.spec.template.spec.containers[0].resources.requests.cpu}')
      [ -n "$cpu" ] || { echo "worker must keep a CPU request"; exit 1; }
      echo "$cpu" | awk '{v=$0; if (v ~ /m$/) {sub(/m$/,"",v); v=v/1000} exit !(v>0 && v<=4)}' || { echo "worker CPU request $cpu is not between 0 and 4 cores"; exit 1; }
    hint_context: |
      Hint 1: `kubectl get pods -n d45` shows Pending pods. `kubectl describe pod POD -n d45` ends with an Events section: the scheduler writes why no node fits ("0/4 nodes are available: ...").
      Hint 2: One message names a node selector that no node matches (look at `kubectl get nodes --show-labels`), the other says Insufficient cpu. `kubectl get nodes -o custom-columns=NAME:.metadata.name,CPU:.status.allocatable.cpu` shows what a node offers.
      Hint 3: Remove the selector (`kubectl patch deploy report -n d45 -p '{"spec":{"template":{"spec":{"nodeSelector":null}}}}'`) and lower the request (`kubectl set resources deploy worker -n d45 --requests=cpu=500m,memory=256Mi`).
    explanation_context: |
      A Pending pod is a scheduling question and the answer is in the events: the scheduler lists, per rule, how many nodes it rejected and why. Two common causes are a selector or affinity nobody satisfies and a request larger than any node's allocatable capacity; the fix goes in the pod template (a Deployment recreates its pods), not in the pod. Requests are a promise used for placement, so inflated requests waste capacity and impossible ones never start. Note the kwok nodes here never pull images, so image errors do not show up in this sandbox; on a real cluster `ErrImagePull` and `CrashLoopBackOff` are the other big families.
    solution_script: |
      kubectl patch deploy report -n d45 -p '{"spec":{"template":{"spec":{"nodeSelector":null}}}}'
      kubectl set resources deploy worker -n d45 --requests=cpu=500m,memory=256Mi
      kubectl scale deploy report worker -n d45 --replicas=2
  - id_key: wiring
    title: Fix a service with no endpoints and a claim that stays Pending
    points: 25
    is_stateful: true
    description: |
      In namespace `d45`:

      - The Service `web` has no endpoints: nothing reaches the two `web` pods. Find out why and fix the **Service**.
      - The PersistentVolumeClaim `data` (5Gi, StorageClass `manual`) is Pending. This sandbox has no storage provisioner, so a volume must exist for it. Create a PersistentVolume named `data-pv` (5Gi, `ReadWriteOnce`, StorageClass `manual`, a `hostPath` of `/tmp/data-pv`) so that the claim binds. Do not recreate the claim.
    verification_script: |
      ns=d45
      sel=$(kubectl get svc web -n $ns -o jsonpath='{.spec.selector.app}' 2>/dev/null)
      [ "$sel" = web ] || { echo "service web selects app=$sel, which no pod has"; exit 1; }
      n=$(kubectl get endpoints web -n $ns -o jsonpath='{.subsets[*].addresses[*].ip}' 2>/dev/null | wc -w)
      [ "$n" = 2 ] || { echo "service web should have 2 endpoints, has $n"; exit 1; }
      p=$(kubectl get pvc data -n $ns -o jsonpath='{.status.phase} {.spec.resources.requests.storage} {.spec.storageClassName}' 2>/dev/null)
      [ "$p" = "Bound 5Gi manual" ] || { echo "pvc data must be Bound (5Gi, class manual), found: $p"; exit 1; }
    hint_context: |
      Hint 1: `kubectl get endpoints web -n d45` is empty. A Service finds pods by label: compare `kubectl get svc web -n d45 -o yaml` (selector) with `kubectl get pods -n d45 --show-labels`.
      Hint 2: For the claim, `kubectl describe pvc data -n d45` says no persistent volume matches. A static PV binds when its class, size and access mode satisfy the claim.
      Hint 3: `kubectl patch svc web -n d45 -p '{"spec":{"selector":{"app":"web"}}}'`. PV: `apiVersion: v1`, `kind: PersistentVolume`, `spec: {capacity: {storage: 5Gi}, accessModes: [ReadWriteOnce], storageClassName: manual, hostPath: {path: /tmp/data-pv}}`.
    explanation_context: |
      Services and pods are connected only by labels, so a typo in a selector gives a perfectly healthy Service with zero endpoints; `kubectl get endpoints` is the first thing to check when traffic does not arrive. Storage has the same shape: a claim states what it needs, and the control plane binds a volume that satisfies it (class, capacity at least the request, access mode). Cloud clusters create volumes on demand through a StorageClass provisioner; without one, an administrator creates the volumes first. A claim is bound to one volume for its life, so deleting and recreating it is rarely the right fix.
    solution_script: |
      kubectl patch svc web -n d45 -p '{"spec":{"selector":{"app":"web"}}}'
      kubectl apply -f - <<'EOF'
      apiVersion: v1
      kind: PersistentVolume
      metadata: {name: data-pv}
      spec:
        capacity: {storage: 5Gi}
        accessModes: [ReadWriteOnce]
        storageClassName: manual
        hostPath: {path: /tmp/data-pv}
      EOF
  - id_key: quota
    title: Make the batch pods fit the quota, keeping the quota
    points: 25
    is_stateful: true
    description: |
      The Deployment `batch` in namespace `d45-batch` wants 4 pods but only 2 exist. Find out why (look at the Deployment's ReplicaSet events and the namespace's quota).

      The team agreed 6 pods is a fair limit for this namespace. Set the quota `pods-quota` to allow 6 pods. Do not delete it. All 4 pods must end up Running.
    verification_script: |
      ns=d45-batch
      h=$(kubectl get quota pods-quota -n $ns -o jsonpath='{.spec.hard.pods}' 2>/dev/null) || { echo "ResourceQuota pods-quota must still exist in d45-batch"; exit 1; }
      [ "$h" = 6 ] || { echo "pods-quota must allow 6 pods, it allows: $h"; exit 1; }
      r=$(kubectl get pods -n $ns -l app=batch -o go-template='{{range .items}}{{if not .metadata.deletionTimestamp}}{{.status.phase}}{{"\n"}}{{end}}{{end}}' | grep -c '^Running$')
      [ "$r" = 4 ] || { echo "expected 4 Running batch pods, found $r"; exit 1; }
    hint_context: |
      Hint 1: `kubectl describe deploy batch -n d45-batch` and `kubectl get rs -n d45-batch` show the ReplicaSet could not create pods. `kubectl describe rs` has the event "exceeded quota".
      Hint 2: `kubectl describe quota -n d45-batch` lists Used and Hard for each resource.
      Hint 3: `kubectl patch quota pods-quota -n d45-batch --type merge -p '{"spec":{"hard":{"pods":"6"}}}'` (or re-apply a manifest). The ReplicaSet retries by itself.
    explanation_context: |
      A ResourceQuota caps what a namespace may consume (pods, CPU, memory, objects). When a Deployment hits it, nothing crashes: the ReplicaSet is simply refused new pods, and the only trace is a `FailedCreate` event and a `ReplicaFailure` condition, so `kubectl get pods` alone looks fine, just short. Fix the limit through the proper channel (quotas are how a platform team budgets shared clusters) rather than deleting it, and raise it to a value somebody approved rather than to "huge". The controllers retry on their own, so no restart is needed.
    solution_script: |
      kubectl apply -f - <<'EOF'
      apiVersion: v1
      kind: ResourceQuota
      metadata: {name: pods-quota, namespace: d45-batch}
      spec:
        hard: {pods: "6"}
      EOF
  - id_key: admission
    title: Make the pods acceptable to Pod Security
    points: 25
    is_stateful: true
    description: |
      The Deployment `secure` in namespace `d45-secure` has 2 replicas but no pods. The namespace enforces the `restricted` Pod Security Standard. Find the rejection reason in the ReplicaSet events.

      Fix the **Deployment** so the pods are admitted (run as non-root with a user id, `seccompProfile: RuntimeDefault`, no privilege escalation, drop all capabilities). Do not weaken or remove the namespace label.
    verification_script: |
      ns=d45-secure
      l=$(kubectl get namespace $ns -o jsonpath='{.metadata.labels.pod-security\.kubernetes\.io/enforce}' 2>/dev/null)
      [ "$l" = restricted ] || { echo "the namespace must still enforce the restricted standard, it enforces: '$l'"; exit 1; }
      r=$(kubectl get pods -n $ns -l app=secure -o go-template='{{range .items}}{{if not .metadata.deletionTimestamp}}{{.status.phase}}{{"\n"}}{{end}}{{end}}' | grep -c '^Running$')
      [ "$r" = 2 ] || { echo "expected 2 Running secure pods, found $r"; exit 1; }
      u=$(kubectl get pods -n $ns -l app=secure -o jsonpath='{.items[0].spec.securityContext.runAsNonRoot} {.items[0].spec.securityContext.seccompProfile.type}')
      [ "$u" = "true RuntimeDefault" ] || { echo "pods must run as non-root with the RuntimeDefault seccomp profile, found: $u"; exit 1; }
    hint_context: |
      Hint 1: `kubectl describe rs -n d45-secure` shows `FailedCreate` with "violates PodSecurity restricted:latest" and the list of fields to change.
      Hint 2: The pod needs `securityContext: {runAsNonRoot: true, runAsUser: 101, seccompProfile: {type: RuntimeDefault}}` and the container needs `securityContext: {allowPrivilegeEscalation: false, capabilities: {drop: [ALL]}}`.
      Hint 3: `kubectl patch deploy secure -n d45-secure -p '{"spec":{"template":{"spec":{"securityContext":{"runAsNonRoot":true,"runAsUser":101,"seccompProfile":{"type":"RuntimeDefault"}},"containers":[{"name":"secure","securityContext":{"allowPrivilegeEscalation":false,"capabilities":{"drop":["ALL"]}}}]}}}}'`
    explanation_context: |
      Pod Security Admission checks every pod against the namespace's level at creation time: `privileged`, `baseline` or `restricted`, in `enforce`, `audit` or `warn` mode. A Deployment itself is accepted, but its pods are rejected, so the symptom is again zero pods and a `FailedCreate` event whose message lists exactly what to change. The right fix makes the workload comply (non-root, no escalation, dropped capabilities, a seccomp profile) rather than relabelling the namespace to `privileged`, which would turn the control off for everyone in it. Image choice matters too: an image that insists on root or on a privileged port needs an unprivileged variant.
    solution_script: |
      kubectl label namespace d45-secure pod-security.kubernetes.io/enforce=restricted --overwrite
      kubectl patch deploy secure -n d45-secure -p '{"spec":{"template":{"spec":{"securityContext":{"runAsNonRoot":true,"runAsUser":101,"seccompProfile":{"type":"RuntimeDefault"}},"containers":[{"name":"secure","securityContext":{"allowPrivilegeEscalation":false,"capabilities":{"drop":["ALL"]}}}]}}}}'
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
