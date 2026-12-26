# backend/internal/db

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## pool.go

### `func Connect`

kit `db.Connect` (pool limits, statement timeout, startup retry: kit `docs/platform.md`) with MindForge's metrics
attached: the pgx tracer and pool stats of `metrics.App`. Every binary connects through it, so all of them report
the same `mindforge_db_*` series.

`tenant.BindConn` runs on every acquire ([tenant-row-security.md](../../../tenant-row-security.md)). pgx takes that hook only
when a pool is created, and kit's `OnPool` runs after that, so Connect lets kit wait for the database and build the
settings, then opens the real pool from them. ponytail: the first pool is opened and closed once per process start;
replace it with a kit `WithPrepareConn` option when kit next changes.
