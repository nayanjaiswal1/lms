---
kind: lesson
stable_key: 100-days/revision-7/lesson
course: 100-days-of-devops
section: revision-7
section_title: 'Revision & Test 7: days 31 to 35'
section_position: 42
section_group: 'Block 4: Kubernetes (days 31 to 45)'
title: 'Revision 7: Pods, Deployments, Services, configuration and labels (days 31 to 35)'
estimated_minutes: 15
source:
  - original
---

The first five days of Kubernetes: the pod and its spec, the controller that keeps pods alive, the service that gives them a stable address, the objects that hold configuration, and the labels and namespaces that organise it all. Skim the recap, redo any lab you found slow, then take the test.

## Day 31: Pods

- A pod is one or more containers sharing a network address and volumes. Manifests have `apiVersion`, `kind`, `metadata`, `spec`; `kubectl run --dry-run=client -o yaml` and `kubectl explain` are the way to write them.
- `requests` are reserved by the scheduler, `limits` are enforced (cpu throttled, memory over the limit killed). QoS is derived: Guaranteed (requests equal limits), Burstable, BestEffort (evicted first).
- Init containers run in order before the app; sidecars share volumes and `localhost`; `emptyDir` lives as long as the pod.

## Day 32: Deployments

- Deployment owns a ReplicaSet, which owns pods and keeps the count. The selector must match the pod template labels.
- A rolling update moves pods between ReplicaSets; `maxSurge` and `maxUnavailable` set the pace. Only template changes create revisions; scaling does not.
- `rollout history`, `rollout undo [--to-revision]`, `rollout status`. A rollback is a new revision. Readiness probes decide when a pod counts.

## Day 33: Services

- Selector picks ready pods, `port` is what clients use, `targetPort` is where the container listens. Endpoints show what matched.
- Empty endpoints mean selector mismatch, unready pods, or wrong labels. Types: ClusterIP, NodePort (30000 to 32767), LoadBalancer, headless (`clusterIP: None`).

## Day 34: ConfigMaps and Secrets

- ConfigMap for settings, Secret for sensitive values (base64 is encoding, not protection). Create with `--from-literal`, `--from-file`; `echo` adds a newline.
- Env vars are read at container start; mounted volumes are refreshed in place. Missing references stop the pod from starting.

## Day 35: Labels and namespaces

- Selectors: `=`, `!=`, `in`, `notin`, existence, comma means AND. `kubectl label ... key-` removes, `--overwrite` changes. Relabelling changes ownership and service membership immediately.
- Namespaces scope names, quotas and access; ResourceQuota refuses creation beyond the limit; they are not a network boundary.
