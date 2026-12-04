# backend/internal/testdb

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## testdb.go

### `package`

Package testdb provides a shared, disposable Postgres testcontainer for
packages that need DB-backed tests. One named postgres:16-alpine container
("mindforge-testdb") is shared by every test binary and left running between
runs. Migrations are applied once per migration set into a hash-named
template database; each call to New clones that template into a brand-new
database for the calling test — so tests never see each other's data — and
registers a t.Cleanup to drop it again.

Docker (or a live Postgres reachable via TESTDB_URL) is required. There is
no silent skip path: if neither is available, New fails the test
binary hard rather than quietly no-op.

### `const postgresImage`

postgresImage must track the version pinned in docker-compose.dev.yml,
docker-compose.prod.yml, and k8s/base/postgres.yaml.

### `const containerName`

containerName is the shared, reused container all test binaries attach to.

### `const windowsDockerHost`

windowsDockerHost is Docker Desktop's default Windows engine pipe.

### `const buildDBName, templateLockKey`

buildDBName is where migrations run before being renamed to templateName;
templateLockKey serializes template creation across test binaries.

### `const testdbURLEnv`

testdbURLEnv is the escape hatch: point at an already-running Postgres
instead of starting a container. Migrations still run against it the same
way, against the same template/clone scheme.

### `func init`

The shared container is intentionally long-lived, so Ryuk (which would
reap it when the first binary exits) must stay disabled; it is also
flaky when parallel binaries race to attach under Docker Desktop's
Windows named-pipe transport. Must be set before the first testcontainers call, which is
why it lives in init() rather than inside setup().

With ~dozens of binaries starting at once, testcontainers' Docker host
discovery (config/context lookup) intermittently fails on Windows and
caches the failure for the whole process, surfacing as "rootless Docker
is not supported on Windows". Pinning the default Docker Desktop pipe
skips discovery entirely.

### `var setupOnce, setupErr, maintenanceDSN, ...`

maintenanceDSN addresses the "postgres" maintenance database — the only
database CREATE DATABASE / DROP DATABASE can run against.

templateName is the migrated database every per-test database clones,
keyed on a hash of the embedded migration set.

### `func New`

New provisions a freshly migrated database for one test and returns a pool
connected to it, built through the same internal/db.Connect helper
production code uses so tests exercise the same pool configuration. The
database is dropped automatically via t.Cleanup.

The pid keeps names unique across test binaries sharing the container.

### `func setup`

setup attaches to (or starts) the shared Postgres, then ensures a fully
migrated template database for the current migration set exists.

One named container shared by every test binary: testcontainers
reuses it when it exists and resolves create-name races between
parallel binaries. It is never terminated here; it is tmpfs-backed
and disposable (`docker rm -f mindforge-testdb` resets it).

### `func ensureTemplate`

ensureTemplate creates templateName (keyed on the migration set) if it is
missing. It serializes concurrent test binaries with an advisory lock, and
migrates into a build database that is renamed into place only after
success, so a crashed run can never leave a half-migrated template behind.

Closing maintConn also releases the lock if the unlock itself fails.

Renaming and cloning require zero sessions connected to the database,
so the pool must be fully closed, not merely idle.

### `func withDatabase`

withDatabase returns dsn with its database path swapped to name.

### `var localTestHosts`

localTestHosts are the only hosts TESTDB_URL may point at. Tests create and
drop databases, so a TESTDB_URL aimed at a shared or production server (the
local backend/.env points DATABASE_URL at the production Neon database)
must be refused rather than trusted.

### `func checkTestDBURL`

checkTestDBURL rejects a TESTDB_URL that is not a local server or that
shares a host with DATABASE_URL.
