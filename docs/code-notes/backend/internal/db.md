# backend/internal/db

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## pool.go

### `func Connect`

kit `db.Connect` (pool limits, statement timeout, startup retry: kit `docs/platform.md`) with MindForge's metrics
attached: the pgx tracer and pool stats of `metrics.App`. Every binary connects through it, so all of them report
the same `mindforge_db_*` series.
