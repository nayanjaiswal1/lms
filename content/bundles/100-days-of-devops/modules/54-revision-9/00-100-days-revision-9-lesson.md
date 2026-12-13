---
kind: lesson
stable_key: 100-days/revision-9/lesson
course: 100-days-of-devops
section: revision-9
section_title: 'Revision & Test 9: days 41 to 45'
section_position: 54
section_group: 'Block 4: Kubernetes (days 31 to 45)'
title: 'Revision 9: Scheduling, autoscaling, Helm, Kustomize and troubleshooting (days 41 to 45)'
estimated_minutes: 15
source:
  - original
---

The last five days of the Kubernetes block: placing pods deliberately, scaling them safely, packaging and configuring them per environment, and finding out why they do not run. Skim the recap, redo any lab you found slow, then take the test.

## Day 41: Scheduling

- A taint (`key=value:effect`) repels pods; a toleration only lets a pod ignore it. `NoSchedule` affects new placements, `NoExecute` also evicts running pods. To reserve a node you need the taint plus a selector or affinity.
- Node affinity: `required...IgnoredDuringExecution` is a hard rule (pod stays Pending if nothing fits), `preferred...` a weighted hint. Operators `In`, `NotIn`, `Exists`, `Gt`, `Lt`.
- Topology spread: `maxSkew`, `topologyKey`, `whenUnsatisfiable`, `labelSelector`. `DoNotSchedule` is strict, `ScheduleAnyway` a preference.

## Day 42: Autoscaling and PodDisruptionBudgets

- HPA: `desired = ceil(current * observed / target)` between min and max. CPU utilization is relative to the request, so pods need requests and the cluster needs a metrics source. `behavior` sets stabilization windows and rate limits per direction.
- A PDB (`minAvailable` or `maxUnavailable`) limits voluntary disruptions through the eviction API. Check `ALLOWED DISRUPTIONS`: zero blocks every drain, all pods means no protection.

## Day 43: Helm

- Chart = templates + default values; release = one named installation with numbered revisions. Precedence: chart values, then `-f` files in order, then `--set`. `helm upgrade --install` is the idempotent form.
- `helm lint`, `helm template` and `--dry-run --debug` catch problems before they ship. A missing value renders as empty text, not an error; use `required`. `helm rollback` adds a new revision; `--atomic --wait` rolls back automatically.

## Day 44: Kustomize

- A base is plain valid YAML; overlays add transformers (`namespace`, `namePrefix`, `replicas`, `labels`, `images`) and patches (strategic merge by kind and name, or JSON 6902). `kubectl kustomize` renders, `kubectl apply -k` applies.
- A generator adds a content hash to the ConfigMap name, so a config change rolls the pods like a code change. Old versions accumulate until pruned.

## Day 45: Troubleshooting

- Walk the chain: Deployment, ReplicaSet, Pod, Node, Service, Endpoints, volumes, admission. Pending is a scheduling question, answered in the pod's events. When the pod does not exist, the ReplicaSet's events show quota or Pod Security refusals.
- Empty endpoints mean a selector that matches no ready pod. A claim stays Pending until a volume matches its class, size and access mode. Fix the owner and the right object, never weaken the control.
