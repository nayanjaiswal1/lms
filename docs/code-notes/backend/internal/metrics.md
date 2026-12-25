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

## metrics.go

### `package`

Package metrics exposes Prometheus counters/histograms for HTTP requests
and background jobs. Scraped over the docker-compose network only — see
docker-compose.prod.yml's prometheus service and Caddyfile, which never
proxies anything but /api/* to the backend, so /metrics is unreachable
from outside the network without extra config.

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

## `backend/internal/metrics/jobqueue.go`

Counts run at scrape time and only for `one_time` rows: cron rows sit in `queued` between runs and would look
like a permanent backlog. A failed query drops the sample instead of failing the whole scrape.
