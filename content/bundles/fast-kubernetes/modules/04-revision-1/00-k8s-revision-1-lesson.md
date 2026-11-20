---
kind: lesson
stable_key: k8s/revision-1/lesson
course: fast-kubernetes
section: revision-1
section_title: Revision & Test 1
section_position: 4
title: 'Revision 1: Foundations'
estimated_minutes: 25
source:
  - README.md
  - K8s-CreatingPod-Imperative.md
  - K8-CreatingPod-Declerative.md
  - K8s-Multicontainer-Sidecar.md
  - K8s-Deployment.md
  - K8s-Rollout-Rollback.md
  - K8s-Daemon-Sets.md
  - K8s-Statefulset.md
  - K8s-Job.md
  - K8s-CronJob.md
---

Time to consolidate. Read the recap of each lesson below, redo the labs you found hardest, then take the test at the end of this section.

## What Kubernetes Is and How It Works

- **First, what is a container?**: Think about packing a tiffin box before a train journey.
- **Why Kubernetes exists**: A container packages an app with everything it needs (code, runtime, libraries).
- **The cluster: control plane and worker nodes**: A Kubernetes **cluster** is a group of machines (physical or virtual) that work together.
- **Desired state and the reconcile loop**: This is the most important idea in Kubernetes.
- **YAML in 5 minutes**: Kubernetes manifests are written in **YAML**, a plain-text format for describing data with almost no punctuation.
- **Objects and YAML manifests**: Everything you create in Kubernetes is an **object**: a Pod, a Deployment, a Service, a Secret, and so on.
- **kubectl: talking to the cluster**: `kubectl` is the command-line client for the API server.
- **Imperative vs declarative**: There are two ways to make changes.
- **Namespaces**: A **namespace** divides one cluster into separate areas, like folders.
- **Labels and selectors**: A **label** is a `key: value` tag on any object, for example `app: web` or `env: prod`.
- **Where to run Kubernetes**: For learning you need a small cluster:
- **Interview questions and real-world scenarios**

Test yourself again: open the **Hands-on practice** lab at the end of this lesson (4 tasks) and redo it.

## Pods, the Smallest Unit in Kubernetes

- **What a pod is**: Think of a tiffin carrier with two or three stacked compartments (dabbas).
- **Creating a pod the imperative way**: The quickest way to start a pod is `kubectl run`:
- **Creating a pod from a YAML file**: Save this as `pod1.yaml`:
- **Inspecting and debugging a pod**: These commands answer almost every "why is my pod broken?" question:
- **Pod lifecycle and common statuses**: A pod moves through **phases**:
- **Multi-container pods: sidecars and shared volumes**: Sometimes a helper process must run right next to the main app.
- **Init containers**: Like a society watchman who checks every visitor's ID before opening the gate, and only then lets them walk in: nobody reaches the flat before the watchman is done.
- **Reaching a pod from your laptop: port-forward**: `kubectl port-forward` opens a tunnel from a port on your machine to a port on a pod.
- **Why you rarely create bare pods**: A pod created on its own (a "bare" pod) is **not** recreated if its node dies, and you cannot do rolling updates with it.
- **Interview questions and real-world scenarios**

Test yourself again: open the **Hands-on practice** lab at the end of this lesson (6 tasks) and redo it.

## Deployments: Scaling, Self-Healing and Rolling Updates

- **Deployment, ReplicaSet and Pod**: There are three layers, each managing the one below it:
- **Writing a Deployment**: The one rule people get wrong: **`spec.selector.matchLabels` must match `spec.template.metadata.labels`**.
- **Self-healing and scaling**: Delete one of the pods and watch:
- **Update strategies: Recreate and RollingUpdate**: When the pod template changes, the Deployment replaces old pods with new ones.
- **Rolling out a new version**: Three ways to change the image:
- **Rollback, history, pause and resume**: Every template change creates a new **revision**.
- **Interview questions and real-world scenarios**

Test yourself again: open the **Hands-on practice** lab at the end of this lesson (6 tasks) and redo it.

## DaemonSets, StatefulSets, Jobs and CronJobs

- **DaemonSet: one pod per node**: Like a housing society that posts exactly one security guard at every gate, not three guards at one gate and none at the others, a **DaemonSet** runs exactly one copy of a pod on every node (or every node that matches a 
- **StatefulSet: stable names and their own storage**: Think of numbered lockers at a gym: locker 7 is always locker 7, and whoever is assigned to it keeps using the same locker with the same contents inside, even if it is a different day.
- **Job: run to completion**: A **Job** runs pods until a task finishes successfully, and then stops.
- **CronJob: run a Job on a schedule**: A **CronJob** creates a new Job at times you choose, using the standard cron format:
- **Interview questions and real-world scenarios**

Test yourself again: open the **Hands-on practice** lab at the end of this lesson (15 tasks) and redo it.
