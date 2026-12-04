# backend/internal/metrics

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## backup.go

### `const backupScrapeTimeout`

backupScrapeTimeout bounds the DB read a scrape triggers.

### `func RegisterBackupAge`

RegisterBackupAge exposes backup_last_success_timestamp_seconds{kind} (0 when
none recorded). Alert on time() - backup_last_success_timestamp_seconds{kind="backup"} > 26*3600.
Call once per process.

## infra.go

### `var ioBuckets`

Sub-millisecond floor up to multi-second: the point of these histograms is
telling "each round trip costs 3ms" apart from "each costs 300ms".

### `type DBTracer`

DBTracer records per-query and per-connect latency. Install it on
pgxpool.Config.ConnConfig.Tracer before the pool is created.

### `var currentPool, registerPoolOnce`

currentPool is the pool the collectors below report on; the latest
RegisterPool call wins, so a second Connect in one process (tests,
a reconnect) swaps the source instead of registering twice and panicking.

### `func RegisterPool`

RegisterPool exposes pgxpool's own counters. A climbing new_conns or
acquire_duration total means requests are paying to reconnect or queue for
a connection rather than for the query itself.

### `type RedisHook`

RedisHook records per-command, per-pipeline, and per-dial latency.

## metrics.go

### `package`

Package metrics exposes Prometheus counters/histograms for HTTP requests
and background jobs. Scraped over the docker-compose network only — see
docker-compose.prod.yml's prometheus service and Caddyfile, which never
proxies anything but /api/* to the backend, so /metrics is unreachable
from outside the network without extra config.

### `func Middleware`

Middleware records request count and latency for every request, labeled
by chi's matched route pattern (e.g. "/api/courses/{courseID}") rather
than the raw path, so per-user IDs in the URL don't blow up cardinality.

### `func (statusRecorder) Flush`

Flush keeps streaming responses (SSE) working: embedding the ResponseWriter
interface alone hides the underlying writer's http.Flusher.

### `func (statusRecorder) Unwrap`

Unwrap lets http.ResponseController reach the real writer (Hijack, deadlines).

### `func Handler`

Handler serves the Prometheus exposition format for scraping.

### `func RecordJobRun`

RecordJobRun records one finished job's outcome and duration — called from
internal/jobs' worker pool alongside its existing structured completion log.

### `func KnowledgeRepeat`

KnowledgeRepeat counts a recorded question that was asked before.

### `func VetRepeatWarn`

VetRepeatWarn counts one planned question flagged as a repeat.

### `func KnowledgeRecorded`

KnowledgeRecorded counts one ledger row written by source.

### `func ContextTokens`

ContextTokens observes the size of one session-plan response.

### `const stuckRatioTTL`

stuckRatioTTL bounds how often a scrape may run the ratio query.

### `func stuckResolvedRatio`

stuckResolvedRatio reads the ratio from the knowledge cache, at most once a
minute; a scrape never fails on it, it keeps the last value.
ponytail: whole-table count per minute; keep a counter pair if the table outgrows that.

## metrics_test.go

### `func TestRegisterPoolTwiceDoesNotPanicAndReplacesPool`

zero-value pools must never be scraped

a second registration would panic on the duplicate collector
