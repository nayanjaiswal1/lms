---
kind: lesson
stable_key: 100-days/day-38/lesson
course: 100-days-of-devops
section: day-38-workloads
section_title: 'Day 38: StatefulSets, DaemonSets and Jobs'
section_position: 45
section_group: 'Block 4: Kubernetes (days 31 to 45)'
title: 'Day 38: StatefulSets, Jobs, CronJobs and DaemonSets'
estimated_minutes: 55
source:
  - original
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
