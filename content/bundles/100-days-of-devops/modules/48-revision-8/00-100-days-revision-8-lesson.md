---
kind: lesson
stable_key: 100-days/revision-8/lesson
course: 100-days-of-devops
section: revision-8
section_title: 'Revision & Test 8: days 36 to 40'
section_position: 48
section_group: 'Block 4: Kubernetes (days 31 to 45)'
title: 'Revision 8: Resources, storage, workload types, traffic rules and RBAC (days 36 to 40)'
estimated_minutes: 15
source:
  - original
---

Kubernetes beyond a single Deployment: how much a pod asks for and how its health is judged, where its data lives, which controller fits which workload, how traffic gets in and between pods, and who may do what. Skim the recap, redo any lab you found slow, then take the test.

## Day 36: Resources and probes

- Requests are what the scheduler reserves, limits are the ceiling. Over the CPU limit a process is throttled, over the memory limit it is killed (`OOMKilled`).
- QoS class is derived: Guaranteed (requests equal limits for CPU and memory), Burstable (something set), BestEffort (nothing). Eviction goes BestEffort, Burstable, Guaranteed.
- A ResourceQuota caps a namespace in total; a LimitRange injects default requests and limits (and enforces per-container bounds) when a pod is created.
- Startup probe: finished starting? (holds the others off, budget is period times failureThreshold). Liveness: stuck? (restart). Readiness: can it take traffic? (leave the Service endpoints, no restart).

## Day 37: Storage

- A PV is cluster-wide storage, a PVC is a namespaced request; the binder pairs them one to one by size, access mode, class and selector. `storageClassName: ""` means static binding, an omitted field means the default class.
- `WaitForFirstConsumer` delays binding until a pod is scheduled, which is right for node-local disks; `Pending` is then normal.
- Reclaim policy `Delete` removes the volume with its claim, `Retain` keeps it as `Released` until `spec.claimRef` is cleared.

## Day 38: Workload controllers

- StatefulSet: stable names `name-0..n`, ordered start, one claim per pod from `volumeClaimTemplates`, a headless Service for per-pod DNS.
- Job: `completions`, `parallelism`, `backoffLimit`, `restartPolicy` Never or OnFailure. CronJob: schedule, `concurrencyPolicy`, `startingDeadlineSeconds`, history limits; `create job --from=cronjob/x` runs one now.
- DaemonSet: one pod per eligible node; tolerate the specific taints it must cross, and limit rollout with `maxUnavailable`.

## Day 39: Ingress and NetworkPolicy

- Ingress describes host and path routing and TLS; a controller implements it. The backend port is the Service port. A Service no Ingress names stays internal.
- NetworkPolicy: pods are open until a policy selects them; allowed traffic is the union of all policies, there is no deny rule. Default-deny is `podSelector: {}` with a policy type and no rules.
- Selectors in one `from` item are ANDed, separate items are ORed. Restricting egress also blocks DNS: allow UDP and TCP 53 to the cluster DNS.

## Day 40: RBAC

- Role = rules (verbs on resources in API groups), RoleBinding = who gets it in one namespace. ClusterRole and ClusterRoleBinding reach cluster-scoped resources or the whole cluster. Rights only add up.
- The core group is `""`, subresources are separate resources, resource names are plural. `roleRef` cannot be edited. Test with `kubectl auth can-i --as`.
