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
