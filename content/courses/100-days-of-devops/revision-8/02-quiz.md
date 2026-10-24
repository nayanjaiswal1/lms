---
kind: quiz
id_key: 100-days/revision-8/quiz
course: 100-days-of-devops
section: revision-8
section_title: Revision & Test 8
section_position: 48
title: "Test 8: Resources, storage, workloads, traffic rules and RBAC"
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
    prompt: "A web pod is restarted every few minutes. Its liveness probe calls /health, which also queries the database, and the database is slow. What is the right change?"
    options:
      - text: "Make liveness check only the process itself and move the dependency check to the readiness probe"
        correct: true
      - text: "Increase the memory limit"
      - text: "Remove the readiness probe"
      - text: "Switch the Deployment to a DaemonSet"
    explanation: "A liveness failure restarts the container, and a restart cannot repair a slow database. Readiness takes the pod out of rotation without restarting it."
  - id_key: q2
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A pod has a CPU request of 200m, a CPU limit of 1 and uses 3 cores of work in a tight loop. What happens to the process?"
    options:
      - text: "It is throttled to the CPU limit but keeps running"
        correct: true
      - text: "It is killed immediately"
      - text: "It is moved to a bigger node"
      - text: "Its request is raised automatically"
    explanation: "CPU is compressible: over the limit the kernel throttles the container. Memory is not, which is why exceeding a memory limit ends in OOMKilled."
  - id_key: q3
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A namespace has a ResourceQuota on requests.cpu but no LimitRange. A developer applies a pod with no resources section. What happens?"
    options:
      - text: "The pod is rejected: with a quota on CPU every pod must state requests, unless a LimitRange supplies defaults"
        correct: true
      - text: "The pod is created and counted as zero"
      - text: "The pod is created BestEffort and not counted"
      - text: "The quota is ignored for that pod"
    explanation: "Quota accounting needs a number. Without a request in the manifest and without a LimitRange default, admission refuses the pod."
  - id_key: q4
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A PVC with a WaitForFirstConsumer class has been Pending for ten minutes and no pod uses it. What should you do?"
    options:
      - text: "Nothing is wrong yet: create the pod that mounts the claim and it will bind when the pod is scheduled"
        correct: true
      - text: "Delete the StorageClass"
      - text: "Change the access mode to ReadWriteMany"
      - text: "Recreate the claim with Immediate binding on every node"
    explanation: "Pending is the designed state until a consumer exists, because the scheduler must pick the node before a volume can be chosen."
  - id_key: q5
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A StatefulSet of three database pods is scaled down to one. What happens to the claims of the removed pods?"
    options:
      - text: "They are kept, so scaling up again re-attaches the same data"
        correct: true
      - text: "They are deleted with the pods"
      - text: "They are bound to the remaining pod"
      - text: "They are converted to emptyDir volumes"
    explanation: "Claims created from volumeClaimTemplates are deliberately not removed on scale-down or deletion, to protect data. Clean them up by hand when you are sure."
  - id_key: q6
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "Pods in the namespace are selected by an egress NetworkPolicy that allows only the API service. Calls to http://api:8080 fail, but 10.0.3.7:8080 (the API's pod IP) works. Why?"
    options:
      - text: "DNS lookups to the cluster DNS are blocked too; add an egress rule for UDP and TCP port 53"
        correct: true
      - text: "Ingress policies block service names"
      - text: "Services only work with ipBlock rules"
      - text: "The API is not Ready"
    explanation: "A name lookup is traffic to the DNS pods. Restricting egress without allowing it breaks names while raw addresses keep working."
  - id_key: q7
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A service account can read pods in namespace reports. A teammate adds a Role with delete on pods in the same namespace but a binding to a different account. What can the first account now do?"
    options:
      - text: "Nothing new: it still only holds what its own bindings grant"
        correct: true
      - text: "Delete pods, because the Role exists in its namespace"
      - text: "Nothing at all, because two Roles conflict"
      - text: "Delete pods in every namespace"
    explanation: "A Role grants nothing by itself. Only a binding attaches it to subjects, and rights are the union of the bindings that apply."
  - id_key: q8
    type: subjective
    difficulty: advanced
    points: 4
    prompt: >-
      Scenario: your team will run a payments platform on Kubernetes. It has an API (stateless), a PostgreSQL cluster of three members, a nightly settlement job, and a log shipper that must run on every node including a dedicated tainted pool. It is exposed at pay.example.com/api, and a security review demands least privilege everywhere. Describe how you would build it. Cover the controller you pick for each part and why; requests, limits and probes for the API (including a slow startup and a flaky dependency);
      how the database gets its disks and what protects the data if someone deletes a claim; how traffic enters (Ingress, TLS) and which NetworkPolicies you apply (default deny, database access, egress including DNS); and the service accounts, Roles and bindings for the deploy pipeline and for the application. Name the objects, fields or commands you would use.
    multiple: false
    options: []
    explanation: "A strong answer covers: Deployment for the API, StatefulSet with a headless Service and volumeClaimTemplates for PostgreSQL, CronJob (concurrencyPolicy Forbid, history limits, backoffLimit) for settlement, DaemonSet with the right tolerations and maxUnavailable for the shipper; requests and limits chosen from measurements, Guaranteed or Burstable QoS as justified, startup probe sized to the slow start, liveness on the process only, readiness carrying the dependency check; a StorageClass with WaitForFirstConsumer for local disks or a provisioned class, reclaimPolicy Retain, backups and snapshots; Ingress with ingressClassName, host and path rules, TLS secret, port of the Service; default-deny ingress per namespace, an allow policy from the API to the database on 5432, egress rules for the API including DNS on UDP and TCP 53, no wide ipBlock; a dedicated service account per workload, a Role limited to deployments and pods in one namespace for the pipeline, no wildcards, ClusterRoles only where the resource is cluster-scoped, groups from the identity provider, and kubectl auth can-i --as to verify. Extra credit for quotas and LimitRanges per namespace, PodDisruptionBudgets, and Pod Security labels."
---
