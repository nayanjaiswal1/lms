# Runbook: node disk pressure (`/` full, pods down)

Single-node k3s on the ideapad. When `/` passes the kubelet eviction line, the node gets the
`node.kubernetes.io/disk-pressure` taint, new pods stay `Pending` ("untolerated taint"), and image GC may remove
images that the next restart needs.

## Prevention (installed by `sudo bash deploy/host/install.sh`)

| What | Where | Effect |
| --- | --- | --- |
| `mindforge-docker-prune.timer` | weekly, Sun 04:30 | anonymous volumes, build cache above 30 GB, dangling images |
| `mindforge-docker-prune-disk.timer` | every 15 min | same prune when `/` is above 80%, build cache capped at 10 GB |
| `scripts/prune-host.sh --apply` | cron, daily 04:10, installed copy `~/bin/mindforge-prune-host.sh` | images older than 72 h except lab images, build cache above 30 GB, old tool-cache files except verify caches and the Go toolchain |
| `10-kubelet-gc.yaml` | `/etc/rancher/k3s/config.yaml.d/` | image GC from 75% down to 60% (above 75% it removes every idle lab image not in `labs.prepullImages`, see docs/labs.md "Where the start time goes"); soft eviction at 85%, hard at 92% |
| `mindforge-sync-registry.timer` | every 30 min | every image a pod uses is copied to `localhost:5000` |
| `registries.yaml` mirrors | `/etc/rancher/k3s/` | containerd pulls docker.io, quay.io, ghcr.io, registry.k8s.io images from `localhost:5000` first |
| `NodeDiskUsageHigh` / `Critical` / `NodeDiskPressure` | Prometheus (`k8s/local-cluster-setup/monitoring/disk-alerts.yaml`) | `/` above 80% / 90%, DiskPressure condition or taint |

Named Docker volumes (`backup_postgres_data`, `ollama`, `mindforge-registry-data`) are never pruned: `docker volume prune` without `-a` removes anonymous volumes only. Never add `-a`.

Lab images (`mindforge/lab-*`) are verification state: never `docker image prune -a` or `docker system prune -a` on this host. A rebuilt lab image has a new id, so labs are verified again (hours). Trimming the build cache below the lab layers has the same effect on the next rebuild. Do not add another Docker prune timer: a hand-installed `disk-guard.timer` (`/usr/local/bin/disk-guard.sh`) ran `image prune -a` above 90% and is disabled.

Alertmanager is disabled (`kps-values.yaml`): alerts show on Prometheus `/alerts` and in Grafana, nothing is sent.

## Diagnose

```bash
df -h /
kubectl describe node ideapad | grep -A3 -E 'Taints|DiskPressure'
kubectl get pods -A | grep -v -E 'Running|Completed'
sudo docker system df
journalctl -u mindforge-docker-prune.service -u mindforge-docker-prune-disk.service --since '1 week ago'
```

Typical causes seen: dangling anonymous volumes from lab sandbox containers (63 GB), Docker build cache (22 GB).

## Recover

1. Free space (safe: anonymous volumes only, cache capped, dangling images):
   ```bash
   sudo systemctl start mindforge-docker-prune.service     # or: sudo /usr/local/sbin/mindforge-docker-prune.sh
   df -h /                                                 # target: below 80%
   ```
   Still high: `bash scripts/prune-host.sh --apply` (unused images older than 72 h except lab images, tool caches, journal).
2. The kubelet clears the taint on its own once `/` is below the eviction line (about a minute). Check:
   `kubectl describe node ideapad | grep Taints` shows `<none>`.
3. Pods that stayed down: `kubectl get pods -A | grep -v -E 'Running|Completed'`. Pods stuck in `Pending` start by themselves after the taint is gone.
4. `ErrImagePull` / `ImagePullBackOff` (image garbage-collected, public registry no longer has it):
   ```bash
   sudo /usr/local/sbin/mindforge-sync-registry.sh                 # re-copies images that are still on the node
   curl -s localhost:5000/v2/<path>/tags/list                      # is the image in the local registry?
   sudo k3s ctr -n k8s.io images pull --plain-http localhost:5000/<path>:<tag>   # re-pull from the registry
   kubectl -n <ns> delete pod <pod>                                # the controller recreates it
   ```
   MinIO has no public image any more: `scripts/ensure-infra-images.sh` builds it from the tagged source into `localhost:5000/mindforge/minio` and mirrors Piston; run it, then redeploy.
5. Verify: `kubectl get pods -A`, then the public site and `fms`.

## Backups

- `mindforge`: `mindforge-db-backup.timer` runs `scripts/backup-db.sh` daily 02:30 (keeps the newest 7 in `~/mindforge-db-backups`). Every deploy script also runs it first. `mindforge-db-restore-drill.timer` runs `scripts/restore-drill-k8s.sh` Sundays 03:30 against the newest dump.
- `fms`: CronJob `postgres-backup` (daily 03:00, PVC `postgres-backups`, keeps 7).
- MinIO data has no scheduled backup yet.
- Restore dry-run, fms: restore the newest `/backup/fms-*.dump` into a throwaway database (`CREATE DATABASE restore_dryrun`, `pg_restore --no-owner --exit-on-error`), compare table counts, drop it.
- Restore dry-run, mindforge: `BACKUP_DIR=<tmp> bash scripts/backup-db.sh`, `gunzip -c <file> | psql` into a scratch `postgres:16-alpine` container, compare `information_schema.tables` counts. Errors `role "labproxy" does not exist` are expected (grants to a cluster role).
