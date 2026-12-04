# backend/internal/db

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## errors.go

### `func IsUniqueViolation`

IsUniqueViolation reports whether err is a PostgreSQL unique-constraint
violation (SQLSTATE 23505).

### `func IsExclusionViolation`

IsExclusionViolation reports whether err is a PostgreSQL EXCLUDE-constraint
violation (SQLSTATE 23P01) — e.g. sprints' overlapping-daterange guard.

## pool.go

### `const defaultMaxConns, defaultStatementTimeout`

defaultStatementTimeout stops one runaway query from holding a connection
forever. Override with ?statement_timeout=<ms> in the database URL.

### `func poolConfig`

poolConfig parses databaseURL; pool_max_conns and statement_timeout set there
win over the defaults.

### `func Connect`

Connect creates and returns a validated pgxpool using the given databaseURL.
Applies production-safe connection pool limits.

### `const startupPingInterval, startupPingTimeout`

A freshly started pod can fail to resolve the database host for a few seconds
(cluster DNS not ready yet) and a redeploy briefly takes the database away, so
startup waits instead of exiting and crash-looping.

### `func pingUntilReady`

pingUntilReady retries ping every interval until it succeeds, ctx ends or timeout passes; returns the last error.
