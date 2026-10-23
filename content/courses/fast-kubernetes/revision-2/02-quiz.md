---
kind: quiz
id_key: k8s/revision-2/quiz
course: fast-kubernetes
section: revision-2
section_title: Revision & Test 2
section_position: 9
title: 'Test 2: Networking, Config, Storage and Scheduling'
position: 1
estimated_minutes: 60
source:
- K8s-Service-App.md
- K8s-Ingress.md
- K8s-Configmap.md
- K8s-Secret.md
- K8s-PersistantVolume.md
- K8s-Liveness-App.md
- K8s-Node-Affinity.md
- K8s-Taint-Toleration.md
pass_percentage: 70
duration_minutes: 51
questions:
- id_key: networking-q1
  type: mcq
  difficulty: beginner
  points: 1
  prompt: What is the main job of a Service?
  options:
  - text: To build container images
    correct: false
  - text: To give a changing group of pods one stable IP address and DNS name
    correct: true
  - text: To store configuration files
    correct: false
  - text: To schedule pods on nodes
    correct: false
  explanation: Pods come and go with new IPs. A Service selects them by label and gives clients a fixed address.
- id_key: networking-q2
  type: mcq
  difficulty: beginner
  points: 1
  prompt: Which Service type is the default?
  options:
  - text: NodePort
    correct: false
  - text: LoadBalancer
    correct: false
  - text: ClusterIP
    correct: true
  - text: ExternalName
    correct: false
  explanation: ClusterIP is the default and is only reachable inside the cluster.
- id_key: networking-q3
  type: mcq
  difficulty: beginner
  points: 1
  prompt: What port range does Kubernetes use for NodePort by default?
  options:
  - text: 1–1024
    correct: false
  - text: 8000–9000
    correct: false
  - text: 30000–32767
    correct: true
  - text: Any port
    correct: false
  explanation: NodePorts are allocated from 30000–32767 unless the cluster is configured otherwise.
- id_key: networking-q4
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: A pod in namespace `shop` calls `http://payments`. The payments Service is in namespace `billing`. What happens?
  options:
  - text: It works, because DNS searches all namespaces
    correct: false
  - text: It fails to resolve; the pod must use payments.billing (or the full name)
    correct: true
  - text: It reaches a random Service called payments
    correct: false
  - text: Kubernetes blocks cross-namespace calls
    correct: false
  explanation: Short names resolve within the caller's own namespace. Use <service>.<namespace> across namespaces.
- id_key: networking-q5
  type: mcq
  difficulty: beginner
  points: 1
  prompt: What must be running in the cluster for Ingress rules to route real traffic?
  options:
  - text: An ingress controller
    correct: true
  - text: A DaemonSet named ingress
    correct: false
  - text: CoreDNS only
    correct: false
  - text: A StatefulSet for each backend
    correct: false
  explanation: Ingress objects are only rules. An ingress controller (Traefik, HAProxy, a cloud controller, ...) reads them and routes traffic.
- id_key: networking-q6
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: Which Ingress rule sends every URL of shop.com to the Service shop-svc?
  options:
  - text: host shop.com, path /, pathType Prefix, backend shop-svc
    correct: true
  - text: host shop.com, path /*, pathType Exact, backend shop-svc
    correct: false
  - text: host *, path shop.com, backend shop-svc
    correct: false
  - text: host shop-svc, path /, backend shop.com
    correct: false
  explanation: Prefix / matches every path. Exact would only match the literal path.
- id_key: networking-q7
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: In Gateway API, which object defines the routing rules that attach to a Gateway?
  options:
  - text: GatewayClass
    correct: false
  - text: HTTPRoute
    correct: true
  - text: IngressClass
    correct: false
  - text: EndpointSlice
    correct: false
  explanation: GatewayClass picks the implementation, Gateway is the entry point, and HTTPRoute holds the rules.
- id_key: networking-q8
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: Without any NetworkPolicy, what traffic between pods is allowed?
  options:
  - text: None
    correct: false
  - text: Only traffic within one namespace
    correct: false
  - text: All pod-to-pod traffic in the cluster
    correct: true
  - text: Only traffic through Services
    correct: false
  explanation: Kubernetes networking is open by default. NetworkPolicies (enforced by the network plugin) restrict it.
- id_key: configsecret-q1
  type: mcq
  difficulty: beginner
  points: 1
  prompt: Which object should hold a feature setting like LOG_LEVEL=debug?
  options:
  - text: Secret
    correct: false
  - text: ConfigMap
    correct: true
  - text: PersistentVolume
    correct: false
  - text: Service
    correct: false
  explanation: Non-sensitive settings belong in a ConfigMap. Secrets are for passwords, tokens and keys.
- id_key: configsecret-q2
  type: mcq
  difficulty: beginner
  points: 1
  prompt: What are the two ways a pod can consume a ConfigMap or Secret?
  options:
  - text: As environment variables or as files in a mounted volume
    correct: true
  - text: As a Service or as an Ingress
    correct: false
  - text: As a label or as an annotation
    correct: false
  - text: Only through the Kubernetes API from inside the app
    correct: false
  explanation: env/envFrom for variables, and a configMap/secret volume for files.
- id_key: configsecret-q3
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: A ConfigMap is mounted as a volume (without subPath). You change one of its values. What happens to the file in the running pod?
  options:
  - text: It never changes
    correct: false
  - text: It is updated automatically after a short delay
    correct: true
  - text: The pod is restarted automatically
    correct: false
  - text: The file is deleted
    correct: false
  explanation: The kubelet refreshes mounted ConfigMap files, usually within a minute. Environment variables and subPath mounts do not update.
- id_key: configsecret-q4
  type: mcq
  difficulty: beginner
  points: 1
  prompt: How are values stored in the `data` field of a Secret?
  options:
  - text: Encrypted with AES
    correct: false
  - text: Base64-encoded, which anyone with read access can decode
    correct: true
  - text: Hashed, so they cannot be read back
    correct: false
  - text: As plain text
    correct: false
  explanation: base64 is just encoding. Protect Secrets with RBAC, encryption at rest, and external secret tools.
- id_key: configsecret-q5
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: A pod references a ConfigMap key that does not exist, and the reference is not optional. What happens?
  options:
  - text: The variable is set to an empty string
    correct: false
  - text: The container does not start (CreateContainerConfigError)
    correct: true
  - text: Kubernetes creates the key with a default value
    correct: false
  - text: The pod runs on a different node
    correct: false
  explanation: Missing required config keeps the container from starting. Mark the reference optional true if it may be absent.
- id_key: configsecret-q6
  type: mcq
  difficulty: beginner
  points: 1
  prompt: Which Secret type lets the kubelet pull images from a private registry?
  options:
  - text: kubernetes.io/tls
    correct: false
  - text: kubernetes.io/dockerconfigjson, referenced in imagePullSecrets
    correct: true
  - text: Opaque, referenced in envFrom
    correct: false
  - text: kubernetes.io/service-account-token
    correct: false
  explanation: Create it with kubectl create secret docker-registry and list it under imagePullSecrets in the pod spec.
- id_key: configsecret-q7
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: What is a safe way to keep Secret definitions in Git?
  options:
  - text: Commit the Secret YAML with base64 values
    correct: false
  - text: Use Sealed Secrets, SOPS, or the External Secrets Operator with a vault
    correct: true
  - text: Put passwords in a ConfigMap instead
    correct: false
  - text: Rename the file to .secret.yaml
    correct: false
  explanation: These tools keep only encrypted data or references in Git; the real values are decrypted or fetched inside the cluster.
- id_key: storage-q1
  type: mcq
  difficulty: beginner
  points: 1
  prompt: Which object does a pod reference to use persistent storage?
  options:
  - text: The PersistentVolume, by name
    correct: false
  - text: The PersistentVolumeClaim, by name
    correct: true
  - text: The StorageClass
    correct: false
  - text: The node's disk path
    correct: false
  explanation: Pods reference claims. The claim is bound to a PV, which hides the storage details.
- id_key: storage-q2
  type: mcq
  difficulty: beginner
  points: 1
  prompt: Which of these is namespaced?
  options:
  - text: PersistentVolume
    correct: false
  - text: StorageClass
    correct: false
  - text: PersistentVolumeClaim
    correct: true
  - text: Node
    correct: false
  explanation: PVCs live in a namespace next to the pods that use them. PVs and StorageClasses are cluster-wide.
- id_key: storage-q3
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: A PVC stays Pending and no StorageClass provisioner exists. Which is a likely cause?
  options:
  - text: No PV offers enough capacity with a matching access mode and storage class
    correct: true
  - text: The pod has too many containers
    correct: false
  - text: The namespace has no Service
    correct: false
  - text: The PVC name is too long
    correct: false
  explanation: Static binding needs a PV that satisfies size, access mode, class, and any label selector.
- id_key: storage-q4
  type: mcq
  difficulty: beginner
  points: 1
  prompt: Which access mode lets pods on several nodes write to the same volume?
  options:
  - text: ReadWriteOnce
    correct: false
  - text: ReadOnlyMany
    correct: false
  - text: ReadWriteMany
    correct: true
  - text: ReadWriteOncePod
    correct: false
  explanation: RWX allows read-write from many nodes; the backend (for example NFS) must support it.
- id_key: storage-q5
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: What does the Retain reclaim policy do when the PVC is deleted?
  options:
  - text: Deletes the disk immediately
    correct: false
  - text: Keeps the PV and its data; the PV becomes Released and must be handled by an admin
    correct: true
  - text: Binds the PV to the next PVC automatically
    correct: false
  - text: Wipes the data but keeps the PV Available
    correct: false
  explanation: Retain protects the data. A Released PV is not reused until an admin cleans it up.
- id_key: storage-q6
  type: mcq
  difficulty: beginner
  points: 1
  prompt: What does a StorageClass enable?
  options:
  - text: Dynamic provisioning, where a PV is created automatically for each matching PVC
    correct: true
  - text: Encryption of Secrets
    correct: false
  - text: Sharing emptyDir between pods
    correct: false
  - text: Faster container startup
    correct: false
  explanation: The StorageClass's provisioner (a CSI driver) creates volumes on demand.
- id_key: storage-q7
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: Can you shrink a PVC from 20Gi to 10Gi by editing it?
  options:
  - text: Yes, always
    correct: false
  - text: No; volumes can only be expanded (if the StorageClass allows it), never shrunk
    correct: true
  - text: Yes, but only for NFS
    correct: false
  - text: Only by deleting the StorageClass
    correct: false
  explanation: allowVolumeExpansion lets you grow a claim. Shrinking is not supported; copy the data to a new, smaller volume instead.
- id_key: scheduling-q1
  type: mcq
  difficulty: beginner
  points: 1
  prompt: What does Kubernetes do when a liveness probe keeps failing?
  options:
  - text: Removes the pod from Service endpoints
    correct: false
  - text: Restarts the container
    correct: true
  - text: Moves the pod to another node
    correct: false
  - text: Nothing
    correct: false
  explanation: Liveness failures restart the container. Readiness failures only remove the pod from endpoints.
- id_key: scheduling-q2
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: During a rolling update, why does a readiness probe make the update safer?
  options:
  - text: It makes images download faster
    correct: false
  - text: New pods only receive traffic, and only count as available, once they report ready
    correct: true
  - text: It prevents old pods from being deleted
    correct: false
  - text: It increases maxSurge
    correct: false
  explanation: Without readiness, a pod is considered ready as soon as its container starts, even if the app cannot serve yet.
- id_key: scheduling-q3
  type: mcq
  difficulty: beginner
  points: 1
  prompt: What does `cpu 500m` mean?
  options:
  - text: 500 CPU cores
    correct: false
  - text: Half of one CPU core
    correct: true
  - text: 500 megabytes
    correct: false
  - text: 500 milliseconds per request
    correct: false
  explanation: m means millicores; 1000m is one core.
- id_key: scheduling-q4
  type: mcq
  difficulty: beginner
  points: 1
  prompt: Which setting does the scheduler use to decide whether a pod fits on a node?
  options:
  - text: Resource limits
    correct: false
  - text: Resource requests
    correct: true
  - text: The image size
    correct: false
  - text: The number of labels
    correct: false
  explanation: Scheduling is based on requests. Limits are enforced later, at runtime.
- id_key: scheduling-q5
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: A node runs out of memory. Pods of which QoS class are evicted first?
  options:
  - text: Guaranteed
    correct: false
  - text: Burstable
    correct: false
  - text: BestEffort
    correct: true
  - text: All at the same time
    correct: false
  explanation: BestEffort pods (no requests or limits) go first, Guaranteed pods last.
- id_key: scheduling-q6
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: What is the difference between required and preferred node affinity?
  options:
  - text: Required must be satisfied or the pod stays Pending; preferred is a wish the scheduler tries to honor
    correct: true
  - text: Required is checked continuously; preferred only once
    correct: false
  - text: Preferred evicts running pods
    correct: false
  - text: There is no difference
    correct: false
  explanation: required... is a hard constraint, preferred... is weighted scoring.
- id_key: scheduling-q7
  type: mcq
  difficulty: beginner
  points: 1
  prompt: Which taint effect also evicts pods that are already running on the node?
  options:
  - text: NoSchedule
    correct: false
  - text: PreferNoSchedule
    correct: false
  - text: NoExecute
    correct: true
  - text: NoRestart
    correct: false
  explanation: NoExecute blocks new pods and evicts running pods without a matching toleration.
- id_key: scheduling-q8
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: You want GPU nodes used only by ML pods, and ML pods to run only on GPU nodes. What do you need?
  options:
  - text: Only a toleration on the ML pods
    correct: false
  - text: A taint on the GPU nodes plus a toleration and node affinity on the ML pods
    correct: true
  - text: Only node affinity on the ML pods
    correct: false
  - text: A DaemonSet for the ML pods
    correct: false
  explanation: The taint keeps other pods off, the toleration lets ML pods on, and node affinity makes ML pods go there.
---
