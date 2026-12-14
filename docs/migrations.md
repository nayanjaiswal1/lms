# Migrations

Location: `backend/db/migrations/`. The backend applies them at startup through `db.RunMigrations`
(kit `db.Migrate`), and `make migrate` / `make prod-migrate` apply the same files with psql.

Plain SQL, numbered. `make migrate-create name=add_x` creates `NNN_add_x.sql` + `.down.sql`.

- Never edit an applied migration.
- Every migration after the baseline has a down (for local rollback; the runner ignores `.down.sql`).
- `schema_migrations` tracks applied files by filename.
- Startup fails if the database has an applied version that this release does not ship and that sorts at or
  below the newest shipped file (kit `Diverged`). Applied versions sorting above the newest shipped file are ignored.

## The baseline

`001_baseline.sql` is the whole schema plus its seed rows (permissions, roles, reference data), generated
with `pg_dump` from a database migrated with the previous chain. Older docs and code notes name files such as
`044_course_library.sql`; those files were folded into the baseline and the schema they describe lives there now.

## Squashing the chain

1. Throwaway Postgres, same major version as prod (`k8s/chart/mindforge/values.yaml`). Never a shared DB.
2. DB A: empty DB, apply the old chain with the real runner. Dump `--schema-only --no-owner --no-privileges`
   plus `--data-only --inserts` for every table with rows, excluding `schema_migrations`.
3. Clean the dump so it runs in one transaction through pgx `Exec`: drop psql meta-commands (`\restrict`),
   `SET` lines, the `set_config('search_path', '', false)` line and `COMMENT ON EXTENSION`; keep
   `CREATE EXTENSION IF NOT EXISTS`; add `setval` for every sequence; restore GRANTs to named roles
   (for example `labproxy`) that `--no-privileges` dropped.
4. Replace `001_baseline.sql` with it (same filename, so existing databases already have it recorded and
   run nothing) and delete every other migration and down file.
5. Gate: DB B (new chain on an empty DB) must dump identically to A, schema and data. DB C (old chain plus
   sample rows, then the new runner) must start, run nothing and keep its rows; after the cleanup below a
   probe `002_*.sql` must apply.

## Prod cleanup after a squash

The new release starts cleanly on prod because the stale rows (`002_*` .. `NNN_*`) sort above the newest
shipped file. They must be removed before the next `002_*` ships, or that release fails `Diverged`.
After the new release is rolled out and healthy (backup taken first), on each prod database:

```sql
BEGIN; DELETE FROM schema_migrations WHERE version <> '001_baseline.sql'; SELECT count(*) FROM schema_migrations; COMMIT;
```

The count must be 1. Then restart the backend once and confirm it starts.

**After the cleanup, never roll back to a pre-squash image.** It would see `002_*` .. `NNN_*` as unapplied
and try to run them against a schema that already has them.
