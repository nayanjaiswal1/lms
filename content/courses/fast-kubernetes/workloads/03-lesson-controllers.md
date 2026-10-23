---
kind: lesson
id_key: k8s/workloads/lesson-controllers
course: fast-kubernetes
section: workloads
section_title: Deployments & Workload Controllers
section_position: 3
title: DaemonSets, StatefulSets, Jobs and CronJobs
position: 2
estimated_minutes: 125
source:
  - K8s-Daemon-Sets.md
  - K8s-Statefulset.md
  - K8s-Job.md
  - K8s-CronJob.md
lab:
  lab_type: terminal
  environment: mindforge/lab-k8s:1.31
  max_duration: 150
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    kubectl cluster-info >/dev/null 2>&1 || { echo "cluster not ready"; exit 1; }
  files:
  - path: daemonset.yaml
    content: |
      apiVersion: apps/v1
      kind: DaemonSet
      metadata:
        name: logdaemonset
        labels:
          app: fluentd-logging
      spec:
        selector:
          matchLabels:
            name: fluentd-elasticsearch
        template:
          metadata:
            labels:
              name: fluentd-elasticsearch
          spec:
            tolerations:
            - key: node-role.kubernetes.io/control-plane
              effect: NoSchedule
            containers:
            - name: fluentd-elasticsearch
              image: quay.io/fluentd_elasticsearch/fluentd:v2.5.2
              resources:
                limits:
                  memory: 200Mi
                requests:
                  cpu: 100m
                  memory: 200Mi
              volumeMounts:
              - name: varlog
                mountPath: /var/log
              - name: varlibdockercontainers
                mountPath: /var/lib/docker/containers
                readOnly: true
            terminationGracePeriodSeconds: 30
            volumes:
            - name: varlog
              hostPath:
                path: /var/log
            - name: varlibdockercontainers
              hostPath:
                path: /var/lib/docker/containers
  - path: node2.yaml
    content: |
      # A simulated worker node. In a real cluster a node joins with `kubeadm join`;
      # here we register a fake one so you can watch the DaemonSet react.
      apiVersion: v1
      kind: Node
      metadata:
        name: node2
        labels:
          kubernetes.io/hostname: node2
          kubernetes.io/os: linux
          type: kwok
        annotations:
          kwok.x-k8s.io/node: fake
      status:
        allocatable:
          cpu: "8"
          memory: 32Gi
          pods: "110"
        capacity:
          cpu: "8"
          memory: 32Gi
          pods: "110"
  - path: pvs.yaml
    content: |
      # This sandbox has no storage provisioner, so we create the disks (PersistentVolumes)
      # up front. On a cloud cluster a StorageClass creates them on demand.
      apiVersion: v1
      kind: PersistentVolume
      metadata:
        name: pv-1
      spec:
        capacity:
          storage: 1Gi
        accessModes: ["ReadWriteOnce"]
        hostPath:
          path: /data/pv-1
      ---
      apiVersion: v1
      kind: PersistentVolume
      metadata:
        name: pv-2
      spec:
        capacity:
          storage: 1Gi
        accessModes: ["ReadWriteOnce"]
        hostPath:
          path: /data/pv-2
      ---
      apiVersion: v1
      kind: PersistentVolume
      metadata:
        name: pv-3
      spec:
        capacity:
          storage: 1Gi
        accessModes: ["ReadWriteOnce"]
        hostPath:
          path: /data/pv-3
      ---
      apiVersion: v1
      kind: PersistentVolume
      metadata:
        name: pv-4
      spec:
        capacity:
          storage: 1Gi
        accessModes: ["ReadWriteOnce"]
        hostPath:
          path: /data/pv-4
  - path: statefulset.yaml
    content: |
      apiVersion: v1
      kind: Service
      metadata:
        name: nginx
        labels:
          app: nginx
      spec:
        ports:
        - port: 80
          name: web
        clusterIP: None
        selector:
          app: nginx
      ---
      apiVersion: apps/v1
      kind: StatefulSet
      metadata:
        name: web
      spec:
        serviceName: nginx
        replicas: 3
        selector:
          matchLabels:
            app: nginx
        template:
          metadata:
            labels:
              app: nginx
          spec:
            containers:
            - name: nginx
              image: nginx:1.27
              ports:
              - containerPort: 80
                name: web
              volumeMounts:
              - name: www
                mountPath: /usr/share/nginx/html
        volumeClaimTemplates:
        - metadata:
            name: www
          spec:
            accessModes: ["ReadWriteOnce"]
            resources:
              requests:
                storage: 512Mi
  - path: job.yaml
    content: |
      apiVersion: batch/v1
      kind: Job
      metadata:
        name: pi
      spec:
        parallelism: 2
        completions: 10
        backoffLimit: 5
        activeDeadlineSeconds: 100
        template:
          spec:
            containers:
            - name: pi
              image: perl:5.40
              command: ["perl", "-Mbignum=bpi", "-wle", "print bpi(2000)"]
            restartPolicy: Never
  - path: cronjob.yaml
    content: |
      apiVersion: batch/v1
      kind: CronJob
      metadata:
        name: hello
      spec:
        schedule: "*/1 * * * *"
        jobTemplate:
          spec:
            template:
              spec:
                containers:
                - name: hello
                  image: busybox:1.36
                  imagePullPolicy: IfNotPresent
                  command:
                  - /bin/sh
                  - -c
                  - date; echo Hello from the Kubernetes cluster
                restartPolicy: OnFailure
  tasks:
  - id_key: create-daemonset
    title: Create the DaemonSet
    points: 10
    is_stateful: true
    description: Apply `daemonset.yaml`. Run `kubectl get daemonset` and `kubectl get pods -o wide`. How many pods are there, and on which node?
    verification_script: |
      #!/bin/bash
      test "$(kubectl get daemonset logdaemonset -o jsonpath='{.status.numberReady}')" = "1"
    hint_context: '`kubectl apply -f daemonset.yaml`'
    explanation_context: The cluster has one node, so the DaemonSet runs exactly one pod. There is no replicas field; the number of nodes decides.
    solution_script: kubectl apply -f daemonset.yaml
  - id_key: add-node
    title: Add a node and watch the DaemonSet follow
    points: 15
    is_stateful: true
    description: Register a second node with `kubectl apply -f node2.yaml`. Wait a few seconds, then check `kubectl get nodes` and `kubectl get pods -o wide` again.
    verification_script: |
      #!/bin/bash
      test "$(kubectl get daemonset logdaemonset -o jsonpath='{.status.numberReady}')" = "2" || exit 1
      kubectl get pods -l name=fluentd-elasticsearch -o jsonpath='{.items[*].spec.nodeName}' | grep -q node2
    hint_context: Apply the node file, then give the DaemonSet controller a few seconds.
    explanation_context: As soon as node2 was Ready, the DaemonSet controller created a pod for it. You did not change the DaemonSet at all.
    solution_script: kubectl apply -f node2.yaml
  - id_key: delete-ds-pod
    title: Delete a DaemonSet pod
    points: 10
    is_stateful: false
    description: Delete the DaemonSet pod that runs on `node2` and check that a new one is created on the same node.
    verification_script: |
      #!/bin/bash
      P=$(kubectl get pods -l name=fluentd-elasticsearch --field-selector spec.nodeName=node2 -o jsonpath='{.items[0].metadata.creationTimestamp}')
      N=$(kubectl get node node2 -o jsonpath='{.metadata.creationTimestamp}')
      test -n "$P" && [ $(( $(date -d "$P" +%s) - $(date -d "$N" +%s) )) -ge 3 ]
    hint_context: '`kubectl get pods -o wide` shows the node of each pod; then `kubectl delete pod <name>`.'
    explanation_context: The DaemonSet saw node2 without its pod and created a new one there.
    solution_script: |
      sleep 4
      kubectl delete $(kubectl get pods -l name=fluentd-elasticsearch --field-selector spec.nodeName=node2 -o name | head -1) --wait=false
  - id_key: create-pvs
    title: Create the disks
    points: 5
    is_stateful: true
    description: Apply `pvs.yaml` and check `kubectl get pv`. All four should be `Available`.
    verification_script: |
      #!/bin/bash
      test "$(kubectl get pv pv-1 pv-2 pv-3 pv-4 --no-headers 2>/dev/null | wc -l)" = "4"
    hint_context: '`kubectl apply -f pvs.yaml`'
    explanation_context: A PersistentVolume is a piece of storage in the cluster. The storage section covers them in detail.
    solution_script: kubectl apply -f pvs.yaml
  - id_key: create-statefulset
    title: Create the StatefulSet
    points: 15
    is_stateful: true
    description: Apply `statefulset.yaml`. Look at the pod names (`kubectl get pods`) and the claims (`kubectl get pvc`). Notice the pattern `web-0`, `web-1`, `web-2` and `www-web-0`, `www-web-1`, `www-web-2`.
    verification_script: |
      #!/bin/bash
      test "$(kubectl get statefulset web -o jsonpath='{.status.readyReplicas}')" = "3" || exit 1
      for i in 0 1 2; do kubectl get pvc www-web-$i -o jsonpath='{.status.phase}' | grep -qx Bound || exit 1; done
      kubectl get svc nginx -o jsonpath='{.spec.clusterIP}' | grep -qx None
    hint_context: '`kubectl apply -f statefulset.yaml`, then `kubectl get pods,pvc`'
    explanation_context: Each pod got a stable numbered name and its own PVC from the volumeClaimTemplate. The headless Service (clusterIP None) gives each pod a DNS name like web-0.nginx.
    solution_script: kubectl apply -f statefulset.yaml
  - id_key: scale-up-sts
    title: Scale up
    points: 10
    is_stateful: true
    description: Scale the StatefulSet `web` to 4 replicas. What is the new pod called?
    verification_script: |
      #!/bin/bash
      kubectl get pod web-3 -o jsonpath='{.status.phase}' | grep -qx Running && kubectl get pvc www-web-3 >/dev/null 2>&1
    hint_context: '`kubectl scale statefulset web --replicas=4`'
    explanation_context: The next number is used (web-3), never a random name, and it gets its own claim www-web-3.
    solution_script: kubectl scale statefulset web --replicas=4
  - id_key: scale-down-keeps-pvc
    title: Scale down and keep the data
    points: 15
    is_stateful: true
    description: Scale `web` down to 2 replicas. Which pods were removed? Now check `kubectl get pvc`. Were any claims deleted?
    verification_script: |
      #!/bin/bash
      ! kubectl get pod web-2 >/dev/null 2>&1 || exit 1
      ! kubectl get pod web-3 >/dev/null 2>&1 || exit 1
      kubectl get pvc www-web-2 www-web-3 >/dev/null 2>&1
    hint_context: Scale the same way. Scaling down removes the highest numbers first.
    explanation_context: web-3 and web-2 were removed (highest first), but their claims still exist. Scale back up and those pods get their old data back.
    solution_script: |
      kubectl scale statefulset web --replicas=2
      for i in $(seq 1 30); do kubectl get pod web-2 >/dev/null 2>&1 || break; sleep 1; done
  - id_key: stable-identity
    title: Delete a pod and check its identity
    points: 15
    is_stateful: false
    description: Delete pod `web-0`. When it comes back, check its name and which claim it uses with `kubectl get pod web-0 -o yaml | grep claimName`.
    verification_script: |
      #!/bin/bash
      S=$(kubectl get statefulset web -o jsonpath='{.metadata.creationTimestamp}')
      P=$(kubectl get pod web-0 -o jsonpath='{.metadata.creationTimestamp}')
      [ $(( $(date -d "$P" +%s) - $(date -d "$S" +%s) )) -ge 3 ] || exit 1
      kubectl get pod web-0 -o jsonpath='{.spec.volumes[?(@.name=="www")].persistentVolumeClaim.claimName}' | grep -qx www-web-0
    hint_context: '`kubectl delete pod web-0`'
    explanation_context: The new pod has the same name (web-0) and reattached the same claim (www-web-0). This stable identity is what databases need.
    solution_script: |
      sleep 3
      kubectl delete pod web-0 --wait=false
  - id_key: run-job
    title: Run a Job to completion
    points: 15
    is_stateful: true
    description: Apply `job.yaml`, then watch it with `kubectl get jobs -w` (Ctrl+C to stop) and `kubectl get pods`. Wait until COMPLETIONS shows `10/10`.
    verification_script: |
      #!/bin/bash
      test "$(kubectl get job pi -o jsonpath='{.status.succeeded}')" = "10"
    hint_context: '`kubectl apply -f job.yaml`'
    explanation_context: The Job ran at most 2 pods at a time (parallelism) until 10 had succeeded (completions). Finished pods stay in Completed state so you can read their logs.
    solution_script: kubectl apply -f job.yaml
  - id_key: create-job-imperative
    title: Create a Job with one command
    points: 10
    is_stateful: false
    description: Create a Job called `hello` from `busybox:1.36` that runs `echo hello`, using `kubectl create job`. Check that it completes.
    verification_script: |
      #!/bin/bash
      kubectl get job hello -o jsonpath='{.spec.template.spec.containers[0].image} {.status.succeeded}' | grep -qx 'busybox:1.36 1'
    hint_context: '`kubectl create job <name> --image=<image> -- <command>`. Everything after `--` is the command.'
    explanation_context: '`kubectl create job hello --image=busybox:1.36 -- echo hello` builds a Job that needs one successful run and uses restartPolicy Never.'
    solution_script: kubectl create job hello --image=busybox:1.36 -- echo hello
  - id_key: job-ttl
    title: Clean up finished Jobs automatically
    points: 15
    is_stateful: false
    description: |
      Write `cleanup-job.yaml` for a Job named `cleanup` (image `busybox:1.36`, command `["sh", "-c", "echo done"]`, restartPolicy `Never`) that deletes itself **300 seconds** after it finishes. Apply it.
    verification_script: |
      #!/bin/bash
      kubectl get job cleanup -o jsonpath='{.spec.ttlSecondsAfterFinished}' 2>/dev/null | grep -qx 300
    hint_context: The field is `ttlSecondsAfterFinished`, directly under the Job's `spec`.
    explanation_context: The TTL controller deletes the Job and its pods once the TTL has passed after completion, so finished Jobs do not pile up.
    solution_script: |
      cat > cleanup-job.yaml <<'Y'
      apiVersion: batch/v1
      kind: Job
      metadata:
        name: cleanup
      spec:
        ttlSecondsAfterFinished: 300
        template:
          spec:
            restartPolicy: Never
            containers:
            - name: cleanup
              image: busybox:1.36
              command: ["sh", "-c", "echo done"]
      Y
      kubectl apply -f cleanup-job.yaml
  - id_key: create-cronjob
    title: Create a CronJob
    points: 10
    is_stateful: true
    description: Apply `cronjob.yaml`, then run `kubectl get cronjobs` and `kubectl get jobs -w`. Within about a minute a Job named `hello-<number>` appears.
    verification_script: |
      #!/bin/bash
      test "$(kubectl get cronjob hello -o jsonpath='{.spec.schedule}')" = "*/1 * * * *" || exit 1
      kubectl get jobs -o jsonpath='{range .items[*]}{.metadata.ownerReferences[0].name}{"\n"}{end}' | grep -qx hello
    hint_context: Apply the file, then wait up to one minute for the first scheduled run.
    explanation_context: At each scheduled time the CronJob controller creates a normal Job from jobTemplate. The number in the Job name encodes the scheduled time.
    solution_script: |
      kubectl apply -f cronjob.yaml
      for i in $(seq 1 75); do kubectl get jobs --no-headers 2>/dev/null | grep -q '^hello-' && break; sleep 1; done
  - id_key: manual-run
    title: Trigger a run now
    points: 10
    is_stateful: false
    description: Do not wait for the schedule. Create a Job named `manual` from the CronJob `hello`.
    verification_script: |
      #!/bin/bash
      kubectl get job manual -o jsonpath='{.metadata.annotations.cronjob\.kubernetes\.io/instantiate}' | grep -qx manual
    hint_context: '`kubectl create job <name> --from=cronjob/<cronjob-name>`'
    explanation_context: '`--from=cronjob/hello` copies the CronJob''s jobTemplate into a new Job. It is handy for testing a schedule without waiting.'
    solution_script: kubectl create job manual --from=cronjob/hello
  - id_key: suspend-cronjob
    title: Pause the schedule
    points: 10
    is_stateful: false
    description: Suspend the CronJob `hello` so it stops creating new Jobs.
    verification_script: |
      #!/bin/bash
      kubectl get cronjob hello -o jsonpath='{.spec.suspend}' | grep -qx true
    hint_context: 'Set `spec.suspend` to true, for example: `kubectl patch cronjob hello -p ''{"spec":{"suspend":true}}''`'
    explanation_context: A suspended CronJob keeps its definition but creates no new Jobs until suspend is set back to false.
    solution_script: |
      kubectl patch cronjob hello -p '{"spec":{"suspend":true}}'
  - id_key: write-backup-cronjob
    title: Write a nightly backup CronJob
    points: 20
    is_stateful: false
    description: |
      Write and apply a CronJob named `backup` that:
      - runs every day at **02:30**
      - never runs two copies at the same time
      - uses image `busybox:1.36` with command `["sh", "-c", "echo backing up"]` and restartPolicy `OnFailure`
    verification_script: |
      #!/bin/bash
      test "$(kubectl get cronjob backup -o jsonpath='{.spec.schedule}|{.spec.concurrencyPolicy}|{.spec.jobTemplate.spec.template.spec.containers[0].image}')" = "30 2 * * *|Forbid|busybox:1.36"
    hint_context: Cron fields are minute, hour, day of month, month, day of week. The field that prevents overlapping runs is `concurrencyPolicy`.
    explanation_context: '`30 2 * * *` means minute 30 of hour 2, every day. `concurrencyPolicy: Forbid` skips a run while the previous Job is still active.'
    solution_script: |
      cat > backup.yaml <<'Y'
      apiVersion: batch/v1
      kind: CronJob
      metadata:
        name: backup
      spec:
        schedule: "30 2 * * *"
        concurrencyPolicy: Forbid
        jobTemplate:
          spec:
            template:
              spec:
                restartPolicy: OnFailure
                containers:
                - name: backup
                  image: busybox:1.36
                  command: ["sh", "-c", "echo backing up"]
      Y
      kubectl apply -f backup.yaml
---

A Deployment is right for stateless apps where every copy is the same and can run anywhere. Some workloads need different rules:

| You need... | Use |
|---|---|
| N identical, interchangeable copies (web app, API) | **Deployment** |
| One copy on **every node** (log collector, monitoring agent) | **DaemonSet** |
| Copies with a **stable name and their own disk** (database, Kafka, ZooKeeper) | **StatefulSet** |
| Run a task **to completion** once (batch job, migration) | **Job** |
| Run a task **on a schedule** (nightly backup, hourly report) | **CronJob** |

All of them use the same pod template you already know. Only the controller's behavior changes.

## DaemonSet: one pod per node

Like a housing society that posts exactly one security guard at every gate, not three guards at one gate and none at the others, a **DaemonSet** runs exactly one copy of a pod on every node (or every node that matches a selector). When a node joins the cluster, the DaemonSet adds a pod there automatically. When a node is removed, that pod goes too. There is no `replicas` field: the number of nodes decides the count.

Typical uses are node-level agents: log collectors (Fluentd, Fluent Bit), metrics exporters (node-exporter), network plugins (Calico, Cilium) and storage drivers.

```yaml
apiVersion: apps/v1
kind: DaemonSet
metadata:
  name: logdaemonset
  labels:
    app: fluentd-logging
spec:
  selector:
    matchLabels:
      name: fluentd-elasticsearch
  template:
    metadata:
      labels:
        name: fluentd-elasticsearch
    spec:
      tolerations:                          # also run on control-plane nodes, which are tainted
      - key: node-role.kubernetes.io/control-plane
        effect: NoSchedule
      containers:
      - name: fluentd-elasticsearch
        image: quay.io/fluentd_elasticsearch/fluentd:v2.5.2
        resources:
          limits:
            memory: 200Mi
          requests:
            cpu: 100m
            memory: 200Mi
        volumeMounts:
        - name: varlog
          mountPath: /var/log
      volumes:
      - name: varlog
        hostPath:                           # a folder on the node itself
          path: /var/log
```

Two things to notice:

- **`hostPath`** mounts a directory from the node's own disk. A log collector needs it to read the logs of every other pod on that node. hostPath is powerful and risky, so only use it for node agents like this one.
- The **toleration** lets the pod run on control-plane nodes, which normally refuse regular pods (taints and tolerations are explained in the scheduling section). Older clusters used the key `node-role.kubernetes.io/master`.

```bash
kubectl apply -f daemonset.yaml
kubectl get daemonset          # DESIRED = number of eligible nodes
kubectl get pods -o wide       # one pod per node
```

Delete one of its pods and the DaemonSet creates a replacement on the same node.

```knowledge-check
{ "questions": [
  { "id": "k8s-ctrl-ds-q1", "type": "mcq",
    "prompt": "A cluster has 4 nodes and a DaemonSet with no node selector. A 5th node joins. What happens?",
    "options": [
      {"id": "a", "text": "Nothing until you raise replicas to 5"},
      {"id": "b", "text": "The DaemonSet automatically starts one pod on the new node"},
      {"id": "c", "text": "One pod moves from an old node to the new one"},
      {"id": "d", "text": "All 4 pods restart"}
    ],
    "correct": "b",
    "explanation": "A DaemonSet has no replicas field. It keeps one pod on every eligible node, including nodes that join later." },
  { "id": "k8s-ctrl-ds-q2", "type": "mcq",
    "prompt": "Which workload is the best fit for a log collector that must read log files from every node?",
    "options": [
      {"id": "a", "text": "Deployment with 3 replicas"},
      {"id": "b", "text": "DaemonSet"},
      {"id": "c", "text": "Job"},
      {"id": "d", "text": "StatefulSet"}
    ],
    "correct": "b",
    "explanation": "A node agent must run once per node, which is exactly what a DaemonSet guarantees." }
] }
```

## StatefulSet: stable names and their own storage

Think of numbered lockers at a gym: locker 7 is always locker 7, and whoever is assigned to it keeps using the same locker with the same contents inside, even if it is a different day. Pods of a Deployment are interchangeable: random names, shared storage (if any), started in any order. A database cluster cannot work that way. Each member needs to be known by name and keep **its own** data. A **StatefulSet** gives each pod:

- **A stable, ordered name**: `web-0`, `web-1`, `web-2`. If `web-1` is deleted, the new pod is again called `web-1`.
- **A stable network name** through a **headless Service**: `web-0.nginx.default.svc.cluster.local`.
- **Its own PersistentVolumeClaim** from `volumeClaimTemplates`. `web-0` always gets back the same disk (`www-web-0`), even when rescheduled to another node.
- **Ordered start and stop**: `web-0` must be ready before `web-1` starts. Scaling down removes the highest number first.

```yaml
apiVersion: v1
kind: Service
metadata:
  name: nginx
spec:
  clusterIP: None            # "headless": no virtual IP, DNS returns the pod IPs directly
  selector:
    app: nginx
  ports:
  - port: 80
    name: web
---
apiVersion: apps/v1
kind: StatefulSet
metadata:
  name: web
spec:
  serviceName: nginx         # the headless Service that gives pods their DNS names
  replicas: 3
  selector:
    matchLabels:
      app: nginx
  template:
    metadata:
      labels:
        app: nginx
    spec:
      containers:
      - name: nginx
        image: nginx:1.27
        ports:
        - containerPort: 80
          name: web
        volumeMounts:
        - name: www
          mountPath: /usr/share/nginx/html
  volumeClaimTemplates:      # one PVC per pod: www-web-0, www-web-1, www-web-2
  - metadata:
      name: www
    spec:
      accessModes: ["ReadWriteOnce"]
      resources:
        requests:
          storage: 512Mi
```

What to remember:

- **Deleting or scaling down a StatefulSet does not delete its PVCs.** Your data is safe by default. Delete the PVCs yourself when you really want the data gone.
- A **headless Service** (`clusterIP: None`) has no load-balanced IP. A DNS lookup of `nginx` returns all pod IPs, and `web-0.nginx` returns exactly that pod's IP. Clients that must talk to one specific member (for example, "write to the primary") use these names.
- A StatefulSet gives you identity and storage. It does **not** set up replication between members. The database itself (or an operator) must do that. For production databases, a managed service or an operator (for example CloudNativePG for PostgreSQL) is usually a better choice than writing one yourself.

```knowledge-check
{ "questions": [
  { "id": "k8s-ctrl-sts-q1", "type": "mcq",
    "prompt": "StatefulSet `db` has 3 replicas. Pod db-1 is deleted. What is the replacement pod called, and which disk does it get?",
    "options": [
      {"id": "a", "text": "A random name and a new empty disk"},
      {"id": "b", "text": "db-1, and it reattaches db-1's existing PVC"},
      {"id": "c", "text": "db-3, and it shares db-0's disk"},
      {"id": "d", "text": "db-1, with a new empty disk"}
    ],
    "correct": "b",
    "explanation": "StatefulSet pods have stable identities. The replacement keeps the name db-1 and binds to the same PVC it used before." },
  { "id": "k8s-ctrl-sts-q2", "type": "mcq",
    "prompt": "You scale a StatefulSet from 3 to 1 replica. What happens to the PVCs of the removed pods?",
    "options": [
      {"id": "a", "text": "They are deleted immediately"},
      {"id": "b", "text": "They are kept, so the data is still there if you scale back up"},
      {"id": "c", "text": "They are merged into the remaining pod's PVC"},
      {"id": "d", "text": "They are converted to emptyDir volumes"}
    ],
    "correct": "b",
    "explanation": "By default, StatefulSet PVCs outlive the pods. Scaling back up reattaches them. You delete them manually when the data is no longer needed." }
] }
```

## Job: run to completion

A **Job** runs pods until a task finishes successfully, and then stops. It does not restart finished work. Use it for batch processing, data imports or database migrations.

```yaml
apiVersion: batch/v1
kind: Job
metadata:
  name: pi
spec:
  completions: 10              # 10 successful pod runs are needed in total
  parallelism: 2               # run at most 2 pods at the same time
  backoffLimit: 5              # after 5 failed attempts, mark the Job as failed
  activeDeadlineSeconds: 100   # fail the Job if it runs longer than 100 s overall
  ttlSecondsAfterFinished: 600 # delete the Job and its pods 10 minutes after it finishes
  template:
    spec:
      restartPolicy: Never     # Jobs must use Never or OnFailure
      containers:
      - name: pi
        image: perl:5.40
        command: ["perl", "-Mbignum=bpi", "-wle", "print bpi(2000)"]
```

```bash
kubectl apply -f job.yaml
kubectl get jobs -w            # COMPLETIONS goes 0/10 → 10/10
kubectl get pods               # finished pods show Completed
kubectl logs job/pi            # output of one of its pods
```

Finished pods are kept (in `Completed` state) so you can read their logs. `ttlSecondsAfterFinished` cleans them up automatically.

```knowledge-check
{ "questions": [
  { "id": "k8s-ctrl-job-q1", "type": "mcq",
    "prompt": "A Job has completions: 6 and parallelism: 3. How does it run?",
    "options": [
      {"id": "a", "text": "3 pods run forever"},
      {"id": "b", "text": "Up to 3 pods run at a time until 6 have succeeded"},
      {"id": "c", "text": "6 pods start at once, 3 of them are later killed"},
      {"id": "d", "text": "It runs 3 times, each time with 6 pods"}
    ],
    "correct": "b",
    "explanation": "parallelism caps how many pods run at the same time; completions is the number of successful runs needed." },
  { "id": "k8s-ctrl-job-q2", "type": "mcq",
    "prompt": "Why can a Job's pod template not use restartPolicy: Always?",
    "options": [
      {"id": "a", "text": "Because a Job must be able to finish; Always would restart the container even after success"},
      {"id": "b", "text": "Because Jobs have no containers"},
      {"id": "c", "text": "Because Always is only for DaemonSets"},
      {"id": "d", "text": "It can; Always is the default for Jobs"}
    ],
    "correct": "a",
    "explanation": "Jobs are meant to end. Only Never and OnFailure are allowed, so a successful container is not started again." }
] }
```

## CronJob: run a Job on a schedule

A **CronJob** creates a new Job at times you choose, using the standard cron format:

```
┌───────── minute (0-59)
│ ┌─────── hour (0-23)
│ │ ┌───── day of month (1-31)
│ │ │ ┌─── month (1-12)
│ │ │ │ ┌─ day of week (0-6, Sunday = 0)
│ │ │ │ │
* * * * *
```

Examples: `*/5 * * * *` every 5 minutes, `0 2 * * *` every day at 02:00, `0 9 * * 1` every Monday at 09:00. Schedules use the controller's time zone (usually UTC) unless you set `spec.timeZone`, for example `timeZone: "Asia/Kolkata"`.

```yaml
apiVersion: batch/v1
kind: CronJob
metadata:
  name: hello
spec:
  schedule: "*/1 * * * *"          # every minute
  concurrencyPolicy: Forbid        # skip a run if the previous one is still running
  successfulJobsHistoryLimit: 3    # keep the last 3 finished Jobs
  failedJobsHistoryLimit: 1
  jobTemplate:                     # a normal Job spec
    spec:
      template:
        spec:
          restartPolicy: OnFailure
          containers:
          - name: hello
            image: busybox:1.36
            command: ["/bin/sh", "-c", "date; echo Hello from the Kubernetes cluster"]
```

`concurrencyPolicy` decides what happens when a run is due but the previous one has not finished: `Allow` (default, run both), `Forbid` (skip the new run) or `Replace` (stop the old one, start the new one).

```bash
kubectl get cronjobs
kubectl get jobs -w                                   # a new Job appears every minute
kubectl create job manual-run --from=cronjob/hello    # run it right now, without waiting
kubectl patch cronjob hello -p '{"spec":{"suspend":true}}'   # pause the schedule
```

```knowledge-check
{ "questions": [
  { "id": "k8s-ctrl-cron-q1", "type": "mcq",
    "prompt": "Which schedule runs a CronJob every day at 02:30?",
    "options": [
      {"id": "a", "text": "2 30 * * *"},
      {"id": "b", "text": "30 2 * * *"},
      {"id": "c", "text": "*/30 2 * * *"},
      {"id": "d", "text": "30 * 2 * *"}
    ],
    "correct": "b",
    "explanation": "Fields are minute, hour, day of month, month, day of week. Minute 30, hour 2, every day." },
  { "id": "k8s-ctrl-cron-q2", "type": "mcq",
    "prompt": "A backup CronJob sometimes runs longer than its interval, and two backups must never run at once. Which setting prevents that?",
    "options": [
      {"id": "a", "text": "concurrencyPolicy: Forbid"},
      {"id": "b", "text": "parallelism: 1"},
      {"id": "c", "text": "suspend: true"},
      {"id": "d", "text": "successfulJobsHistoryLimit: 1"}
    ],
    "correct": "a",
    "explanation": "Forbid skips a scheduled run while the previous Job is still active." }
] }
```

## Interview questions and real-world scenarios

**Q: When would you choose a StatefulSet over a Deployment?**
When pods need a stable identity, stable network names, their own persistent disk, or ordered startup: databases, Kafka, ZooKeeper, Elasticsearch. Mention that many teams prefer managed databases or operators instead.

**Q: What is a headless Service and why do StatefulSets need one?**
`clusterIP: None`. DNS returns pod IPs directly, and each pod gets a name like `web-0.nginx`. That lets clients address one specific member (for example the primary).

**Q: How is a DaemonSet scheduled on tainted control-plane nodes?**
By adding a toleration for the control-plane taint. DaemonSet pods also automatically tolerate node-condition taints like not-ready, so node agents keep running on unhealthy nodes.

**Q: A Job keeps failing. What limits how often it retries?**
`backoffLimit` (retries, with growing delay) and `activeDeadlineSeconds` (total time). With `restartPolicy: OnFailure` the container restarts in place; with `Never` new pods are created.

**Q: What happens if a CronJob run takes longer than its interval?**
It depends on `concurrencyPolicy`: Allow runs them in parallel, Forbid skips the new run, Replace stops the old run. Also mention `startingDeadlineSeconds` for runs missed during downtime.

**Real-world scenario: a nightly backup CronJob silently stopped running.**
Check `kubectl get cronjob` (SUSPEND?, LAST SCHEDULE), the Jobs it created, and their pod logs. Common causes: suspended, failing pods hidden by a low `failedJobsHistoryLimit`, or overlapping runs blocked by Forbid. Add an alert on "last successful run older than 26 hours".

**Real-world scenario: finished Job pods fill the namespace.**
Set `ttlSecondsAfterFinished` on Jobs, and history limits on CronJobs.

```knowledge-check
{
  "questions": [
    {
      "id": "k8s-ctrl-int-q1",
      "type": "mcq",
      "prompt": "Why is a Deployment a poor fit for a 3-node PostgreSQL cluster?",
      "options": [
        {
          "id": "a",
          "text": "Deployments cannot run PostgreSQL images"
        },
        {
          "id": "b",
          "text": "Deployment pods are interchangeable with random names and no per-pod disk, but each database member needs its own stable identity and storage"
        },
        {
          "id": "c",
          "text": "Deployments cannot have more than 2 replicas"
        },
        {
          "id": "d",
          "text": "Deployments do not support environment variables"
        }
      ],
      "correct": "b",
      "explanation": "StatefulSets (or an operator built on them) provide stable names and per-pod PVCs."
    }
  ]
}
```

## Hands-on practice

Do these exercises in a live Kubernetes terminal. Launch the lab, work through each task, and use **Check my progress** after every step.

[[lab]]

### DaemonSet

[[lab-task:1]]

[[lab-task:2]]

[[lab-task:3]]

### StatefulSet

[[lab-task:4]]

[[lab-task:5]]

[[lab-task:6]]

[[lab-task:7]]

[[lab-task:8]]

### Job

[[lab-task:9]]

[[lab-task:10]]

[[lab-task:11]]

### CronJob

[[lab-task:12]]

[[lab-task:13]]

[[lab-task:14]]

[[lab-task:15]]
