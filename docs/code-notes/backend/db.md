# backend/db

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## content_releases_db_test.go

### `func TestContentReleasesMigration`

TestContentReleasesMigration proves 037 survives a down + re-up with
populated rows and enforces release immutability, status transitions,
verified-only pointers, course ownership and per-course seq.

Populated rows must survive down + re-up of the schema (tables themselves are rebuilt).

draft release cannot be referenced

enrollment pointing at another course's release is rejected

lab_session for a lab of another course's release is rejected; own course's works

yank is terminal; yanked releases cannot be newly referenced

## migrate.go

### `const migrationLockID`

migrationLockID is the Postgres advisory-lock key serialising RunMigrations ("MFMIGRAT" in hex).

### `func MigrationsHash`

= 5568222966414721364, repeated in migrate_lock_db_test.go

MigrationsHash returns a hex digest of every embedded migration's path and
contents, so callers can key caches (e.g. test templates) on the schema.

fs.WalkDir visits files in lexical order, so the digest is stable.

### `func RunMigrations`

RunMigrations creates the schema_migrations tracking table if it does not
exist, then applies every *.sql file in db/migrations/ that has not yet been
recorded, in alphabetical order. Down migrations (*down.sql) are skipped.

One runner at a time: the pre-upgrade migrate Job and replicas booting together would otherwise race
on the same pending file. The session lock lives on this connection and is released with it.

### `func divergedMigrations`

divergedMigrations returns applied versions this release does not ship but that sort at or
below its newest migration: the database was built from a different chain (for example the
pre-baseline 002_backfill_roadmap_ids against today's 002_leetcode_...), so "already applied"
no longer means what the file names say. Versions above the newest known one are fine: they come
from a newer release and an older binary may still run against them after a rollback.

### `func checkChainMatches`

checkChainMatches fails startup when the database was built from a different migration chain.

### `func applyMigration`

applyMigration runs one migration and its schema_migrations row in one transaction.

A backfill or index build may legitimately outlast the app's statement timeout.

DDL waiting for a table lock queues every later query on that table behind
it. Give up and fail the deploy instead of stalling the live app.

## migrate_groups_db_test.go

### `func TestGroupsMigrationKeepsEveryRow`

TestGroupsMigrationKeepsEveryRow rolls the schema back to batches / cohort
groups, fills it with the old shape, and applies 010 again: every roster,
message and assignment must survive with its id, the lead mentor must come
from batches.mentor_id, and the hidden workspace batch must disappear while
its project stays. Then the down migration must refuse (a group-less project
has no batch to go back to) and, once that project is removed, round-trip.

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
