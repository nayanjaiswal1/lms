---
kind: lesson
stable_key: k8s/revision-2/lesson
course: fast-kubernetes
section: revision-2
section_title: Revision & Test 2
section_position: 9
title: 'Revision 2: Networking, Config, Storage and Scheduling'
estimated_minutes: 25
source:
  - K8s-Service-App.md
  - K8s-Ingress.md
  - K8s-Configmap.md
  - K8s-Secret.md
  - K8s-PersistantVolume.md
  - K8s-Liveness-App.md
  - K8s-Node-Affinity.md
  - K8s-Taint-Toleration.md
---

Time to consolidate. Read the recap of each lesson below, redo the labs you found hardest, then take the test at the end of this section.

## Services, DNS and Ingress

- **The Kubernetes network model**: A few rules hold in every Kubernetes cluster:
- **What a Service is**: Think of a company's single reception phone number.
- **Service DNS names**: Every cluster runs a DNS server (CoreDNS).
- **Service types**: On minikube, `minikube service frontend --url` gives you a reachable address.
- **Ingress: many apps behind one entry point**: One LoadBalancer per service gets expensive and messy.
- **Gateway API: the successor to Ingress**: It supports things Ingress needed vendor annotations for, such as header matching and weighted traffic splitting (useful for canary releases).
- **NetworkPolicy: controlling who can talk to whom**: By default **every pod can reach every other pod** in the cluster, across namespaces.
- **Interview questions and real-world scenarios**

Test yourself again: open the **Hands-on practice** lab at the end of this lesson (9 tasks) and redo it.

## ConfigMaps and Secrets

- **Why configuration lives outside the image**: If you bake a database host into the image, you need a new image for each environment, and a password inside an image can be read by anyone who can pull it.
- **Creating a ConfigMap**: Think of a notice board in a society lobby versus a locked drawer in the watchman's cabin.
- **Using a ConfigMap in a pod**: Inside the container, `echo $DB_SERVER` prints `db.mindforge.test`, and `cat /config/site.settings` prints the settings file.
- **Secrets**: A **Secret** works like a ConfigMap but is meant for sensitive values: passwords, tokens, keys, certificates.
- **Using Secrets in a pod**: Exactly like ConfigMaps, with `secretKeyRef`, `secretRef` and `secret` volumes:
- **Keeping Secrets actually secret**
- **Interview questions and real-world scenarios**

Test yourself again: open the **Hands-on practice** lab at the end of this lesson (9 tasks) and redo it.

## Volumes, PersistentVolumes and PersistentVolumeClaims

- **Volume types at a glance**: A **volume** is a directory that containers in a pod can mount.
- **PersistentVolume and PersistentVolumeClaim**: Kubernetes separates *providing* storage from *using* it:
- **Access modes**: Access modes describe what the storage backend *can* do.
- **Reclaim policy: what happens when the claim is deleted**: `persistentVolumeReclaimPolicy` decides what happens to the PV (and its data) after its PVC is deleted:
- **StorageClass and dynamic provisioning**: Creating every PV by hand does not scale.
- **Using a PVC in a Deployment**: Refer to the claim in `volumes`, then mount it:
- **Interview questions and real-world scenarios**

Test yourself again: open the **Hands-on practice** lab at the end of this lesson (6 tasks) and redo it.

## Health Probes, Resources and Scheduling Rules

- **Health probes: liveness, readiness and startup**: The kubelet can check your container in three different ways, each answering a different question:
- **Writing probes**: Every probe uses one of four check types:
- **Resource requests and limits**: Think of an Indian Railways ticket.
- **Namespace limits: ResourceQuota and LimitRange**: Requests and limits control one container.
- **Choosing nodes: nodeSelector and node affinity**: By default the scheduler may place a pod on any node with enough room.
- **Spreading pods: pod anti-affinity and topology spread**: Three replicas on the same node do not protect you when that node dies.
- **Taints and tolerations**: Affinity *attracts* pods to nodes.
- **Interview questions and real-world scenarios**

Test yourself again: open the **Hands-on practice** lab at the end of this lesson (13 tasks) and redo it.
