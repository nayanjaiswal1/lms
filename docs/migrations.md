# Database migrations

## How they run
- **Upgrade:** the Helm `pre-upgrade` Job (`k8s/chart/mindforge/templates/migrate-job.yaml`) runs `server migrate` once, before any new pod rolls. A failed migration aborts the upgrade and the old version keeps serving. The configmap sets `MIGRATE_ON_BOOT=false`, so pods only verify the schema is current (`db.VerifyMigrations`) and refuse to start if it is behind.
- **First install:** there is no database yet, so `MIGRATE_ON_BOOT=true` and the backend migrates itself on boot. `RunMigrations` takes a Postgres advisory lock, so replicas starting together do not race, and `helm --wait` fails the install if the pods never become ready. `--atomic` is skipped on first install (it would delete the PVCs it just created), so a failed first install needs `helm uninstall` and a retry.
- **Everywhere else** (compose, local dev): `MIGRATE_ON_BOOT` defaults to `true`.
- A restore point is taken before every deploy (`scripts/backup-db.sh`, local and remote).

## Writing a migration: expand/contract
Old and new pods run side by side during a rolling update, and a rollback runs the old binary against the new schema. So a migration must work with both versions of the code.

- **Release N (expand):** add nullable columns, new tables, new indexes. Write to both old and new shape.
- **Release N+1 (contract):** drop the old column or table once no running code reads it.
- Never in one release: `DROP COLUMN/TABLE`, `RENAME`, `SET NOT NULL` without a default, or a column `TYPE` change.
- Keep large data backfills out of schema migrations (the Job has a 600s deadline); run them as a separate command.

`scripts/lint-migrations.sh` runs in CI on pull requests and flags these statements in newly added migrations. A migration that must break the rule carries `-- migrate-lint: allow-destructive <reason>`.
