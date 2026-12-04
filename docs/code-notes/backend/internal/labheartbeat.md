# backend/internal/labheartbeat

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## labheartbeat.go

### `package`

Package labheartbeat records lab-session activity in Redis and flushes it to
lab_sessions.last_active_at in batches. A heartbeat used to be one Postgres
UPDATE per open terminal every 5s (1,000 terminals = 200 writes/s, and it
kept a serverless DB from suspending); now it is one Redis ZADD, and a
once-a-minute flush writes each active session once.

Readers keep reading lab_sessions.last_active_at, which therefore lags real
activity by up to one flush interval. Every idle threshold that reads it
(labs.IdleTimeoutMinutes, labs.AbuseIdleMinutes) is several intervals long.

### `const key, flushBatch`

flushBatch bounds one flush; leftovers go out on the next tick.

### `var removeIfUnchanged`

removeIfUnchanged drops each member only while its score is still the one
that was flushed, so a heartbeat that landed mid-flush survives to the next one.

### `func Touch`

Touch records activity for sessionID. With no Redis (rdb nil) or on a Redis
error it writes Postgres directly, so a heartbeat is never silently lost.

### `func Flush`

Flush writes pending heartbeats to lab_sessions.last_active_at and returns
how many sessions it advanced. Safe to run concurrently from several jobs:
the UPDATE only moves the timestamp forward and the removal is conditional.

## labheartbeat_test.go

### `func TestTouchThenFlush`

Touch only hits Redis: Postgres is untouched until the flush.

A flush never moves last_active_at backwards.

No Redis: Touch falls back to a direct Postgres write.
