---
kind: lesson
id_key: interview-prep-45/note-kubernetes-architecture-and-kubectl
course: interview-prep-45
section: backend-apis
section_title: "APIs, Security & Deployment"
section_position: 11
section_group: "Backend"
title: "Notes: Kubernetes Architecture and kubectl"
position: 42
estimated_minutes: 25
source:
    - devops/kubernetes.md
    - devops/devops 1.md
---

Pods, Deployments, Services, namespaces and DaemonSets are taught hands-on in the 100-days-of-devops course (pods, deployments and rollouts, services/endpoints/FQDN, namespaces, probes, DaemonSets, scheduling and taints). This lesson is the interview recall layer: cluster components, ways to create a cluster, node maintenance, a kubectl cheat sheet, and the gaps those days leave.

## Cluster architecture

**Control plane:** API Server (front door for every kubectl call), etcd (the cluster state store), Scheduler (places pods on nodes), Controller Manager (reconciles actual state toward desired state).

**Worker node:** kubelet (runs pods on the node), kube-proxy (service networking rules), container runtime (containerd or CRI-O).

```knowledge-check
{ "questions": [
    { "id": "backend-apis-n42-arch-q1", "type": "mcq",
      "prompt": "Which component stores all cluster state?",
      "options": [
        {"id":"a","text":"kubelet"},
        {"id":"b","text":"etcd"},
        {"id":"c","text":"kube-proxy"},
        {"id":"d","text":"Scheduler"}
      ], "correct": "b",
      "explanation": "etcd is the key-value store behind the API server." },
    { "id": "backend-apis-n42-arch-q2", "type": "mcq",
      "prompt": "Which component decides which node a new pod runs on?",
      "options": [
        {"id":"a","text":"Scheduler"},
        {"id":"b","text":"kubelet"},
        {"id":"c","text":"containerd"},
        {"id":"d","text":"Controller Manager"}
      ], "correct": "a",
      "explanation": "The Scheduler assigns pods to nodes; the kubelet then runs them." }
] }
```

## Creating a cluster

```bash
kind create cluster --name my-cluster
minikube start --driver=docker
```

Multi-node kind (control plane plus 2 workers), applied with `kind create cluster --config config.yaml`:

```yaml
kind: Cluster
apiVersion: kind.x-k8s.io/v1alpha4
nodes:
  - role: control-plane
  - role: worker
  - role: worker
```

Switch between clusters:

```bash
kubectl config get-contexts
kubectl config use-context kind-my-cluster
kubectl config view
```

Managed (EKS) and self-built (kubeadm):

```bash
eksctl create cluster --name my-cluster --region ap-south-1 \
  --nodegroup-name workers --node-type t3.medium --nodes 2

# kubeadm
kubeadm init --pod-network-cidr=10.244.0.0/16
mkdir -p $HOME/.kube && sudo cp /etc/kubernetes/admin.conf $HOME/.kube/config
# apply the Flannel CNI manifest, then on each worker:
kubeadm join <master-ip>:6443 --token <token> --discovery-token-ca-cert-hash sha256:<hash>
```

```knowledge-check
{ "questions": [
    { "id": "backend-apis-n42-create-q1", "type": "mcq",
      "prompt": "After `kubeadm init`, why must you install a CNI such as Flannel?",
      "options": [
        {"id":"a","text":"Pods need a network plugin to communicate; nodes stay NotReady without one"},
        {"id":"b","text":"It installs kubectl"},
        {"id":"c","text":"It generates the join token"},
        {"id":"d","text":"It creates etcd"}
      ], "correct": "a",
      "explanation": "kubeadm does not ship a pod network; the CNI provides it." },
    { "id": "backend-apis-n42-create-q2", "type": "mcq",
      "prompt": "Which command switches kubectl to a different cluster?",
      "options": [
        {"id":"a","text":"kubectl config use-context <name>"},
        {"id":"b","text":"kubectl switch <name>"},
        {"id":"c","text":"kubectl get-contexts <name>"},
        {"id":"d","text":"kubectl cluster set <name>"}
      ], "correct": "a",
      "explanation": "Contexts bundle cluster, user and namespace; use-context selects one." }
] }
```

## Node maintenance

```bash
kubectl get nodes
kubectl describe node <node>
kubectl cordon <node>                       # stop scheduling new pods
kubectl drain <node> --ignore-daemonsets    # evict pods safely
kubectl uncordon <node>                     # resume scheduling
kubectl top nodes                           # resource usage (needs metrics-server)
kubectl top pods
```

`cordon` blocks new pods only; `drain` also evicts existing ones (DaemonSet pods are skipped via `--ignore-daemonsets`).

```knowledge-check
{ "questions": [
    { "id": "backend-apis-n42-node-q1", "type": "mcq",
      "prompt": "You must patch a node. What is the safe sequence?",
      "options": [
        {"id":"a","text":"drain --ignore-daemonsets, patch and reboot, then uncordon"},
        {"id":"b","text":"delete the node object, then reboot"},
        {"id":"c","text":"uncordon, then patch"},
        {"id":"d","text":"scale replicas to 0"}
      ], "correct": "a",
      "explanation": "Drain evicts workloads gracefully, you patch, then uncordon returns the node to service." }
] }
```

## Namespaces and deployments with kubectl

```bash
kubectl get namespaces
kubectl create namespace dev
kubectl config set-context --current --namespace=dev

kubectl apply -f deployment.yaml
kubectl get deployments
kubectl scale deployment my-app --replicas=5
kubectl set image deploy/my-app my-app=my-app:1.9.1
kubectl rollout status deploy/my-app
kubectl rollout history deploy/my-app
kubectl rollout undo deploy/my-app
```

A Deployment manages a ReplicaSet and performs a traffic-aware rolling update. Minimal Deployment:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: nginx-deploy
  labels:
    env: demo
spec:
  replicas: 3
  selector:
    matchLabels:
      env: demo
  template:
    metadata:
      labels:
        env: demo
    spec:
      containers:
        - name: nginx
          image: nginx:latest
```

```knowledge-check
{ "questions": [
    { "id": "backend-apis-n42-deploy-q1", "type": "mcq",
      "prompt": "A rollout to 1.9.1 breaks production. Which command restores the previous version?",
      "options": [
        {"id":"a","text":"kubectl rollout undo deploy/my-app"},
        {"id":"b","text":"kubectl delete namespace dev"},
        {"id":"c","text":"kubectl uncordon"},
        {"id":"d","text":"kubectl cordon"}
      ], "correct": "a",
      "explanation": "rollout undo returns the Deployment to its previous ReplicaSet revision." }
] }
```

## Pods, imperative vs declarative, `1/1`

```bash
kubectl get pods -A
kubectl get pods -o wide
kubectl logs -f <pod>
kubectl exec -it <pod> -- /bin/sh
kubectl describe pod <pod>
kubectl edit pod <pod>
kubectl delete pod <pod>
kubectl explain pod
```

Imperative creates directly; declarative applies a file. Generate YAML without creating anything:

```bash
kubectl run nginx-pod --image=nginx:latest
kubectl run nginx-pod --image=nginx:latest --dry-run=client -o yaml > sample.yaml
kubectl apply -f sample.yaml
```

```yaml
apiVersion: v1
kind: Pod
metadata:
  name: nginx-pod
spec:
  containers:
    - name: nginx-container
      image: nginx:latest
```

In `kubectl get pods`, `1/1` in READY means ready containers over total containers in the pod.

```knowledge-check
{ "questions": [
    { "id": "backend-apis-n42-pods-q1", "type": "mcq",
      "prompt": "What does READY `1/2` mean for a pod?",
      "options": [
        {"id":"a","text":"One of its two containers is ready"},
        {"id":"b","text":"One of two replicas exists"},
        {"id":"c","text":"One restart out of two allowed"},
        {"id":"d","text":"One node out of two"}
      ], "correct": "a",
      "explanation": "READY is ready containers / total containers in that pod." },
    { "id": "backend-apis-n42-pods-q2", "type": "mcq",
      "prompt": "How do you generate a pod manifest without creating the pod?",
      "options": [
        {"id":"a","text":"kubectl run ... --dry-run=client -o yaml"},
        {"id":"b","text":"kubectl explain pod"},
        {"id":"c","text":"kubectl top pods"},
        {"id":"d","text":"kubectl edit pod"}
      ], "correct": "a",
      "explanation": "Dry-run client side with YAML output prints the object without sending it." }
] }
```

## Key objects and Services

| Object | Purpose |
| --- | --- |
| Pod | Smallest deployable unit (one or more containers) |
| Deployment | Replicas plus rolling updates |
| Service | Stable endpoint for changing pod IPs |
| ConfigMap | Non-secret configuration |
| Secret | Sensitive data (base64-encoded, not encrypted by default) |
| Ingress | HTTP routing into the cluster |
| HPA | Autoscale pods on metrics |
| DaemonSet | One pod per node |

Pod IPs change when pods restart, so a Service gives a stable address. Service types: **ClusterIP** (default, internal only), **NodePort** (opens a port on every node), **LoadBalancer** (cloud load balancer). Port fields: `port` is the Service port, `targetPort` the container port, `nodePort` the node-level port.

```bash
kubectl get endpoints         # or: kubectl get ep
kubectl expose deploy/nginx-demo --name=svc-demo --port 80 -n demo
```

DNS across namespaces uses `<service>.<namespace>.svc.cluster.local`; pods get search domains in `/etc/resolv.conf`, so short names work inside the same namespace.

```knowledge-check
{ "questions": [
    { "id": "backend-apis-n42-svc-q1", "type": "mcq",
      "prompt": "Which Service type is the default and reachable only inside the cluster?",
      "options": [
        {"id":"a","text":"ClusterIP"},
        {"id":"b","text":"NodePort"},
        {"id":"c","text":"LoadBalancer"},
        {"id":"d","text":"ExternalName"}
      ], "correct": "a",
      "explanation": "ClusterIP is the default and internal-only." },
    { "id": "backend-apis-n42-svc-q2", "type": "mcq",
      "prompt": "A pod in namespace `web` needs service `db` in namespace `data`. Which name works?",
      "options": [
        {"id":"a","text":"db.data.svc.cluster.local"},
        {"id":"b","text":"db.web.svc.cluster.local"},
        {"id":"c","text":"data.db.local"},
        {"id":"d","text":"db"}
      ], "correct": "a",
      "explanation": "The short name resolves only in the same namespace; cross-namespace needs service.namespace." }
] }
```

## DaemonSet supplement

A DaemonSet runs one pod per node: new nodes get one automatically, removed nodes' pods are garbage-collected. Use cases: log shippers (Fluentd, Filebeat), monitoring agents (Node Exporter, Datadog), CNI plugins (Calico, Flannel), storage daemons (Ceph, Gluster).

```yaml
apiVersion: apps/v1
kind: DaemonSet
metadata:
  name: log-collector
  namespace: kube-system
spec:
  selector:
    matchLabels:
      app: log-collector
  updateStrategy:
    type: RollingUpdate
    rollingUpdate:
      maxUnavailable: 1
  template:
    metadata:
      labels:
        app: log-collector
    spec:
      nodeSelector:
        disktype: ssd
      tolerations:
        - key: node-role.kubernetes.io/control-plane
          operator: Exists
          effect: NoSchedule
      containers:
        - name: fluentd
          image: fluentd:v1.14
          resources:
            limits:
              memory: 200Mi
              cpu: 100m
          volumeMounts:
            - name: varlog
              mountPath: /var/log
      volumes:
        - name: varlog
          hostPath:
            path: /var/log
```

```bash
kubectl get daemonset -n kube-system
kubectl describe daemonset log-collector -n kube-system
kubectl rollout status daemonset/log-collector -n kube-system
kubectl rollout undo daemonset/log-collector -n kube-system
```

| | DaemonSet | Deployment |
| --- | --- | --- |
| Pod count | One per (matching) node | Fixed replica count |
| Scheduling | Follows nodes | Scheduler picks nodes |
| Typical use | Node-level agents | Stateless apps |

Tolerations let node-level pods such as `kube-proxy` and CNI run on tainted nodes (for example the control plane).

```knowledge-check
{ "questions": [
    { "id": "backend-apis-n42-ds-q1", "type": "mcq",
      "prompt": "Why does a log-collector DaemonSet need a toleration for the control-plane taint?",
      "options": [
        {"id":"a","text":"Control-plane nodes are tainted NoSchedule, and without it no log pod runs there"},
        {"id":"b","text":"Tolerations raise CPU limits"},
        {"id":"c","text":"It selects SSD disks"},
        {"id":"d","text":"It enables rollouts"}
      ], "correct": "a",
      "explanation": "Taints repel pods; a matching toleration lets the DaemonSet pod schedule onto those nodes." }
] }
```

## Interview angle and activity log

EigenAlign-style answer for "how did you run multi-tenant workloads on Kubernetes": a multi-tenant deployment with liveness and readiness probes per service; a GitLab CI pipeline validate -> test -> build -> push -> deploy; node affinity for tenant isolation; resource quotas per namespace so one tenant cannot starve others.

Hands-on log from the notes: K8s fundamentals, TLP, Helm validation, ArgoCD and Jenkins for CD, GitOps, Kustomize, rolling updates, containerd, and a single-node cluster created. Diagrams referenced in the original notes (control plane, imperative vs declarative) were images and are not reproduced here.

```knowledge-check
{ "questions": [
    { "id": "backend-apis-n42-interview-q1", "type": "mcq",
      "prompt": "Which Kubernetes feature stops one tenant's namespace from consuming all cluster resources?",
      "options": [
        {"id":"a","text":"ResourceQuota per namespace"},
        {"id":"b","text":"A bigger node"},
        {"id":"c","text":"A readiness probe"},
        {"id":"d","text":"An Ingress"}
      ], "correct": "a",
      "explanation": "ResourceQuota caps aggregate CPU, memory and object counts per namespace." }
] }
```

## Key takeaways

- Control plane: API server, etcd, scheduler, controller manager. Worker: kubelet, kube-proxy, runtime.
- Create clusters with kind, minikube, eksctl or kubeadm (plus a CNI); switch with contexts.
- Maintain nodes with cordon, drain `--ignore-daemonsets`, uncordon; inspect with `kubectl top`.
- Prefer declarative `apply -f`; use `--dry-run=client -o yaml` to scaffold; `rollout undo` to recover.
- Services give stable addressing; ClusterIP default; cross-namespace DNS via `svc.namespace.svc.cluster.local`.
- DaemonSets are one-per-node with tolerations for tainted nodes.
