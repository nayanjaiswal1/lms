# Backups, restore drills and disaster recovery

Scope: the Docker Compose production stack (`docker-compose.prod.yml`). Scripts: `scripts/backup-prod.sh`, `scripts/restore-prod.sh`, `scripts/restore-drill.sh`, shared helpers in `scripts/lib-backup.sh`.

Production today is the k3s box (values `ideapad`, published as sadhaklab.in); its backups are covered in "k3s production" below. The rest of this page describes the Compose stack.

## k3s production

| What | Where | When |
|---|---|---|
| Dump (`pg_dump`, gzip, optional age) | `scripts/backup-db.sh` → `~/mindforge-db-backups/pg-<ts>.sql.gz`, newest 7 kept | `mindforge-db-backup.timer` daily 02:30, and every deploy script before the migration |
| Restore drill | `scripts/restore-drill-k8s.sh` restores the newest dump into `mindforge_drill` on `postgres-0`, compares `DRILL_TABLES` row counts with production, drops it | `mindforge-db-restore-drill.timer` Sundays 03:30 |

Both scripts record every run (ok or failed) in `backup_runs` through `scripts/lib-backup-k8s.sh`, so `/platform` shows "Last backup" and "Last restore drill", and the metric and `ops.health` alerts below work unchanged. The timers live in `deploy/host/` and are installed with `sudo bash deploy/host/install.sh`, which also copies the scripts to `/usr/local/lib/mindforge`. Run it again after changing a script. An encrypted dump (`BACKUP_AGE_RECIPIENT` set) needs `BACKUP_AGE_IDENTITY` for the drill.

These dumps stay on the same machine: they undo a bad migration or a reset, not the loss of the box.

**Off-site copy.** The ideapad crontab runs `~/db-backup.sh` daily at 04:30 (source: `bin/db-backup.sh` in the private `ideapad-config` repo). It sends encrypted, deduplicated restic snapshots of the `mindforge`, `fms` and `shiplog` databases and of the object storage (pod `minio-0`; change it to `rustfs-0` after the move in [object-storage.md](object-storage.md)) to the Oracle server over SFTP, and keeps 7 daily, 4 weekly and 6 monthly. Each dump is written to a file and checked for its end marker before it is sent; an interrupted one is retried, never stored. Log: `~/.cache/db-backup.log`, one `done fail=0` line per good run.

The restic password is `~/.config/restic-pass` on the ideapad. **Keep a second copy somewhere else: without it the off-site snapshots cannot be opened.** To restore on another machine: `restic -r sftp:<oracle>:/home/ubuntu/restic-ideapad dump --tag db,mindforge latest mindforge.sql > mindforge.sql`, then load it with `psql` into an empty server.

## Objectives

| | Target | What delivers it today |
|---|---|---|
| RPO (data loss) | 24 h | Daily encrypted logical backup |
| RTO (time to restore) | 1 h | `make prod-restore ts=latest`, rehearsed weekly by the drill |
| Stretch RPO | 5 min | Needs WAL archiving / managed PITR (see "Upgrade path"); not provided by the Compose stack |

The 5 min RPO needs continuous WAL shipping, which a single-host `pg_dump` cannot give. Until the upgrade below lands, the honest figure is 24 h (or the cron interval you choose, down to hourly: dumps are small).

## What is backed up

Per run (`backups/<timestamp>_<full|incremental>/`):

- `postgres.dump.age`: `pg_dump -Fc`, always a full logical dump
- `minio.tar.gz.age`: uploaded files, incremental tar (full weekly)
- `caddy.tar.gz.age`: TLS state
- `erased_ids.age`: erasure ledger (below)

Every file is encrypted with age to `BACKUP_AGE_RECIPIENT`; the private key (`BACKUP_AGE_IDENTITY` at restore time) never lives on the host. Set `BACKUP_OFFSITE_DEST` (rsync target) so a copy leaves the host.

## Retention tiers

`backup-prod.sh` keeps `BACKUP_RETENTION_DAYS` (default 14) of daily backups on-host and never prunes the live chain. Longer tiers are kept off-host by the offsite destination's own lifecycle rules:

| Tier | Keep | Where |
|---|---|---|
| Daily | 14 days | on-host `backups/` |
| Weekly | 8 weeks | off-host (copy the Sunday full) |
| Monthly | 12 months | off-host (copy the first full of the month) |

## Schedule (cron on the prod host, from the `mindforge/` directory)

```
15 2 * * *  cd /opt/mindforge && make prod-backup
45 3 * * 0  cd /opt/mindforge && make prod-restore-drill
```

## Monitoring and alerts

Each successful backup and each drill writes a row to `backup_runs`.

- Metric: `backup_last_success_timestamp_seconds{kind="backup"|"drill"}` on `/metrics` (0 when none recorded).
- Prometheus alert: `time() - backup_last_success_timestamp_seconds{kind="backup"} > 26 * 3600`.
- In-app: the `ops.health` cron alerts platform super admins (once per hour per condition) when no good backup is recorded within `OPS_BACKUP_STALE_HOURS` (26), and when the latest drill failed. See [ops-alerts.md](ops-alerts.md).
- A failing backup, restore or drill script also posts to `BACKUP_ALERT_WEBHOOK` (the ops alert channel).

## Restore drill

`make prod-restore-drill` restores the newest dump into a scratch database (`mindforge_drill`) on the Postgres container, checks that `DRILL_TABLES` (default `users organizations org_members`) are non-empty wherever production is non-empty, checks the erasure ledger, drops the scratch DB, and records the result. Production data is never touched. A failure is recorded as `failed` and alerts as above.

## Erased users after a restore

A restore brings back accounts that were erased after the backup (GDPR/self-service deletion). To stay compliant:

1. Every backup stores the erasure ledger (ids of erased accounts, `server erased-ids`).
2. `restore-prod.sh` collects the ledger from the live database (if the backend is still up), the backup's own ledger, and an optional `ERASURE_LEDGER=<file>`; after the stack is healthy it runs `server reerase`, which erases every listed account that is present and not already erased (blobs and personal data), then logs the count.
3. The drill fails if any ledger account is not erased inside the dump.

Limit: if the whole host is lost and no ledger newer than the backup survives, erasures made after the last backup cannot be known. Keep a recent copy of `backups/.state/erased_ids` off-host (the offsite copy of each backup already carries one) and pass it as `ERASURE_LEDGER`; re-run privacy requests from support records for the gap.

## Runbooks

Declare the incident, announce a write freeze, and note the time (the RPO clock).

### Accidental delete or bad deploy (data loss in a live system)

1. Stop writers: `docker compose --env-file .env.prod -f docker-compose.prod.yml stop backend`.
2. Take a fresh backup first (`make prod-backup-full`) so the damaged state is recoverable.
3. For a few rows: run the drill-style restore into a scratch DB by hand (`pg_restore -d mindforge_drill`), copy the rows back with SQL, restart the backend.
4. For broad damage: `make prod-restore ts=<last good timestamp>`. The erasure replay runs automatically.
5. Verify (below), then lift the freeze.

### Corruption (disk, Postgres or MinIO)

1. Stop the stack, preserve the damaged volume (`docker run --rm -v <vol>:/d alpine tar czf - /d`) for forensics.
2. Replace the failing disk or volume.
3. `make prod-restore ts=latest`; if the latest dump is itself corrupt, the drill will already have flagged it, so restore the previous good timestamp.
4. Verify.

### Region or host loss

1. Provision a host from the repo, install Docker, age and the `mindforge/` checkout, restore `.env.prod` from the secrets store.
2. Pull `backups/` from `BACKUP_OFFSITE_DEST` and set `BACKUP_AGE_IDENTITY` to the offline private key.
3. Bring up Postgres, MinIO and Caddy volumes (`docker compose ... up -d postgres minio`), then `bash scripts/restore-prod.sh latest --yes` with `ERASURE_LEDGER` set to the freshest off-host ledger.
4. Point DNS (Cloudflare tunnel or A record) at the new host.
5. Expect to lose up to one backup interval of data.

### Verify after any restore

- `/health` on the backend returns healthy.
- Sign in as a test learner; open a course; upload and read back a file.
- `SELECT count(*) FROM backup_runs` is present and `ops.health` raises no alert after an hour.
- Run `make prod-backup` to start a fresh chain.

## Upgrade path (not shipped)

- WAL archiving / PITR: replace the dump step with pgBackRest or wal-g (continuous WAL to object storage, base backup weekly) to reach RPO of minutes; or use a managed Postgres with PITR. The restore script's MinIO, Caddy and erasure-replay steps stay as they are.
- Multi-region: replicate the backup destination to a second region's bucket.
