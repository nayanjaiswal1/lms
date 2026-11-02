# Database migrations

## How they run
- **Kubernetes:** the backend Deployment has a `migrate` initContainer (`k8s/chart/mindforge/templates/backend.yaml`) that runs `server migrate` before the pod serves. `RunMigrations` is idempotent and takes a Postgres advisory lock, so replicas starting together serialize and the rest find nothing to do. A failed migration keeps the new pod unready: old pods keep serving and `helm --atomic` rolls the upgrade back. The same path covers first install (the pod waits for Postgres) and upgrades, so there is no install/upgrade branching.
- **Compose and local dev:** the backend also runs `RunMigrations` on boot, which is a no-op after the initContainer.
- A restore point is taken before every deploy (`scripts/backup-db.sh`, local and remote).

## Writing a migration: expand/contract
Old and new pods run side by side during a rolling update, and a rollback runs the old binary against the new schema. So a migration must work with both versions of the code.

- **Release N (expand):** add nullable columns, new tables, new indexes. Write to both old and new shape.
- **Release N+1 (contract):** drop the old column or table once no running code reads it.
- Never in one release: `DROP COLUMN/TABLE`, `RENAME`, `SET NOT NULL` without a default, or a column `TYPE` change.
- Keep large data backfills out of schema migrations (they hold the new pod unready and are bounded by the `helm --timeout`, 10m in `deploy-k8s.sh`); run them as a separate command.

`scripts/lint-migrations.sh` runs in CI on pull requests and flags these statements in newly added migrations. A migration that must break the rule carries `-- migrate-lint: allow-destructive <reason>`.
