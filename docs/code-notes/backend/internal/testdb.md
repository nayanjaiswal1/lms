# backend/internal/testdb

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## testdb.go

### `var template`

A kit `dbtest.Template` over MindForge's migrations: one shared `postgres:16-alpine` container
("mindforge-testdb"), left running between runs, or the local Postgres in `TESTDB_URL`. The template is
migrated once per migrations hash, and each `New` clones it into a fresh database that `t.Cleanup` drops.
Docker or `TESTDB_URL` is required: `New` fails rather than skips, so a DB test never passes by not running.

Every test gets its own database, so DB tests may call `t.Parallel()` (`internal/contentrelease` does: it was
the slowest package at ~3 min serial). kit `redistest.New` likewise hands each test its own logical database
on one shared Redis (`TESTREDIS_URL`, or the reused `kit-testredis` container). CI starts one Postgres and one
Redis per job and passes both URLs, so test processes never race Docker for a container and `go test` runs at
its default package parallelism.

### `func New`

With `TESTDB_RESTRICTED=1` every test runs as a role with the grants of `mindforge_app`, so row security applies.
A test that changes the schema starts that statement with `SET LOCAL ROLE NONE;`, which returns to the owner for it.

## testdb_restricted.go

### `func NewRestricted`

Gives the owner's pool (to seed and check) and a pool with the rights of `mindforge_app`. The role is named after the
test's database, so parallel tests on a shared server never meet, and is dropped with it. Keep the grants equal to
`scripts/harden-datastores.sh`. `pg_read_all_stats` is the one extra: tests that watch `pg_stat_activity` for a lock wait
need it because the login user stays the owner here.
