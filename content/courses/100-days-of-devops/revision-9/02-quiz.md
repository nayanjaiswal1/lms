---
kind: quiz
id_key: 100-days/revision-9/quiz
course: 100-days-of-devops
section: revision-9
section_title: Revision & Test 9
section_position: 54
title: "Test 9: Scheduling, autoscaling, Helm, Kustomize and troubleshooting"
position: 1
estimated_minutes: 15
source:
  - original
pass_percentage: 70
duration_minutes: 20
questions:
  - id_key: q1
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A pod must run only on nodes labelled gpu=true, and gpu nodes carry the taint gpu=true:NoSchedule so other pods stay away. Which pod spec is needed?"
    options:
      - text: "A toleration for the taint and a nodeSelector or node affinity for gpu=true: the toleration permits the node, the selector chooses it"
        correct: true
      - text: "Only a toleration; it attracts the pod to the node"
      - text: "Only a nodeSelector; taints are ignored when a selector matches"
      - text: "A PodDisruptionBudget for the gpu nodes"
    explanation: "Tolerations remove a restriction but never choose a node, and a taint still blocks a pod that has only a selector."
  - id_key: q2
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "Six replicas use a topology spread constraint with maxSkew 1 over three zones and DoNotSchedule. One zone loses all its nodes. What happens to the replacement pods?"
    options:
      - text: "They stay Pending where placing them would exceed the skew; with ScheduleAnyway they would be placed anyway"
        correct: true
      - text: "They are scheduled in any zone regardless of the constraint"
      - text: "The constraint is removed automatically"
      - text: "The Deployment is deleted"
    explanation: "DoNotSchedule is a hard rule. Choose it when even spreading matters more than getting every pod running, and ScheduleAnyway when availability matters more."
  - id_key: q3
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "kubectl get hpa shows TARGETS <unknown>/60% for a new autoscaler. Which two causes should you check first?"
    options:
      - text: "The pods have no CPU request, or no metrics source (metrics-server) is available"
        correct: true
      - text: "The min and max replicas are equal"
      - text: "The Deployment has a PodDisruptionBudget"
      - text: "The namespace has a ResourceQuota"
    explanation: "Utilization needs a request to divide by and a metrics API to read from. Without either the autoscaler cannot compute a value."
  - id_key: q4
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A PodDisruptionBudget with minAvailable equal to the replica count is applied to every workload. Next week, a node upgrade never finishes. Why?"
    options:
      - text: "No pod may be evicted, so every drain waits forever; the budget must leave room for at least one disruption"
        correct: true
      - text: "Budgets slow down the scheduler"
      - text: "Drains ignore budgets, the problem is elsewhere"
      - text: "minAvailable only works with maxUnavailable"
    explanation: "ALLOWED DISRUPTIONS of 0 blocks voluntary evictions entirely. The budget is a safety net, not a lock."
  - id_key: q5
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "In Helm, values come from the chart's values.yaml, a file passed with -f, and --set. In which order do they override each other?"
    options:
      - text: "values.yaml is overridden by -f files (later files win), which are overridden by --set"
        correct: true
      - text: "--set is overridden by -f files"
      - text: "values.yaml always wins, since it is part of the chart"
      - text: "All sources are merged with random precedence"
    explanation: "Lowest to highest: chart defaults, each -f file in order, then --set. Keep per-environment values in files and use --set for one-offs."
  - id_key: q6
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "Why might helm upgrade RELEASE ./chart (without flags) keep an old --set value from an earlier upgrade, and what makes the release use only the chart defaults and files again?"
    options:
      - text: "Helm can carry over the previously supplied values on upgrade; --reset-values makes it start from the chart defaults"
        correct: true
      - text: "Values are stored in the chart directory; delete the directory"
      - text: "--set values can never be changed after install"
      - text: "Uninstalling is the only way to clear them"
    explanation: "User-supplied values are part of the stored release. Being explicit with --reset-values (or passing all values every time) avoids surprises."
  - id_key: q7
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A Deployment shows 2/4 pods. kubectl get pods lists only two pods, none Pending. What is the best next command?"
    options:
      - text: "kubectl describe rs for the Deployment's ReplicaSet and read the events (quota or Pod Security refusals)"
        correct: true
      - text: "kubectl logs on the running pods"
      - text: "kubectl delete node"
      - text: "kubectl rollout undo"
    explanation: "A refused pod never exists, so it cannot be Pending. The ReplicaSet records the FailedCreate event with the reason."
  - id_key: q8
    type: subjective
    difficulty: advanced
    points: 4
    prompt: >-
      Scenario: you take over a payments service on Kubernetes. Deployments are copied into one directory per environment and edited by hand, the database pods share nodes with everything else and sometimes all land in one zone, node upgrades have caused outages, and when something breaks the team restarts pods until it works. Describe how you would make it safe and maintainable. Cover how you would keep one source of manifests and express the differences per environment (Helm or Kustomize, how values or overlays are organised, how a release is rolled back),
      how you would place the database and stateless pods (taints, tolerations, affinity, spread), how you would protect availability during upgrades and under load (requests, autoscaler behaviour, disruption budgets), and a repeatable method to find the cause when pods do not start or traffic does not arrive (what you check, in which order, and where the evidence is). Name the objects, fields and commands you would use.
    multiple: false
    options: []
    explanation: "A strong answer covers: one base chart or kustomize base with a values file or overlay per environment, image tag as the main varying input, helm upgrade --install --atomic or kubectl apply -k from CI, history and rollback; a dedicated tainted node pool for the database with toleration plus nodeSelector or required affinity, topology spread over zones for stateless replicas; requests on every container, an HPA with sensible target and a stabilization window for scale down, PodDisruptionBudgets that leave room for one disruption and are checked for allowed disruptions; a troubleshooting method following the chain Deployment, ReplicaSet, Pod, Node, Service, Endpoints, volumes and admission, using describe and events, endpoints for traffic, ReplicaSet events when pods are missing, logs --previous for crashes; fixing the owning object instead of the pod, and never disabling quota or Pod Security to get past a failure. Extra credit for rendering and diffing manifests in CI and for prune or cleanup of old generated config."
---
