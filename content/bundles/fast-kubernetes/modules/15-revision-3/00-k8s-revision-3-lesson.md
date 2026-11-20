---
kind: lesson
stable_key: k8s/revision-3/lesson
course: fast-kubernetes
section: revision-3
section_title: Revision & Test 3
section_position: 15
title: 'Revision 3: Helm, Observability, Cluster Operations and Final Exam'
estimated_minutes: 25
source:
  - Helm.md
  - HelmCheatsheet.md
  - K8s-Helm-Jenkins.md
  - K8s-Monitoring-Prometheus-Grafana.md
  - K8s-Enable-Dashboard-On-Cluster.md
  - K8s-Kubeadm-Cluster-Setup.md
  - K8s-Kubeadm-Cluster-Docker.md
  - create_real_cluster/ubuntu20.04-kubeadm1.26.2-calico3.25.0-containerd1.6.10/install.sh
  - create_real_cluster/ubuntu20.04-kubeadm1.26.2-calico3.25.0-containerd1.6.10/master.sh
  - create_real_cluster/ubuntu24.04-kubeadm1.32.0-calico3.29.1-containerd1.7.24/install-ubuntu24.04-k8s1.32.sh
  - create_real_cluster/ubuntu24.04-kubeadm1.32.0-calico3.29.1-containerd1.7.24/master-ubuntu24.04-k8s1.32.sh
  - create_real_cluster/win2019-kubeadm1.26.2-calico3.25.0-docker/install-docker-ce.ps1
  - create_real_cluster/win2019-kubeadm1.26.2-calico3.25.0-docker/install1.ps1
  - create_real_cluster/win2019-kubeadm1.26.2-calico3.25.0-docker/install2.ps1
  - create_real_cluster/win2022-kubeadm1.32.0-calico3.29.1-containerd1.7.24/install1.ps1
  - create_real_cluster/win2022-kubeadm1.32.0-calico3.29.1-containerd1.7.24/install2.ps1
  - README.md
---

Time to consolidate. Read the recap of each lesson below, redo the labs you found hardest, then take the test at the end of this section.

## Helm Charts, Releases and Values

- **What Helm does**: A Helm chart is like a thali menu at a restaurant: the fixed items (rice, dal, sabzi) are the manifests, and the spice-level or portion-size choice at the counter is what you override in `values.yaml`.
- **Installing Helm and using public charts**: Working with repositories:
- **Inside a chart**: `helm create webapp` generates this layout:
- **Checking a chart before installing it**: Never install blind.
- **Install, upgrade, rollback, uninstall**: Useful flags for real deployments:
- **Overriding values**: Values are merged in this order (later wins):
- **Real example: Jenkins with Helm**: Installing a CI server shows why Helm is popular.
- **Extending Kubernetes: CRDs and operators**: Kubernetes ships with built-in kinds: Pod, Deployment, Service, and so on.
- **Interview questions and real-world scenarios**

Test yourself again: open the **Hands-on practice** lab at the end of this lesson (5 tasks) and redo it.

## Monitoring, Logging and Autoscaling

- **Looking at the cluster with kubectl**: Before any fancy tool, kubectl answers most questions:
- **Logs**: Kubernetes expects apps to write logs to **stdout and stderr**, not to files.
- **Metrics: metrics-server and kubectl top**: If you get `error: Metrics API not available`, metrics-server is not installed.
- **Prometheus and Grafana**: The standard monitoring stack:
- **The Kubernetes Dashboard**: The **Kubernetes Dashboard** is a web UI to browse and edit cluster objects.
- **Autoscaling**: Picture a restaurant kitchen on a busy Saturday night.
- **Interview questions and real-world scenarios**

Test yourself again: open the **Hands-on practice** lab at the end of this lesson (3 tasks) and redo it.

## Building a Cluster with kubeadm

- **Managed or self-managed?**: The plan for the rest of this lesson: 1 control-plane node + workers, Ubuntu, containerd as the runtime, Calico as the network plugin.
- **Step 1: prepare every node**: Run on **all** nodes (control plane and workers).
- **Step 2: install the container runtime (containerd)**: On all nodes:
- **Step 3: install kubeadm, kubelet and kubectl**: On all nodes.
- **Step 4: create the control plane**: On the **control-plane node** only:
- **Step 5: install the network plugin (CNI)**: Pods cannot talk to each other until a **CNI plugin** is installed.
- **Step 6: join worker nodes**: Think of this join command as a guest Wi-Fi password: it lets a new device onto the network, but it expires after a day so it cannot be reused by just anyone who once saw it.
- **Private registries, NFS storage and Windows nodes**: A registry without TLS must be explicitly trusted by containerd on every node (in `/etc/containerd/certs.d/<host:port>/hosts.toml`, then restart containerd).
- **Interview questions and real-world scenarios**

## Security with RBAC, ServiceAccounts and Pod Security

- **Authentication vs authorization**: Every request to the API server goes through two checks, then admission:
- **RBAC: Roles and bindings**: Think of an office ID card system.
- **ServiceAccounts: identities for pods**: Every pod runs as a **ServiceAccount** (the `default` one in its namespace unless you set `serviceAccountName`).
- **Security context: what a container may do**: By default many images run as **root**.
- **Pod Security Standards and admission**: Kubernetes defines three **Pod Security Standards**:
- **Interview questions and real-world scenarios**

Test yourself again: open the **Hands-on practice** lab at the end of this lesson (5 tasks) and redo it.

## Day-2 Operations: Maintenance, Upgrades and Backups

- **Node maintenance: cordon, drain, uncordon**: Think of a bank closing one teller counter for the day while keeping the branch open.
- **PodDisruptionBudgets**: Like a bank's rule that at least 3 tellers must always be on duty no matter how many are on tea break at once, a **PodDisruptionBudget (PDB)** limits how many pods of an app may be down at the same time because of **volu
- **Removing a node for good**: On managed clusters, you scale the node group instead and the provider drains the node for you.
- **Upgrading a kubeadm cluster**: Kubernetes releases a new minor version about three times a year, and each is supported for about 14 months.
- **Backing up etcd and certificates**: An etcd backup is not an application-data backup.
- **Interview questions and real-world scenarios**

Test yourself again: open the **Hands-on practice** lab at the end of this lesson (6 tasks) and redo it.
