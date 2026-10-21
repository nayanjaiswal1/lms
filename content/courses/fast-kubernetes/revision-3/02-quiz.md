---
kind: quiz
id_key: k8s/revision-3/quiz
course: fast-kubernetes
section: revision-3
section_title: Revision & Test 3
section_position: 15
title: 'Test 3: Helm, Observability, Cluster Operations and Final Exam'
position: 1
estimated_minutes: 74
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
pass_percentage: 75
duration_minutes: 62
questions:
- id_key: helm-q1
  type: mcq
  difficulty: beginner
  points: 1
  prompt: What is a Helm release?
  options:
  - text: A new version of Helm itself
    correct: false
  - text: One installed instance of a chart in a cluster, with its own name and revision history
    correct: true
  - text: A chart repository
    correct: false
  - text: A Docker image
    correct: false
  explanation: Installing a chart creates a release. Upgrades and rollbacks add revisions to it.
- id_key: helm-q2
  type: mcq
  difficulty: beginner
  points: 1
  prompt: Which file in a chart holds the default settings?
  options:
  - text: Chart.yaml
    correct: false
  - text: values.yaml
    correct: true
  - text: templates/_helpers.tpl
    correct: false
  - text: NOTES.txt
    correct: false
  explanation: values.yaml has the defaults; Chart.yaml has metadata such as name, version and appVersion.
- id_key: helm-q3
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: What is the difference between `version` and `appVersion` in Chart.yaml?
  options:
  - text: They must always be equal
    correct: false
  - text: version is the chart package's version; appVersion is the version of the application it deploys
    correct: true
  - text: version is for Helm 2, appVersion for Helm 3
    correct: false
  - text: appVersion is the Kubernetes version
    correct: false
  explanation: Bump version whenever the chart changes; appVersion tracks the app (often the default image tag).
- id_key: helm-q4
  type: mcq
  difficulty: beginner
  points: 1
  prompt: Where does Helm 3 store release history?
  options:
  - text: In Tiller running in kube-system
    correct: false
  - text: As Secrets in the release's namespace
    correct: true
  - text: In ~/.helm on your laptop only
    correct: false
  - text: In the chart repository
    correct: false
  explanation: Helm 3 has no server component; release data lives in the cluster as Secrets.
- id_key: helm-q5
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: Which flag makes `helm upgrade` roll back automatically if the upgrade fails?
  options:
  - text: --force
    correct: false
  - text: --atomic
    correct: true
  - text: --dry-run
    correct: false
  - text: --reuse-values
    correct: false
  explanation: --atomic waits for the upgrade to succeed and rolls back if it does not.
- id_key: helm-q6
  type: mcq
  difficulty: beginner
  points: 1
  prompt: A release is behaving strangely. Which command shows the manifests Helm actually applied?
  options:
  - text: helm get manifest <release>
    correct: true
  - text: helm repo list
    correct: false
  - text: helm search hub
    correct: false
  - text: helm version
    correct: false
  explanation: helm get manifest prints the rendered YAML of the current revision.
- id_key: helm-q7
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: After `helm uninstall db`, the PostgreSQL data is still on disk. Why?
  options:
  - text: Helm uninstall is broken
    correct: false
  - text: PVCs created from a StatefulSet's volumeClaimTemplates are not owned by the release, so they are kept
    correct: true
  - text: Helm moves the data to etcd
    correct: false
  - text: The data is in a ConfigMap
    correct: false
  explanation: This protects data by default. Delete the PVCs manually if you really want the data gone.
- id_key: observabilit-q1
  type: mcq
  difficulty: beginner
  points: 1
  prompt: What happens to a pod's logs on the node when the pod is deleted?
  options:
  - text: They are kept forever in etcd
    correct: false
  - text: They are removed, which is why logs are shipped to a central store
    correct: true
  - text: They move to the next pod
    correct: false
  - text: They are emailed to the admin
    correct: false
  explanation: Node logs belong to the container. A log agent DaemonSet ships them to Loki, Elasticsearch or a cloud service.
- id_key: observabilit-q2
  type: mcq
  difficulty: beginner
  points: 1
  prompt: What is the typical way to run a log collector like Fluent Bit?
  options:
  - text: As a DaemonSet, one pod per node
    correct: true
  - text: As a CronJob
    correct: false
  - text: Inside every application image
    correct: false
  - text: As a single Deployment replica
    correct: false
  explanation: Each node has its own container log files, so the collector must run on every node.
- id_key: observabilit-q3
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: An HPA shows TARGETS <unknown>/60%. What is the most likely cause?
  options:
  - text: The Deployment has too many replicas
    correct: false
  - text: metrics-server is missing, or the pods have no CPU requests
    correct: true
  - text: The HPA must be created with Helm
    correct: false
  - text: The Service is ClusterIP
    correct: false
  explanation: The HPA needs usage data from metrics-server and computes utilization against requests.
- id_key: observabilit-q4
  type: mcq
  difficulty: beginner
  points: 1
  prompt: Which tool is used to build dashboards on top of Prometheus data?
  options:
  - text: Alertmanager
    correct: false
  - text: Grafana
    correct: true
  - text: kube-proxy
    correct: false
  - text: etcd
    correct: false
  explanation: Grafana visualizes; Prometheus stores and queries; Alertmanager routes alerts.
- id_key: observabilit-q5
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: What does the Cluster Autoscaler react to?
  options:
  - text: High CPU usage on a single pod
    correct: false
  - text: Pods that stay Pending because no node has room (and underused nodes it can remove)
    correct: true
  - text: Failed liveness probes
    correct: false
  - text: New Helm releases
    correct: false
  explanation: It adds nodes for unschedulable pods and removes nodes that are mostly empty.
- id_key: observabilit-q6
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: Your app exposes /metrics. With kube-prometheus-stack installed, how do you make Prometheus scrape it?
  options:
  - text: Restart Prometheus
    correct: false
  - text: Create a ServiceMonitor that selects your app's Service
    correct: true
  - text: Add the app to kube-system
    correct: false
  - text: Run kubectl top
    correct: false
  explanation: The Prometheus Operator watches ServiceMonitor objects and adds matching Services as scrape targets.
- id_key: clusterops-q1
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: Why must containerd be configured with SystemdCgroup = true on a kubeadm cluster?
  options:
  - text: It makes images download faster
    correct: false
  - text: The kubelet uses the systemd cgroup driver, and the runtime must use the same one or pods and the control plane become unstable
    correct: true
  - text: It enables NetworkPolicy
    correct: false
  - text: It is only needed on Windows
    correct: false
  explanation: Mismatched cgroup drivers are a classic cause of random restarts on new kubeadm clusters.
- id_key: clusterops-q2
  type: mcq
  difficulty: beginner
  points: 1
  prompt: Which command prints a fresh join command for adding a worker node?
  options:
  - text: kubeadm init --join
    correct: false
  - text: kubeadm token create --print-join-command
    correct: true
  - text: kubectl join node
    correct: false
  - text: kubeadm reset
    correct: false
  explanation: Join tokens expire after 24 hours; this creates a new token and prints the full command.
- id_key: clusterops-q3
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: A RoleBinding in namespace dev references the ClusterRole admin. What can its subjects do?
  options:
  - text: Administer the whole cluster
    correct: false
  - text: Administer objects in namespace dev only
    correct: true
  - text: Nothing, because the kinds do not match
    correct: false
  - text: Only read objects
    correct: false
  explanation: RoleBindings scope a ClusterRole's permissions to their own namespace.
- id_key: clusterops-q4
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: An app never calls the Kubernetes API. What is a good hardening step for its pods?
  options:
  - text: Give it cluster-admin just in case
    correct: false
  - text: Set automountServiceAccountToken false
    correct: true
  - text: Run it as root
    correct: false
  - text: Use hostNetwork
    correct: false
  explanation: Without a mounted token, an attacker in the container cannot use it to talk to the API.
- id_key: clusterops-q5
  type: mcq
  difficulty: beginner
  points: 1
  prompt: What does `kubectl drain node1 --ignore-daemonsets` do?
  options:
  - text: Deletes node1 from the cluster
    correct: false
  - text: Marks node1 unschedulable and evicts its pods (except DaemonSet pods) so they move elsewhere
    correct: true
  - text: Restarts all containers on node1
    correct: false
  - text: Upgrades the kubelet
    correct: false
  explanation: Drain prepares a node for maintenance. Uncordon it afterwards.
- id_key: clusterops-q6
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: What does a PodDisruptionBudget protect against?
  options:
  - text: Node hardware failures
    correct: false
  - text: Too many pods of an app being evicted at once during voluntary disruptions such as drains and upgrades
    correct: true
  - text: Pods using too much memory
    correct: false
  - text: Image pull errors
    correct: false
  explanation: PDBs only cover voluntary evictions. Crashes and node failures are involuntary.
- id_key: clusterops-q7
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: What is the correct order when upgrading a kubeadm cluster by one minor version?
  options:
  - text: Workers first, then the control plane
    correct: false
  - text: Control plane first (kubeadm upgrade apply), then each worker one at a time (drain, upgrade, uncordon)
    correct: true
  - text: All nodes at the same moment
    correct: false
  - text: Only the kubelets need upgrading
    correct: false
  explanation: Kubelets must never be newer than the API server, so the control plane goes first.
- id_key: clusterops-q8
  type: mcq
  difficulty: beginner
  points: 1
  prompt: What does an etcd snapshot let you recover?
  options:
  - text: The cluster's objects (Deployments, Services, Secrets, RBAC)
    correct: true
  - text: The files stored in PersistentVolumes
    correct: false
  - text: Container images
    correct: false
  - text: Node operating systems
    correct: false
  explanation: etcd stores the API objects. Volume contents and images need separate backups.
- id_key: clusterops-q9
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: A namespace should reject pods that run as root or keep all capabilities. Which built-in feature does this?
  options:
  - text: NetworkPolicy
    correct: false
  - text: Pod Security Admission with enforce=restricted on the namespace
    correct: true
  - text: ResourceQuota
    correct: false
  - text: PodDisruptionBudget
    correct: false
  explanation: Labeling the namespace with the restricted Pod Security Standard makes the API server reject non-compliant pods.
- id_key: interviewpre-q1
  type: mcq
  difficulty: beginner
  points: 1
  prompt: Which component is the only one that talks to etcd directly?
  options:
  - text: kubelet
    correct: false
  - text: kube-apiserver
    correct: true
  - text: kube-scheduler
    correct: false
  - text: kube-proxy
    correct: false
  explanation: Every other component goes through the API server.
- id_key: interviewpre-q2
  type: mcq
  difficulty: beginner
  points: 1
  prompt: You deleted a pod that belongs to a Deployment with 3 replicas. What happens?
  options:
  - text: The Deployment now has 2 replicas
    correct: false
  - text: The ReplicaSet creates a replacement pod to get back to 3
    correct: true
  - text: The Deployment is deleted too
    correct: false
  - text: The node restarts
    correct: false
  explanation: The desired state is still 3, so the controller recreates the missing pod.
- id_key: interviewpre-q3
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: New pods of a rollout are Running but never get traffic, and the rollout does not progress. What is the most likely reason?
  options:
  - text: The readiness probe is failing
    correct: true
  - text: The liveness probe is missing
    correct: false
  - text: The Service type is ClusterIP
    correct: false
  - text: The image is too small
    correct: false
  explanation: Pods that never become ready are not added to endpoints and do not count as available, so the rollout waits.
- id_key: interviewpre-q4
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: Which workload gives each replica a stable name and its own PersistentVolumeClaim?
  options:
  - text: Deployment
    correct: false
  - text: DaemonSet
    correct: false
  - text: StatefulSet
    correct: true
  - text: Job
    correct: false
  explanation: StatefulSets use volumeClaimTemplates and ordinal names.
- id_key: interviewpre-q5
  type: mcq
  difficulty: beginner
  points: 1
  prompt: What is the full DNS name of Service api in namespace prod?
  options:
  - text: api.prod.svc.cluster.local
    correct: true
  - text: prod.api.cluster.local
    correct: false
  - text: api.svc.prod
    correct: false
  - text: api.cluster.prod.local
    correct: false
  explanation: <service>.<namespace>.svc.<cluster-domain>, usually cluster.local.
- id_key: interviewpre-q6
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: A container's CPU usage goes above its CPU limit. What happens?
  options:
  - text: It is OOMKilled
    correct: false
  - text: It is throttled
    correct: true
  - text: It is moved to another node
    correct: false
  - text: Nothing
    correct: false
  explanation: CPU is compressible and gets throttled; memory is not and gets OOMKilled.
- id_key: interviewpre-q7
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: Which is true about Kubernetes Secrets by default?
  options:
  - text: They are encrypted with a cluster key
    correct: false
  - text: They are base64-encoded and must be protected with RBAC and encryption at rest
    correct: true
  - text: They cannot be read once created
    correct: false
  - text: They are stored only on nodes, not in etcd
    correct: false
  explanation: base64 is encoding. Restrict access and enable encryption at rest.
- id_key: interviewpre-q8
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: A PVC with storageClassName fast-ssd stays Pending in a cluster without that StorageClass. What is the fix?
  options:
  - text: Edit storageClassName on the existing PVC
    correct: false
  - text: Recreate the PVC with an existing class (or "" to bind a pre-created PV), since the field is immutable
    correct: true
  - text: Restart the kubelet
    correct: false
  - text: Add a toleration
    correct: false
  explanation: PVC classes cannot be changed after creation.
- id_key: interviewpre-q9
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: What does a taint with effect NoExecute do to running pods that do not tolerate it?
  options:
  - text: Nothing
    correct: false
  - text: Evicts them
    correct: true
  - text: Restarts their containers
    correct: false
  - text: Lowers their priority
    correct: false
  explanation: NoExecute both blocks scheduling and evicts non-tolerating pods.
- id_key: interviewpre-q10
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: An Ingress has no ADDRESS and routes nothing. What is most likely missing?
  options:
  - text: An ingress controller, or the correct ingressClassName
    correct: true
  - text: A StatefulSet
    correct: false
  - text: A ConfigMap
    correct: false
  - text: A PodDisruptionBudget
    correct: false
  explanation: Ingress objects are only rules; a controller implements them.
- id_key: interviewpre-q11
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: What is the purpose of a PodDisruptionBudget?
  options:
  - text: Limit how many pods of an app voluntary disruptions (drains, upgrades) may take down at once
    correct: true
  - text: Limit CPU usage
    correct: false
  - text: Prevent node crashes
    correct: false
  - text: Schedule pods on specific nodes
    correct: false
  explanation: PDBs protect availability during planned maintenance.
- id_key: interviewpre-q12
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: Why run 3 etcd members instead of 2?
  options:
  - text: 3 members can lose one and keep quorum; 2 members cannot lose any
    correct: true
  - text: etcd cannot run with 2 members at all
    correct: false
  - text: Reads are 3x faster
    correct: false
  - text: kubeadm requires exactly 3
    correct: false
  explanation: Quorum is a majority, floor(n/2)+1.
- id_key: interviewpre-q13
  type: mcq
  difficulty: advanced
  points: 1
  prompt: What is the correct upgrade path from 1.30 to 1.32 on a kubeadm cluster?
  options:
  - text: 1.30 → 1.32 in one step, workers first
    correct: false
  - text: 1.30 → 1.31 → 1.32, control plane first then workers at each step
    correct: true
  - text: Upgrade only the kubelets
    correct: false
  - text: Reinstall the cluster on 1.32
    correct: false
  explanation: One minor version at a time, and kubelets must never be newer than the API server.
- id_key: interviewpre-q14
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: An HPA shows TARGETS <unknown>. Which two things should you check?
  options:
  - text: That metrics-server is installed and the pods have CPU requests
    correct: true
  - text: That the Service is NodePort and the image is small
    correct: false
  - text: That etcd has 3 members and Helm is installed
    correct: false
  - text: That the namespace has a ResourceQuota and a PDB
    correct: false
  explanation: The HPA needs usage metrics and computes utilization against requests.
- id_key: interviewpre-q15
  type: mcq
  difficulty: advanced
  points: 1
  prompt: A team needs to read pods and logs in namespace team-a only. Which RBAC setup is right?
  options:
  - text: ClusterRoleBinding to cluster-admin
    correct: false
  - text: A Role with get/list/watch on pods and pods/log in team-a, bound with a RoleBinding in team-a
    correct: true
  - text: A ClusterRole bound with a ClusterRoleBinding for all namespaces
    correct: false
  - text: Give them the kubeadm admin.conf
    correct: false
  explanation: Least privilege, scoped to one namespace.
---
