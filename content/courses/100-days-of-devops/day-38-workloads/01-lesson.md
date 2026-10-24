---
kind: lesson
id_key: 100-days/day-38/lesson
course: 100-days-of-devops
section: day-38-workloads
section_title: "Day 38: StatefulSets, DaemonSets and Jobs"
section_position: 45
title: "Day 38: StatefulSets, Jobs, CronJobs and DaemonSets"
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
    D=/home/labuser/work/day-38
    for i in $(seq 1 60); do kubectl cluster-info >/dev/null 2>&1 && break; sleep 1; done
    kubectl cluster-info >/dev/null 2>&1 || { echo "cluster not ready"; exit 1; }
    mkdir -p "$D"
    for ns in stateful batch ops; do kubectl create namespace $ns --dry-run=client -o yaml | kubectl apply -f - >/dev/null; done
    # Pre-created disks (no provisioner here) and a second, tainted node.
    for i in 0 1 2; do
      kubectl apply -f - >/dev/null <<EOF
    apiVersion: v1
    kind: PersistentVolume
    metadata: {name: ss-pv-$i}
    spec:
      capacity: {storage: 1Gi}
      accessModes: [ReadWriteOnce]
      storageClassName: manual
      hostPath: {path: /data/ss-$i}
    EOF
    done
    kubectl apply -f - >/dev/null <<'EOF'
    apiVersion: v1
    kind: Node
    metadata:
      name: node-gpu
      labels: {kubernetes.io/hostname: node-gpu, kubernetes.io/os: linux, accelerator: nvidia}
      annotations: {kwok.x-k8s.io/node: fake}
    spec:
      taints: [{key: dedicated, value: gpu, effect: NoSchedule}]
    status:
      allocatable: {cpu: "8", memory: 32Gi, pods: "110"}
      capacity: {cpu: "8", memory: 32Gi, pods: "110"}
    EOF
    if [ ! -e "$D/.seeded" ]; then
      cat > "$D/README.txt" <<'EOF'
    Day 38: namespaces stateful, batch and ops. Three disks (class "manual") wait for the StatefulSet.
    A second node "node-gpu" carries the taint dedicated=gpu:NoSchedule. Pods are simulated: they start and jobs complete, but nothing runs inside them.
    EOF
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: statefulset
    title: Run a three-member database as a StatefulSet
    points: 25
    is_stateful: true
    description: |
      In the namespace `stateful`, create:

      - a headless Service `db` (no cluster IP) for port `5432`, selecting pods with the label `app=db`
      - a StatefulSet `db` with `3` replicas, `serviceName: db`, one container (image `postgres:16`, label `app=db`) that mounts a volume called `data` at `/var/lib/postgresql/data`
      - a `volumeClaimTemplates` entry `data` requesting `1Gi` `ReadWriteOnce` from the storage class `manual` (three disks already exist for it)

      The members must be called `db-0`, `db-1` and `db-2`, each with its own bound claim.
    verification_script: |
      n() { kubectl -n stateful "$@" 2>/dev/null; }
      [ "$(n get service db -o jsonpath='{.spec.clusterIP}')" = None ] || { echo "Service db must be headless (clusterIP: None)"; exit 1; }
      [ "$(n get service db -o jsonpath='{.spec.selector.app}/{.spec.ports[0].port}')" = "db/5432" ] || { echo "Service db must select app=db and expose 5432"; exit 1; }
      s() { n get statefulset db -o jsonpath="$1"; }
      [ "$(s '{.spec.replicas}/{.spec.serviceName}')" = "3/db" ] || { echo "StatefulSet db needs 3 replicas and serviceName db"; exit 1; }
      [ "$(s '{.spec.volumeClaimTemplates[0].metadata.name}/{.spec.volumeClaimTemplates[0].spec.storageClassName}/{.spec.volumeClaimTemplates[0].spec.resources.requests.storage}')" = "data/manual/1Gi" ] || { echo "volumeClaimTemplates must define claim data: 1Gi from class manual"; exit 1; }
      [ "$(s '{.spec.template.spec.containers[0].volumeMounts[0].name}:{.spec.template.spec.containers[0].volumeMounts[0].mountPath}')" = "data:/var/lib/postgresql/data" ] || { echo "the container must mount volume data at /var/lib/postgresql/data"; exit 1; }
      [ "$(n get pods -o jsonpath='{range .items[*]}{.metadata.name}:{.status.phase} {end}')" = "db-0:Running db-1:Running db-2:Running " ] || { echo "pods db-0, db-1 and db-2 must all be Running"; exit 1; }
      [ "$(n get pvc -o jsonpath='{range .items[*]}{.metadata.name}:{.status.phase} {end}')" = "data-db-0:Bound data-db-1:Bound data-db-2:Bound " ] || { echo "claims data-db-0..2 must all be Bound"; exit 1; }
    hint_context: |
      Hint 1: A StatefulSet needs a governing Service named in `serviceName`; for stable DNS names it is headless: `clusterIP: None`. The pod names are `<set>-<ordinal>`, you do not choose them.
      Hint 2: Do not declare the claims yourself: put a `volumeClaimTemplates` list at the StatefulSet's `spec` level (next to `template`). Kubernetes creates `data-db-0`, `data-db-1`, `data-db-2` from it, and the `manual` PVs already exist.
      Hint 3: Pods are created one at a time, `db-0` first, and each waits for the one before it to be Ready. `kubectl -n stateful get pods,pvc -w` shows it.
    explanation_context: |
      A Deployment treats its pods as interchangeable. A StatefulSet gives each pod an identity that survives restarts: a stable name (`db-0`), a stable DNS name through the headless Service (`db-0.db.stateful.svc`), and its own volume created from the claim template. If `db-1` is deleted, the replacement is again `db-1` and mounts the same claim, so the data follows the identity. Pods start in order and stop in reverse order, which matters for clustered databases that elect a primary. Deleting the StatefulSet does not delete the claims, deliberately, so data is not lost by accident.
    solution_script: |
      [ "$(kubectl -n stateful get service db -o jsonpath='{.spec.clusterIP}' 2>/dev/null)" = None ] || kubectl -n stateful delete service db --ignore-not-found >/dev/null
      kubectl -n stateful delete deployment db --ignore-not-found >/dev/null
      kubectl apply -n stateful -f - <<'EOF'
      apiVersion: v1
      kind: Service
      metadata: {name: db}
      spec:
        clusterIP: None
        selector: {app: db}
        ports: [{port: 5432}]
      ---
      apiVersion: apps/v1
      kind: StatefulSet
      metadata: {name: db}
      spec:
        serviceName: db
        replicas: 3
        selector: {matchLabels: {app: db}}
        template:
          metadata: {labels: {app: db}}
          spec:
            containers:
            - name: db
              image: postgres:16
              volumeMounts: [{name: data, mountPath: /var/lib/postgresql/data}]
        volumeClaimTemplates:
        - metadata: {name: data}
          spec:
            accessModes: [ReadWriteOnce]
            storageClassName: manual
            resources: {requests: {storage: 1Gi}}
      EOF
      for i in $(seq 1 30); do [ "$(kubectl -n stateful get pods --no-headers 2>/dev/null | grep -c ' Running ')" = 3 ] && break; sleep 1; done
  - id_key: job-cronjob
    title: Run a parallel Job and schedule a CronJob
    points: 25
    is_stateful: true
    description: |
      In the namespace `batch`:

      1. create the Job `import` (image `busybox:1.36`, command `echo import`, `restartPolicy: Never`) that must finish `6` pods in total, run `3` at a time, retry a failed pod at most `2` times (`backoffLimit`) and delete itself `300` seconds after it finishes (`ttlSecondsAfterFinished`). Let it complete
      2. create the CronJob `nightly-report` (same image, command `echo report`) that runs at 02:30 every day (`30 2 * * *`), never lets two runs overlap (`concurrencyPolicy: Forbid`), may start up to `300` seconds late (`startingDeadlineSeconds`), and keeps `2` successful and `1` failed jobs in its history
      3. start one run right now from the CronJob, with the name `report-now`, without waiting for 02:30
    verification_script: |
      j() { kubectl -n batch get job import -o jsonpath="$1" 2>/dev/null; }
      [ "$(j '{.spec.completions}/{.spec.parallelism}/{.spec.backoffLimit}/{.spec.ttlSecondsAfterFinished}/{.spec.template.spec.restartPolicy}')" = "6/3/2/300/Never" ] || { echo "Job import needs completions 6, parallelism 3, backoffLimit 2, ttlSecondsAfterFinished 300, restartPolicy Never"; exit 1; }
      [ "$(j '{.status.succeeded}')" = 6 ] || { echo "Job import has not completed 6 pods yet (succeeded: $(j '{.status.succeeded}'))"; exit 1; }
      c() { kubectl -n batch get cronjob nightly-report -o jsonpath="$1" 2>/dev/null; }
      [ "$(c '{.spec.schedule}/{.spec.concurrencyPolicy}/{.spec.startingDeadlineSeconds}/{.spec.successfulJobsHistoryLimit}/{.spec.failedJobsHistoryLimit}')" = "30 2 * * */Forbid/300/2/1" ] || { echo "CronJob nightly-report has the wrong schedule, concurrencyPolicy, startingDeadlineSeconds or history limits"; exit 1; }
      [ "$(c '{.spec.jobTemplate.spec.template.spec.containers[0].image}')" = busybox:1.36 ] || { echo "CronJob nightly-report must use image busybox:1.36"; exit 1; }
      cu=$(c '{.metadata.uid}')
      [ -n "$cu" ] && [ "$(kubectl -n batch get job report-now -o jsonpath='{.metadata.ownerReferences[0].kind}/{.metadata.ownerReferences[0].uid}' 2>/dev/null)" = "CronJob/$cu" ] || { echo "Job report-now must be created from the CronJob (kubectl create job --from=cronjob/...)"; exit 1; }
      [ "$(kubectl -n batch get job report-now -o jsonpath='{.status.succeeded}')" = 1 ] || { echo "Job report-now has not completed yet"; exit 1; }
    hint_context: |
      Hint 1: Pod count is `completions`, concurrency is `parallelism`. A Job's pod template must use `restartPolicy: Never` or `OnFailure`. `kubectl create job import --image=busybox:1.36 --dry-run=client -o yaml -- echo import` gives a starting manifest to edit.
      Hint 2: A CronJob has the schedule and policies at `spec` level and the Job inside `spec.jobTemplate.spec`. `kubectl create cronjob nightly-report --image=busybox:1.36 --schedule='30 2 * * *' -- echo report` is the quick start, then add the policies.
      Hint 3: `kubectl -n batch create job report-now --from=cronjob/nightly-report` makes a Job owned by the CronJob. Jobs of a finished run stay until the TTL passes, so look at them quickly with `kubectl -n batch get jobs`.
    explanation_context: |
      A Job runs pods to completion instead of keeping them alive: `completions` is how many must succeed, `parallelism` how many run at once, and `backoffLimit` how many failures are tolerated before the Job is marked failed. `ttlSecondsAfterFinished` cleans finished Jobs up so they do not pile up. A CronJob stamps out Jobs on a schedule written in standard cron syntax (in the controller's time zone unless `timeZone` is set). `concurrencyPolicy: Forbid` skips a run while the previous one is still going, `startingDeadlineSeconds` decides how late a missed run may still start, and the history limits keep old Jobs for debugging. Running one by hand with `--from` is the standard way to test a schedule's command without waiting.
    solution_script: |
      [ "$(kubectl -n batch get job import -o jsonpath='{.spec.completions}/{.spec.parallelism}/{.spec.backoffLimit}/{.spec.ttlSecondsAfterFinished}' 2>/dev/null)" = "6/3/2/300" ] || kubectl -n batch delete job import --ignore-not-found >/dev/null
      kubectl -n batch apply -f - <<'EOF'
      apiVersion: batch/v1
      kind: Job
      metadata: {name: import}
      spec:
        completions: 6
        parallelism: 3
        backoffLimit: 2
        ttlSecondsAfterFinished: 300
        template:
          spec:
            restartPolicy: Never
            containers: [{name: import, image: "busybox:1.36", command: [echo, import]}]
      ---
      apiVersion: batch/v1
      kind: CronJob
      metadata: {name: nightly-report}
      spec:
        schedule: "30 2 * * *"
        concurrencyPolicy: Forbid
        startingDeadlineSeconds: 300
        successfulJobsHistoryLimit: 2
        failedJobsHistoryLimit: 1
        jobTemplate:
          spec:
            template:
              spec:
                restartPolicy: Never
                containers: [{name: report, image: "busybox:1.36", command: [echo, report]}]
      EOF
      cu=$(kubectl -n batch get cronjob nightly-report -o jsonpath='{.metadata.uid}')
      [ "$(kubectl -n batch get job report-now -o jsonpath='{.metadata.ownerReferences[0].uid}' 2>/dev/null)" = "$cu" ] || { kubectl -n batch delete job report-now --ignore-not-found >/dev/null; kubectl -n batch create job report-now --from=cronjob/nightly-report >/dev/null; }
      for i in $(seq 1 30); do [ "$(kubectl -n batch get job import -o jsonpath='{.status.succeeded}')" = 6 ] && [ "$(kubectl -n batch get job report-now -o jsonpath='{.status.succeeded}')" = 1 ] && break; sleep 1; done
  - id_key: daemonset
    title: Run an agent on every node, including the tainted one
    points: 25
    is_stateful: true
    description: |
      The cluster has two nodes: `kwok-node` and `node-gpu`, which is tainted `dedicated=gpu:NoSchedule`. In the namespace `ops`, create the DaemonSet `node-agent` (image `busybox:1.36`, command `sleep 3600`, pod label `app=node-agent`) so that **one pod runs on each node**, and that it replaces pods one node at a time during updates (`rollingUpdate` with `maxUnavailable: 1`).

      Tolerate only that one taint: do not add a catch-all toleration.
    verification_script: |
      d() { kubectl -n ops get daemonset node-agent -o jsonpath="$1" 2>/dev/null; }
      [ "$(d '{.status.desiredNumberScheduled}/{.status.numberReady}')" = "2/2" ] || { echo "node-agent must run ready on 2 nodes (desired $(d '{.status.desiredNumberScheduled}'), ready $(d '{.status.numberReady}'))"; exit 1; }
      nodes=$(kubectl -n ops get pods -l app=node-agent -o jsonpath='{range .items[*]}{.spec.nodeName}{"\n"}{end}' | sort | tr '\n' ' ')
      [ "$nodes" = "kwok-node node-gpu " ] || { echo "the pods must run on kwok-node and node-gpu, one each (found: $nodes)"; exit 1; }
      [ "$(d '{.spec.template.spec.tolerations[*].key}')" = dedicated ] || { echo "tolerate exactly the key dedicated, no catch-all toleration"; exit 1; }
      [ "$(d '{.spec.template.spec.tolerations[0].operator}/{.spec.template.spec.tolerations[0].effect}')" != "Exists/" ] || { echo "the toleration must name the effect NoSchedule"; exit 1; }
      [ "$(d '{.spec.updateStrategy.type}/{.spec.updateStrategy.rollingUpdate.maxUnavailable}')" = "RollingUpdate/1" ] || { echo "updateStrategy must be RollingUpdate with maxUnavailable 1"; exit 1; }
    hint_context: |
      Hint 1: A DaemonSet has no `replicas`: it puts one pod on every node that accepts it. Check `kubectl get nodes` and `kubectl describe node node-gpu | grep Taint`, then see which node the first pods land on.
      Hint 2: A toleration lets a pod onto a tainted node: `tolerations: [{key: dedicated, operator: Equal, value: gpu, effect: NoSchedule}]` under the pod template's `spec`.
      Hint 3: `updateStrategy: {type: RollingUpdate, rollingUpdate: {maxUnavailable: 1}}` sits at the DaemonSet `spec` level. Check with `kubectl -n ops get ds node-agent -o wide`; the DESIRED column should read 2.
    explanation_context: |
      DaemonSets are for per-node infrastructure: log shippers, metrics exporters, network and storage agents. The DaemonSet controller creates one pod per eligible node and adds or removes pods as nodes join or leave. A taint repels pods that do not tolerate it, and without a toleration a DaemonSet skips tainted nodes, which for a log shipper means blind spots. Tolerate the specific taints the agent needs; a blanket `operator: Exists` would also let it onto nodes that are draining or being decommissioned. `maxUnavailable` controls how many nodes lose their agent at once during a rollout.
    solution_script: |
      kubectl apply -n ops -f - <<'EOF'
      apiVersion: apps/v1
      kind: DaemonSet
      metadata: {name: node-agent}
      spec:
        selector: {matchLabels: {app: node-agent}}
        updateStrategy:
          type: RollingUpdate
          rollingUpdate: {maxUnavailable: 1}
        template:
          metadata: {labels: {app: node-agent}}
          spec:
            tolerations:
            - {key: dedicated, operator: Equal, value: gpu, effect: NoSchedule}
            containers:
            - {name: agent, image: "busybox:1.36", command: [sleep, "3600"]}
      EOF
      for i in $(seq 1 30); do [ "$(kubectl -n ops get daemonset node-agent -o jsonpath='{.status.numberReady}')" = 2 ] && break; sleep 1; done
---

Deployments assume every pod is the same and can run anywhere. Three kinds of workload break that assumption, and each has its own controller: things that need a **stable identity and their own disk** (StatefulSet), things that **run to completion** (Job and CronJob), and things that must run **once on every node** (DaemonSet). The nodes here are simulated, so pods start and Jobs complete without running anything real, but the controllers are the real ones.

## StatefulSets: stable names and their own disks

A StatefulSet manages pods named `<name>-0`, `<name>-1`, ... . Each keeps its name, its network identity and its volume across restarts and rescheduling. A **headless Service** (`clusterIP: None`) gives every pod its own DNS name (`db-0.db.stateful.svc`) instead of one load-balanced address. Storage comes from `volumeClaimTemplates`: the controller creates a claim per pod (`data-db-0`, `data-db-1`, ...) and reuses it when the pod comes back.

```bash
kubectl -n stateful get pods,pvc
kubectl -n stateful delete pod db-1     # comes back as db-1, same claim
```

Pods start in order and wait for the previous one to be Ready, and they stop in reverse order: databases elect a primary this way. Scaling down leaves the claims behind on purpose, so data survives a mistaken scale-down.

[[lab-task:1]]

## Jobs and CronJobs: finish, then stop

A **Job** creates pods and keeps going until the required number of them have succeeded. The knobs are `completions` (successes needed), `parallelism` (how many at once) and `backoffLimit` (failures tolerated). The pod must not restart forever, so its `restartPolicy` is `Never` or `OnFailure`. `ttlSecondsAfterFinished` removes the finished Job automatically.

A **CronJob** creates a Job on a schedule (`minute hour day-of-month month day-of-week`). `concurrencyPolicy` decides what to do when the last run is still active (`Allow`, `Forbid`, `Replace`), `startingDeadlineSeconds` how late a missed run may still start, and the history limits how many finished Jobs to keep.

```bash
kubectl -n batch create cronjob nightly-report --image=busybox:1.36 --schedule='30 2 * * *' -- echo report
kubectl -n batch create job report-now --from=cronjob/nightly-report
```

[[lab-task:2]]

## DaemonSets: one per node

A **DaemonSet** keeps one pod on each node that matches: log collectors, node exporters, CNI and CSI agents. There is no replica count, the node list is the count. New nodes get a pod automatically. Because many nodes are tainted (GPU nodes, control plane, dedicated pools), an agent that has to be everywhere needs **tolerations** for exactly those taints. During a rollout, `maxUnavailable` limits how many nodes are without the agent at the same time.

```bash
kubectl describe node node-gpu | grep -i taint
kubectl -n ops get ds node-agent -o wide
```

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d38-q1", "type": "mcq",
    "prompt": "The pod `db-1` of a StatefulSet is deleted. What does the controller create?",
    "options": [
      {"id": "a", "text": "A new pod named db-1 that mounts the same claim, so the data follows the identity"},
      {"id": "b", "text": "A pod with a random name and a new empty volume"},
      {"id": "c", "text": "Nothing, the StatefulSet shrinks to two pods"},
      {"id": "d", "text": "A pod named db-3"}
    ],
    "correct": "a",
    "explanation": "Identity and storage are bound together: the ordinal is stable and the claim data-db-1 is re-attached." },
  { "id": "d38-q2", "type": "mcq",
    "prompt": "A CronJob runs a 90-minute report every hour with the default concurrency policy. What goes wrong and how do you stop it?",
    "options": [
      {"id": "a", "text": "Runs overlap because the default is Allow; set concurrencyPolicy to Forbid (skip while busy) or Replace"},
      {"id": "b", "text": "Nothing, the controller queues the runs one after the other"},
      {"id": "c", "text": "The CronJob is deleted after the first overlap"},
      {"id": "d", "text": "Set parallelism to 1 on the CronJob"}
    ],
    "correct": "a",
    "explanation": "By default a new Job starts on schedule even if the previous one is still running. Forbid skips the new run, Replace cancels the old one." },
  { "id": "d38-q3", "type": "mcq",
    "prompt": "A log-shipping DaemonSet shows 5 desired pods but the cluster has 6 nodes. What is the most likely cause?",
    "options": [
      {"id": "a", "text": "One node has a taint the pod template does not tolerate (or a nodeSelector that excludes it)"},
      {"id": "b", "text": "DaemonSets always run one pod fewer than the node count"},
      {"id": "c", "text": "The DaemonSet needs replicas: 6"},
      {"id": "d", "text": "The sixth node is not Ready for a different reason, which a toleration cannot change"}
    ],
    "correct": "a",
    "explanation": "Desired is computed from the nodes the pod may be scheduled on. A taint without a matching toleration removes that node from the count." }
] }
```
