In the namespace `stateful`, create:

- a headless Service `db` (no cluster IP) for port `5432`, selecting pods with the label `app=db`
- a StatefulSet `db` with `3` replicas, `serviceName: db`, one container (image `postgres:16`, label `app=db`) that mounts a volume called `data` at `/var/lib/postgresql/data`
- a `volumeClaimTemplates` entry `data` requesting `1Gi` `ReadWriteOnce` from the storage class `manual` (three disks already exist for it)

The members must be called `db-0`, `db-1` and `db-2`, each with its own bound claim.
