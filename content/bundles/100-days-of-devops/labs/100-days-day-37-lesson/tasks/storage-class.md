Disks on local nodes should be bound only once a pod is placed, so that the volume ends up on the node where the pod runs. Create:

1. a StorageClass `local-wait` with provisioner `kubernetes.io/no-provisioner`, `volumeBindingMode: WaitForFirstConsumer` and `allowVolumeExpansion: true`
2. a PersistentVolume `pv-local` of `2Gi`, access mode `ReadWriteOnce`, class `local-wait`, backed by `hostPath: /data/local`
3. a claim `scratch` in the namespace `storage` for `1Gi`, class `local-wait`
4. a pod `scratch-user` in `storage` (image `busybox:1.36`, command `sleep 3600`) that mounts `scratch` at `/scratch`

Look at the claim before and after the pod exists: it must not be Bound until a pod needs it.
