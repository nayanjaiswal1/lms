In namespace `d45`:

- The Service `web` has no endpoints: nothing reaches the two `web` pods. Find out why and fix the **Service**.
- The PersistentVolumeClaim `data` (5Gi, StorageClass `manual`) is Pending. This sandbox has no storage provisioner, so a volume must exist for it. Create a PersistentVolume named `data-pv` (5Gi, `ReadWriteOnce`, StorageClass `manual`, a `hostPath` of `/tmp/data-pv`) so that the claim binds. Do not recreate the claim.
