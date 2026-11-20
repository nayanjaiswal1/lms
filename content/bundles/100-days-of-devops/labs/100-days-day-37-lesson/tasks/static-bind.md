Two PersistentVolumes already exist: `pv-data` (3Gi, label `tier=db`) and `pv-logs` (10Gi, label `tier=logs`). In the namespace `storage`:

1. create the PersistentVolumeClaim `db-claim` for `2Gi` with access mode `ReadWriteOnce`. Use an empty `storageClassName` (static binding) and a `selector` that matches only volumes labelled `tier=db`
2. create the pod `db` (image `postgres:16`) that mounts the claim at `/var/lib/postgresql/data`

The claim must end up `Bound` to `pv-data`.
