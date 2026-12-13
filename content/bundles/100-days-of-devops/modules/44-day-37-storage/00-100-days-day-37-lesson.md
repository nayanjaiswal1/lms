---
kind: lesson
stable_key: 100-days/day-37/lesson
course: 100-days-of-devops
section: day-37-storage
section_title: 'Day 37: Storage'
section_position: 44
section_group: 'Block 4: Kubernetes (days 31 to 45)'
title: 'Day 37: PersistentVolumes, claims and StorageClasses'
estimated_minutes: 50
source:
  - original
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
