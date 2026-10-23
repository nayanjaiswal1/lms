---
kind: quiz
id_key: k8s/revision-1/quiz
course: fast-kubernetes
section: revision-1
section_title: Revision & Test 1
section_position: 4
title: 'Test 1: Foundations'
position: 1
estimated_minutes: 50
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
pass_percentage: 70
duration_minutes: 42
questions:
- id_key: basics-q1
  type: mcq
  difficulty: beginner
  points: 1
  prompt: What is the job of the kube-apiserver?
  options:
  - text: It runs containers on each node
    correct: false
  - text: It is the single entry point for every read and write to the cluster state
    correct: true
  - text: It balances network traffic between pods
    correct: false
  - text: It builds container images
    correct: false
  explanation: Every client (kubectl, controllers, the scheduler, kubelets) talks to the API server. It validates requests and is the only component that reads and writes etcd directly.
- id_key: basics-q2
  type: mcq
  difficulty: beginner
  points: 1
  prompt: Which component runs on every worker node and makes sure the pods assigned to that node are running?
  options:
  - text: kube-scheduler
    correct: false
  - text: etcd
    correct: false
  - text: kubelet
    correct: true
  - text: kube-controller-manager
    correct: false
  explanation: The kubelet is the node agent. It watches for pods assigned to its node and asks the container runtime to start and restart their containers.
- id_key: basics-q3
  type: mcq
  difficulty: beginner
  points: 1
  prompt: What does "desired state" mean in Kubernetes?
  options:
  - text: The state the cluster was in when it was first created
    correct: false
  - text: What you declared you want (for example, 3 replicas), which controllers keep comparing with reality and enforcing
    correct: true
  - text: The fastest possible configuration for your app
    correct: false
  - text: A backup of etcd
    correct: false
  explanation: You declare what you want in spec. Controllers run a reconcile loop that compares desired with actual state and acts whenever they differ.
- id_key: basics-q4
  type: mcq
  difficulty: beginner
  points: 1
  prompt: In a manifest, which field is written by Kubernetes rather than by you?
  options:
  - text: spec
    correct: false
  - text: metadata.name
    correct: false
  - text: kind
    correct: false
  - text: status
    correct: true
  explanation: status reports the actual state and is maintained by the cluster. You write apiVersion, kind, metadata and spec.
- id_key: basics-q5
  type: mcq
  difficulty: beginner
  points: 1
  prompt: Which command lists pods in every namespace?
  options:
  - text: kubectl get pods --all
    correct: false
  - text: kubectl get pods -A
    correct: true
  - text: kubectl get pods -n all
    correct: false
  - text: kubectl get namespaces --pods
    correct: false
  explanation: -A is short for --all-namespaces. -n <name> selects one specific namespace.
- id_key: basics-q6
  type: mcq
  difficulty: beginner
  points: 1
  prompt: How does a Service know which pods to send traffic to?
  options:
  - text: By pod name prefix
    correct: false
  - text: By matching its label selector against pod labels
    correct: true
  - text: By creation time
    correct: false
  - text: It sends traffic to every pod in the namespace
    correct: false
  explanation: Selectors match labels. Deployments find their pods and Services find their backends the same way.
- id_key: basics-q7
  type: mcq
  difficulty: beginner
  points: 1
  prompt: What does `kubectl create deployment web --image=nginx --dry-run=client -o yaml` do?
  options:
  - text: Creates the deployment and prints it
    correct: false
  - text: Prints the YAML for the deployment without creating anything in the cluster
    correct: true
  - text: Validates an existing deployment called web
    correct: false
  - text: Deletes the deployment and prints its last YAML
    correct: false
  explanation: --dry-run=client builds the object on your machine only. It is the usual way to generate a starting manifest.
- id_key: basics-q8
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: Which of these objects is cluster-wide, meaning it does not belong to any namespace?
  options:
  - text: Pod
    correct: false
  - text: Service
    correct: false
  - text: Node
    correct: true
  - text: ConfigMap
    correct: false
  explanation: Nodes, PersistentVolumes, Namespaces and StorageClasses are cluster-scoped. `kubectl api-resources --namespaced=false` lists them all.
- id_key: podfundament-q1
  type: mcq
  difficulty: beginner
  points: 1
  prompt: Which statement best describes a pod?
  options:
  - text: A virtual machine that runs one container
    correct: false
  - text: One or more containers that are scheduled together and share an IP address and volumes
    correct: true
  - text: A group of nodes
    correct: false
  - text: A saved copy of a container image
    correct: false
  explanation: A pod is the smallest deployable unit. Its containers share one network namespace (one IP, localhost between them) and can share volumes.
- id_key: podfundament-q2
  type: mcq
  difficulty: beginner
  points: 1
  prompt: A pod stays in CrashLoopBackOff. Which command is the best first step to find out why the app dies?
  options:
  - text: kubectl logs <pod> --previous
    correct: true
  - text: kubectl get nodes
    correct: false
  - text: kubectl delete pod <pod>
    correct: false
  - text: kubectl scale --replicas=0
    correct: false
  explanation: CrashLoopBackOff means the process keeps exiting. The logs of the previous (crashed) container usually show the error.
- id_key: podfundament-q3
  type: mcq
  difficulty: beginner
  points: 1
  prompt: A pod has been Pending for 10 minutes. What does that usually mean?
  options:
  - text: The app inside is crashing
    correct: false
  - text: It has not started yet, often because no node has enough resources or no node matches its scheduling rules
    correct: true
  - text: The pod finished its work successfully
    correct: false
  - text: The pod is being deleted
    correct: false
  explanation: 'Pending means the pod is not running yet. `kubectl describe pod` shows the scheduler''s reason in Events, for example "0/3 nodes are available: insufficient memory".'
- id_key: podfundament-q4
  type: mcq
  difficulty: beginner
  points: 1
  prompt: What is the sidecar pattern?
  options:
  - text: Running two copies of the same app in different pods
    correct: false
  - text: A helper container in the same pod as the main app, for example a log shipper or proxy
    correct: true
  - text: A pod that runs only on the control plane
    correct: false
  - text: A backup node for a failed node
    correct: false
  explanation: A sidecar lives in the same pod so it shares the app's network and volumes.
- id_key: podfundament-q5
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: What happens to data in an emptyDir volume when one container in the pod restarts (but the pod is not deleted)?
  options:
  - text: The data is lost
    correct: false
  - text: The data is kept, because emptyDir lives as long as the pod
    correct: true
  - text: The data is moved to etcd
    correct: false
  - text: The whole pod is recreated
    correct: false
  explanation: emptyDir belongs to the pod, not the container. It survives container restarts and is removed only when the pod is removed from the node.
- id_key: podfundament-q6
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: When do init containers run?
  options:
  - text: In parallel with the app containers
    correct: false
  - text: Before the app containers, one at a time, and each must succeed
    correct: true
  - text: After the app containers exit
    correct: false
  - text: Only when the pod is deleted
    correct: false
  explanation: Init containers run sequentially to completion before any app container starts.
- id_key: podfundament-q7
  type: mcq
  difficulty: beginner
  points: 1
  prompt: Which restartPolicy should a long-running web server use?
  options:
  - text: Never
    correct: false
  - text: OnFailure
    correct: false
  - text: Always
    correct: true
  - text: OnSuccess
    correct: false
  explanation: A server should always come back if it exits. Always is also the default.
- id_key: podfundament-q8
  type: mcq
  difficulty: beginner
  points: 1
  prompt: What does `kubectl port-forward pod/web 9000:80` do?
  options:
  - text: Changes the pod's container port to 9000
    correct: false
  - text: Opens port 9000 on your machine and tunnels it to port 80 of the pod
    correct: true
  - text: Creates a Service on port 9000
    correct: false
  - text: Opens port 9000 on every node
    correct: false
  explanation: port-forward is a temporary tunnel for testing. It creates no Kubernetes object.
- id_key: workloads-q1
  type: mcq
  difficulty: beginner
  points: 1
  prompt: What object does a Deployment create directly to keep the right number of pods running?
  options:
  - text: A StatefulSet
    correct: false
  - text: A ReplicaSet
    correct: true
  - text: A DaemonSet
    correct: false
  - text: A Job
    correct: false
  explanation: Deployment → ReplicaSet → Pods. Each version of the pod template gets its own ReplicaSet.
- id_key: workloads-q2
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: A Deployment with 4 replicas uses RollingUpdate with maxSurge 1 and maxUnavailable 0. What does that guarantee during an update?
  options:
  - text: All 4 pods are replaced at the same moment
    correct: false
  - text: There are always at least 4 ready pods; one extra new pod is started and must be ready before an old one is removed
    correct: true
  - text: Only one pod runs during the update
    correct: false
  - text: The update is paused until you resume it
    correct: false
  explanation: maxUnavailable 0 keeps capacity at 4 ready pods; maxSurge 1 allows one extra pod at a time. This is the safest, slowest setting.
- id_key: workloads-q3
  type: mcq
  difficulty: beginner
  points: 1
  prompt: Which command returns a Deployment to its previous version?
  options:
  - text: kubectl rollout undo deployment/web
    correct: true
  - text: kubectl rollout pause deployment/web
    correct: false
  - text: kubectl rollback web
    correct: false
  - text: kubectl apply --previous -f web.yaml
    correct: false
  explanation: rollout undo switches back to the previous ReplicaSet's template (or a specific one with --to-revision).
- id_key: workloads-q4
  type: mcq
  difficulty: beginner
  points: 1
  prompt: You need a monitoring agent on every node, including nodes added later. Which workload do you use?
  options:
  - text: Deployment
    correct: false
  - text: DaemonSet
    correct: true
  - text: CronJob
    correct: false
  - text: StatefulSet
    correct: false
  explanation: A DaemonSet runs one pod per eligible node and follows nodes as they join and leave.
- id_key: workloads-q5
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: Which feature does a StatefulSet provide that a Deployment does not?
  options:
  - text: Automatic data replication between pods
    correct: false
  - text: Stable pod names (app-0, app-1) and a separate PersistentVolumeClaim per pod
    correct: true
  - text: Running one pod on every node
    correct: false
  - text: Automatic scaling based on CPU
    correct: false
  explanation: StatefulSets give identity and per-pod storage. Replication between members is the application's own job.
- id_key: workloads-q6
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: What is a headless Service?
  options:
  - text: A Service with clusterIP None, whose DNS name returns the pod IPs directly
    correct: true
  - text: A Service without a selector
    correct: false
  - text: A Service that is only reachable from outside the cluster
    correct: false
  - text: A Service without ports
    correct: false
  explanation: Headless Services skip the virtual IP. StatefulSets use them so each pod gets its own DNS name, like web-0.nginx.
- id_key: workloads-q7
  type: mcq
  difficulty: beginner
  points: 1
  prompt: A Job has completions 5 and parallelism 5. What happens?
  options:
  - text: 5 pods run at the same time, and the Job is complete when all 5 succeed
    correct: true
  - text: 1 pod runs 5 times in a row
    correct: false
  - text: 25 pods are created
    correct: false
  - text: The pods run forever
    correct: false
  explanation: parallelism is how many run at once; completions is how many successes are needed.
- id_key: workloads-q8
  type: mcq
  difficulty: beginner
  points: 1
  prompt: What does the cron schedule `0 */6 * * *` mean?
  options:
  - text: Every 6 minutes
    correct: false
  - text: At minute 0 of every 6th hour (00:00, 06:00, 12:00, 18:00)
    correct: true
  - text: On the 6th day of every month
    correct: false
  - text: Every day at 06:00 only
    correct: false
  explanation: The second field is the hour. */6 means every 6 hours; the first field 0 means at minute 0.
- id_key: workloads-q9
  type: mcq
  difficulty: intermediate
  points: 1
  prompt: You changed a ConfigMap that a Deployment reads as environment variables. How do you make the running pods pick up the new values?
  options:
  - text: They update automatically within seconds
    correct: false
  - text: Run kubectl rollout restart deployment/<name> to replace the pods
    correct: true
  - text: Run kubectl rollout undo
    correct: false
  - text: Delete the ConfigMap
    correct: false
  explanation: Environment variables are read only when a container starts. A rollout restart replaces pods gradually so they read the new values.
---
