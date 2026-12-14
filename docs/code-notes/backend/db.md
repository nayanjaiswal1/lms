# backend/db

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## content_releases_db_test.go

### `func TestContentReleaseInvariants`

TestContentReleaseInvariants checks the content_releases triggers and constraints in the baseline:
release immutability, status transitions, verified-only pointers, course ownership and per-course seq.

draft release cannot be referenced

enrollment pointing at another course's release is rejected

lab_session for a lab of another course's release is rejected; own course's works

yank is terminal; yanked releases cannot be newly referenced

## migrate.go

### `const migrationLockID`

The advisory-lock key serialising migrations ("MFMIGRAT" in hex, 5568222966414721364, repeated in
migrate_lock_db_test.go). Keep it: a release with a different key would not wait for one still migrating.

### `func RunMigrations`

kit `db.Migrate` over `db/migrations` with the `schema_migrations` table. Ordering, the advisory lock, timeouts
and the migration-chain check are described in kit `docs/platform.md`. The pre-upgrade migrate Job and replicas
booting together all go through it.

The chain is squashed into one `001_baseline.sql` (schema plus seed rows, generated with
pg_dump from the old 001..086 chain); the procedure and the prod cleanup are in [docs/migrations.md](../../migrations.md).

## migrate_lock_db_test.go

### `func TestRunMigrationsConcurrentRunnersReleaseLock`

Replicas booting beside the pre-upgrade migrate Job all call RunMigrations: they must serialise on the
advisory lock, none may fail, and the lock must be free again afterwards.

## seed.go

### `func seedRank`

seedRank buckets a fixture filename into its load-order group. Lower loads
first. Files within a bucket load in alphabetical order (deterministic, and
order truly doesn't matter within a bucket today).

A new fixture only needs a matching go:embed pattern above to be picked up
automatically — nothing else in this file needs to change. That's the whole
point: the previous version hardcoded a filename list that silently drifted
out of sync with the actual fixtures/ directory (renamed/consolidated files
left stale entries pointing at nothing), and SeedDev failed on the first
missing name — logged as non-fatal, so dev seeding silently no-opped for
days before anyone noticed. Discovering files from the embed FS instead of
a hand-maintained list makes that whole failure mode structurally
impossible: there is no second place to remember to update.

The generated lab-block library (`coursegen blocks sync`) is
self-contained and idempotent but loads after dev_seed.sql, which seeds
the org/users it references.

Anything else may reference IDs from the generated files above, so
it loads last.

### `func sortSeedFiles`

sortSeedFiles orders fixture filenames by seedRank, then alphabetically.

### `func SeedDev`

SeedDev applies every embedded dev fixture file on every startup, ordered by
seedRank. All statements are idempotent (ON CONFLICT DO NOTHING / UPDATE).
Only called in development against a local database (cfg.IsLocalDB).

## seed_test.go

### `func TestSeedRankOrdering`

TestSeedRankOrdering locks in the load order SeedDev depends on: base seed
first, then the generated lab-block library, then anything else (which may
reference IDs the generated files created).

### `func TestSeedFixturesEmbedded`

TestSeedFixturesEmbedded is a smoke check that every fixture file this
package expects to auto-load actually matches one of the go:embed patterns
— the exact class of bug this file was rewritten to make impossible.
