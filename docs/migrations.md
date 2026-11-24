# Migrations

Location: `backend/db/migrations/`. Applied by `make migrate` (dev) and `make prod-migrate` (prod).

Plain SQL in `backend/db/migrations/`, numbered. `make migrate-create name=add_x` creates `NNN_add_x.sql` + `.down.sql`.

- Never edit an applied migration.
- Every up has a down.
- `schema_migrations` tracks applied files.
