---
kind: lesson
id_key: 100-days/day-37/lesson
course: 100-days-of-devops
section: day-37-storage
section_title: "Day 37: Storage"
section_position: 44
title: "Day 37: PersistentVolumes, claims and StorageClasses"
position: 0
estimated_minutes: 50
source:
  - original
lab:
  lab_type: terminal
  environment: mindforge/lab-k8s:1.31
  max_duration: 50
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    D=/home/labuser/work/day-37
    for i in $(seq 1 60); do kubectl cluster-info >/dev/null 2>&1 && break; sleep 1; done
    kubectl cluster-info >/dev/null 2>&1 || { echo "cluster not ready"; exit 1; }
    mkdir -p "$D/.orig"
    kubectl create namespace storage --dry-run=client -o yaml | kubectl apply -f - >/dev/null
    # Disks the platform team created up front: this cluster has no storage provisioner.
    kubectl apply -f - >/dev/null <<'EOF'
    apiVersion: v1
    kind: PersistentVolume
    metadata: {name: pv-data, labels: {tier: db}}
    spec:
      capacity: {storage: 3Gi}
      accessModes: [ReadWriteOnce]
      storageClassName: ""
      persistentVolumeReclaimPolicy: Retain
      hostPath: {path: /data/pv-data}
    ---
    apiVersion: v1
    kind: PersistentVolume
    metadata: {name: pv-logs, labels: {tier: logs}}
    spec:
      capacity: {storage: 10Gi}
      accessModes: [ReadWriteOnce, ReadWriteMany]
      storageClassName: ""
      persistentVolumeReclaimPolicy: Retain
      hostPath: {path: /data/pv-logs}
    EOF
    # A precious volume that is bound to a claim someone is about to delete.
    if ! kubectl get pv pv-keep >/dev/null 2>&1; then
      kubectl apply -f - >/dev/null <<'EOF'
    apiVersion: v1
    kind: PersistentVolume
    metadata: {name: pv-keep, labels: {data: precious}}
    spec:
      capacity: {storage: 1Gi}
      accessModes: [ReadWriteOnce]
      storageClassName: archive
      persistentVolumeReclaimPolicy: Retain
      hostPath: {path: /data/pv-keep}
    ---
    apiVersion: v1
    kind: PersistentVolumeClaim
    metadata: {name: archive-claim, namespace: storage}
    spec:
      accessModes: [ReadWriteOnce]
      storageClassName: archive
      resources: {requests: {storage: 1Gi}}
    EOF
      for i in $(seq 1 20); do [ "$(kubectl get pv pv-keep -o jsonpath='{.status.phase}')" = Bound ] && break; sleep 1; done
      kubectl get pv pv-keep -o jsonpath='{.metadata.uid}' > "$D/.orig/pv-keep.uid"
    fi
    if [ ! -e "$D/.seeded" ]; then
      cat > "$D/README.txt" <<'EOF'
    Day 37 uses the namespace "storage". The PVs pv-data, pv-logs and pv-keep already exist.
    There is no provisioner in this cluster: volumes are created by hand, the way they are for local or NFS disks.
    EOF
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: static-bind
    title: Claim the database disk and mount it
    points: 25
    is_stateful: true
    description: |
      Two PersistentVolumes already exist: `pv-data` (3Gi, label `tier=db`) and `pv-logs` (10Gi, label `tier=logs`). In the namespace `storage`:

      1. create the PersistentVolumeClaim `db-claim` for `2Gi` with access mode `ReadWriteOnce`. Use an empty `storageClassName` (static binding) and a `selector` that matches only volumes labelled `tier=db`
      2. create the pod `db` (image `postgres:16`) that mounts the claim at `/var/lib/postgresql/data`

      The claim must end up `Bound` to `pv-data`.
    verification_script: |
      c() { kubectl -n storage get pvc db-claim -o jsonpath="$1" 2>/dev/null; }
      [ "$(c '{.status.phase}/{.spec.volumeName}')" = "Bound/pv-data" ] || { echo "db-claim must be Bound to pv-data (found '$(c '{.status.phase}/{.spec.volumeName}')')"; exit 1; }
      [ "$(c '{.spec.selector.matchLabels.tier}')" = db ] || { echo "db-claim must select volumes with matchLabels tier=db"; exit 1; }
      [ "$(c '{.spec.accessModes[0]}/{.spec.resources.requests.storage}')" = "ReadWriteOnce/2Gi" ] || { echo "db-claim must request 2Gi with ReadWriteOnce"; exit 1; }
      p() { kubectl -n storage get pod db -o jsonpath="$1" 2>/dev/null; }
      [ "$(p '{.spec.volumes[?(@.persistentVolumeClaim.claimName=="db-claim")].name}')" != "" ] || { echo "pod db does not use the claim db-claim"; exit 1; }
      [ "$(p '{.spec.containers[0].volumeMounts[0].mountPath}')" = /var/lib/postgresql/data ] || { echo "pod db must mount the claim at /var/lib/postgresql/data"; exit 1; }
      [ "$(p '{.status.phase}')" = Running ] || { echo "pod db is not Running yet"; exit 1; }
    hint_context: |
      Hint 1: A claim asks, a volume offers. Binding needs enough capacity, a compatible access mode, the same storage class and (here) matching labels. `storageClassName: ""` means "no class", which is different from leaving the field out.
      Hint 2: Selector syntax: `selector: {matchLabels: {tier: db}}`. In the pod, add a `volumes` entry with `persistentVolumeClaim: {claimName: db-claim}` and a `volumeMounts` entry with the same volume name.
      Hint 3: Apply the claim first and check `kubectl -n storage get pvc,pv`. The claim asks for 2Gi and binds the 3Gi volume: a claim may get a bigger volume than it asked for, never a smaller one.
    explanation_context: |
      A PersistentVolume is a cluster-wide piece of storage, a PersistentVolumeClaim is a namespaced request for it. The binder pairs each claim with one volume that satisfies its size, access modes, class and selector, and the pair is exclusive: the whole 3Gi volume belongs to the claim even though only 2Gi was requested. The pod never names the volume, only the claim, so the same manifest works on any cluster where the claim can be satisfied. An empty `storageClassName` opts out of dynamic provisioning and default classes, which is what you want when pointing at pre-created disks.
    solution_script: |
      if [ "$(kubectl -n storage get pvc db-claim -o jsonpath='{.spec.volumeName}' 2>/dev/null)" != pv-data ]; then
        kubectl -n storage delete pod db --ignore-not-found --wait=false >/dev/null
        kubectl -n storage delete pvc db-claim --ignore-not-found >/dev/null
      fi
      kubectl apply -n storage -f - <<'EOF'
      apiVersion: v1
      kind: PersistentVolumeClaim
      metadata: {name: db-claim}
      spec:
        accessModes: [ReadWriteOnce]
        storageClassName: ""
        resources: {requests: {storage: 2Gi}}
        selector: {matchLabels: {tier: db}}
      ---
      apiVersion: v1
      kind: Pod
      metadata: {name: db}
      spec:
        containers:
        - name: db
          image: postgres:16
          volumeMounts: [{name: data, mountPath: /var/lib/postgresql/data}]
        volumes:
        - name: data
          persistentVolumeClaim: {claimName: db-claim}
      EOF
  - id_key: storage-class
    title: Define a StorageClass that waits for the pod
    points: 25
    is_stateful: true
    description: |
      Disks on local nodes should be bound only once a pod is placed, so that the volume ends up on the node where the pod runs. Create:

      1. a StorageClass `local-wait` with provisioner `kubernetes.io/no-provisioner`, `volumeBindingMode: WaitForFirstConsumer` and `allowVolumeExpansion: true`
      2. a PersistentVolume `pv-local` of `2Gi`, access mode `ReadWriteOnce`, class `local-wait`, backed by `hostPath: /data/local`
      3. a claim `scratch` in the namespace `storage` for `1Gi`, class `local-wait`
      4. a pod `scratch-user` in `storage` (image `busybox:1.36`, command `sleep 3600`) that mounts `scratch` at `/scratch`

      Look at the claim before and after the pod exists: it must not be Bound until a pod needs it.
    verification_script: |
      s() { kubectl get storageclass local-wait -o jsonpath="$1" 2>/dev/null; }
      [ "$(s '{.provisioner}/{.volumeBindingMode}/{.allowVolumeExpansion}')" = "kubernetes.io/no-provisioner/WaitForFirstConsumer/true" ] || { echo "StorageClass local-wait needs provisioner kubernetes.io/no-provisioner, WaitForFirstConsumer and allowVolumeExpansion true"; exit 1; }
      v() { kubectl get pv pv-local -o jsonpath="$1" 2>/dev/null; }
      [ "$(v '{.spec.storageClassName}/{.spec.capacity.storage}/{.spec.accessModes[0]}/{.spec.hostPath.path}')" = "local-wait/2Gi/ReadWriteOnce//data/local" ] || { echo "pv-local must be 2Gi, ReadWriteOnce, class local-wait, hostPath /data/local"; exit 1; }
      c() { kubectl -n storage get pvc scratch -o jsonpath="$1" 2>/dev/null; }
      [ "$(c '{.spec.storageClassName}/{.spec.resources.requests.storage}')" = "local-wait/1Gi" ] || { echo "claim scratch must request 1Gi from class local-wait"; exit 1; }
      [ "$(c '{.status.phase}/{.spec.volumeName}')" = "Bound/pv-local" ] || { echo "claim scratch is not Bound to pv-local (with WaitForFirstConsumer it binds when a pod uses it)"; exit 1; }
      p() { kubectl -n storage get pod scratch-user -o jsonpath="$1" 2>/dev/null; }
      [ "$(p '{.spec.containers[0].volumeMounts[0].mountPath}')" = /scratch ] || { echo "pod scratch-user must mount the claim at /scratch"; exit 1; }
      [ "$(p '{.spec.volumes[0].persistentVolumeClaim.claimName}')" = scratch ] || { echo "pod scratch-user must use the claim scratch"; exit 1; }
      [ "$(p '{.status.phase}')" = Running ] || { echo "pod scratch-user is not Running yet"; exit 1; }
    hint_context: |
      Hint 1: A StorageClass has no `spec`: `provisioner`, `volumeBindingMode` and `allowVolumeExpansion` sit at the top level next to `metadata`. With `no-provisioner` nothing creates volumes, you write the PV yourself and give it the same `storageClassName`.
      Hint 2: PVs have no namespace. The pod must reference the claim in `volumes:` and mount it with `volumeMounts:`; `kubectl -n storage get pvc scratch` shows `Pending` until the pod is scheduled.
      Hint 3: Apply the class, volume and claim first, run `kubectl -n storage describe pvc scratch` and read the event ("waiting for first consumer"), then create the pod.
    explanation_context: |
      The default binding mode `Immediate` binds a claim the moment it is created, before anyone knows where the pod will run, which is wrong for node-local disks: the volume could be on a node the pod can never use. `WaitForFirstConsumer` delays binding until a pod that uses the claim is scheduled, so the scheduler picks a node first and then the volume that fits it. `no-provisioner` marks a class that only describes pre-created volumes, as for local disks. `allowVolumeExpansion` lets you grow a claim later by editing its size, if the storage backend supports it.
    solution_script: |
      kubectl delete storageclass local-wait --ignore-not-found >/dev/null
      kubectl apply -f - <<'EOF'
      apiVersion: storage.k8s.io/v1
      kind: StorageClass
      metadata: {name: local-wait}
      provisioner: kubernetes.io/no-provisioner
      volumeBindingMode: WaitForFirstConsumer
      allowVolumeExpansion: true
      ---
      apiVersion: v1
      kind: PersistentVolume
      metadata: {name: pv-local}
      spec:
        capacity: {storage: 2Gi}
        accessModes: [ReadWriteOnce]
        storageClassName: local-wait
        hostPath: {path: /data/local}
      ---
      apiVersion: v1
      kind: PersistentVolumeClaim
      metadata: {name: scratch, namespace: storage}
      spec:
        accessModes: [ReadWriteOnce]
        storageClassName: local-wait
        resources: {requests: {storage: 1Gi}}
      ---
      apiVersion: v1
      kind: Pod
      metadata: {name: scratch-user, namespace: storage}
      spec:
        containers:
        - name: c
          image: busybox:1.36
          command: [sleep, "3600"]
          volumeMounts: [{name: s, mountPath: /scratch}]
        volumes:
        - name: s
          persistentVolumeClaim: {claimName: scratch}
      EOF
  - id_key: reclaim
    title: Rescue a Retained volume after its claim was deleted
    points: 25
    is_stateful: true
    description: |
      The volume `pv-keep` (reclaim policy `Retain`, class `archive`, label `data=precious`) is bound to the claim `archive-claim` in the namespace `storage`. Someone is about to delete that claim, and the data on the disk must survive and be handed to a new claim.

      Delete `archive-claim`, look at the state of `pv-keep`, then make the **same** volume available again and bind it to a new claim `restored` (`1Gi`, `ReadWriteOnce`, class `archive`) in `storage`. Do not delete or recreate the PersistentVolume.
    verification_script: |
      orig=$(cat /home/labuser/work/day-37/.orig/pv-keep.uid 2>/dev/null)
      v() { kubectl get pv pv-keep -o jsonpath="$1" 2>/dev/null; }
      [ -n "$(v '{.metadata.name}')" ] || { echo "pv-keep no longer exists"; exit 1; }
      [ "$(v '{.metadata.uid}')" = "$orig" ] || { echo "pv-keep was deleted and recreated: the original volume must be reused"; exit 1; }
      [ "$(v '{.spec.persistentVolumeReclaimPolicy}/{.metadata.labels.data}')" = "Retain/precious" ] || { echo "pv-keep must keep its Retain policy and its labels"; exit 1; }
      kubectl -n storage get pvc archive-claim >/dev/null 2>&1 && { echo "the claim archive-claim still exists"; exit 1; }
      c() { kubectl -n storage get pvc restored -o jsonpath="$1" 2>/dev/null; }
      [ "$(c '{.status.phase}/{.spec.volumeName}/{.spec.storageClassName}')" = "Bound/pv-keep/archive" ] || { echo "claim restored must be Bound to pv-keep with class archive"; exit 1; }
      [ "$(v '{.spec.claimRef.name}')" = restored ] || { echo "pv-keep is not reserved for the claim restored"; exit 1; }
    hint_context: |
      Hint 1: Deleting a claim whose volume has policy Retain does not delete the volume. `kubectl get pv pv-keep` shows STATUS `Released`: the data is kept, but the volume still remembers the old claim in `spec.claimRef`, so no other claim can bind it.
      Hint 2: Clear the reference: `kubectl patch pv pv-keep --type json -p '[{"op":"remove","path":"/spec/claimRef"}]'` makes the volume `Available` again.
      Hint 3: Then apply a claim with `storageClassName: archive`, `1Gi`, `ReadWriteOnce` named `restored` in `storage`. Do `kubectl delete pv` and you lose the object, not the disk, but the check then fails.
    explanation_context: |
      The reclaim policy decides what happens to a volume when its claim goes away. `Delete` removes the volume and, with a provisioner, the backing disk. `Retain` keeps both and parks the volume as `Released`: it is deliberately not reusable, because it still holds the previous tenant's data. An administrator who has checked or copied the data frees it by removing `claimRef`, after which it is `Available` and the binder can give it to a matching claim. For production data prefer `Retain` on the volume, or snapshots, so that a deleted claim is a recoverable mistake.
    solution_script: |
      if [ "$(kubectl -n storage get pvc restored -o jsonpath='{.spec.volumeName}' 2>/dev/null)" != pv-keep ]; then
        kubectl -n storage delete pvc restored --ignore-not-found >/dev/null
        kubectl -n storage delete pvc archive-claim --ignore-not-found --wait=true >/dev/null
        for i in $(seq 1 15); do [ "$(kubectl get pv pv-keep -o jsonpath='{.status.phase}')" = Released ] && break; sleep 1; done
        kubectl patch pv pv-keep --type json -p '[{"op":"remove","path":"/spec/claimRef"}]' >/dev/null
        kubectl apply -n storage -f - <<'EOF'
      apiVersion: v1
      kind: PersistentVolumeClaim
      metadata: {name: restored}
      spec:
        accessModes: [ReadWriteOnce]
        storageClassName: archive
        resources: {requests: {storage: 1Gi}}
      EOF
        for i in $(seq 1 15); do [ "$(kubectl -n storage get pvc restored -o jsonpath='{.status.phase}')" = Bound ] && break; sleep 1; done
      fi
---

An application that keeps state needs a disk that outlives its pod. Kubernetes separates the two sides: the **PersistentVolume** (PV) is a piece of storage, the **PersistentVolumeClaim** (PVC) is a request for it, and the pod only ever names the claim. This lab has no storage provisioner, so you act as the administrator who creates disks by hand, the way it is done for NFS or local disks.

## Volumes, claims and binding

A PV is cluster-wide and states capacity, access modes and where the storage is (`hostPath`, NFS, a cloud disk). A PVC lives in one namespace and states how much, which access mode and, optionally, a class and a label selector. The binder matches them one to one: the volume must be at least as big as the request, offer every requested access mode, have the same storage class, and match the selector if there is one. The whole volume is taken, so a 2Gi claim on a 3Gi volume wastes 1Gi.

```bash
kubectl get pv,pvc -A
kubectl -n storage describe pvc db-claim
```

Access modes describe what the storage can do, not what the cluster enforces for you: `ReadWriteOnce` means mounted read-write by one **node** at a time (several pods on that node may share it), `ReadWriteMany` by many nodes, `ReadOnlyMany` read-only by many. `storageClassName: ""` means "no class, bind statically"; leaving the field out means "use the default class", which is a different thing.

[[lab-task:1]]

## StorageClasses and binding modes

A **StorageClass** names a kind of storage and says who creates the volumes (`provisioner`). With a real provisioner, a claim naming the class gets a volume made for it on demand, and no administrator writes PVs. Two settings matter even for static disks. `volumeBindingMode: WaitForFirstConsumer` delays binding until a pod uses the claim, so the scheduler decides the node first, and `Immediate` (the default) binds at once. `allowVolumeExpansion: true` lets you grow a claim by raising its request.

```bash
kubectl get storageclass
kubectl -n storage describe pvc scratch     # Pending: waiting for first consumer
```

A claim in `Pending` is not always a fault. With `WaitForFirstConsumer` it is the normal state until a pod arrives.

[[lab-task:2]]

## Reclaim policy and the life of a volume

A PV goes through `Available`, `Bound`, `Released`, then either back to usable or gone. What happens after the claim is deleted is the **reclaim policy**: `Delete` removes the volume (and, with a provisioner, the disk behind it), `Retain` keeps everything. A retained volume is `Released` and refuses new claims, because it still holds the old data and the reference to the old claim in `spec.claimRef`. After you have checked or saved the data, removing `claimRef` makes it `Available` again.

```bash
kubectl get pv pv-keep
kubectl patch pv pv-keep --type json -p '[{"op":"remove","path":"/spec/claimRef"}]'
```

Dynamically provisioned volumes default to `Delete`. For data that matters, set `Retain` (the setting can be changed on an existing PV) and keep backups: reclaim policy protects against a deleted claim, not against a deleted disk.

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d37-q1", "type": "mcq",
    "prompt": "A claim for 5Gi with class `fast` stays Pending, and `describe` says it is waiting for the first consumer. What is the situation?",
    "options": [
      {"id": "a", "text": "Normal: the class uses WaitForFirstConsumer, so the claim binds once a pod that uses it is scheduled"},
      {"id": "b", "text": "The cluster has run out of volumes and the claim will never bind"},
      {"id": "c", "text": "The claim must be deleted and recreated"},
      {"id": "d", "text": "The storage class does not exist"}
    ],
    "correct": "a",
    "explanation": "Delayed binding lets the scheduler choose the node before a volume is chosen. The event text names the reason; a missing class or capacity would show a different message." },
  { "id": "d37-q2", "type": "mcq",
    "prompt": "A claim is deleted and its volume (policy Delete, dynamic provisioning) disappears together with the data. What would have kept the data?",
    "options": [
      {"id": "a", "text": "reclaimPolicy Retain on the volume or its StorageClass, plus backups"},
      {"id": "b", "text": "A larger claim"},
      {"id": "c", "text": "ReadWriteMany access mode"},
      {"id": "d", "text": "Deleting the pod first"}
    ],
    "correct": "a",
    "explanation": "The reclaim policy is what decides the fate of the volume once the claim is gone. Retain keeps it Released for an administrator to recover." }
] }
```
