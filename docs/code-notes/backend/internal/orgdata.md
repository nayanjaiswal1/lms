# backend/internal/orgdata

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## build.go

### `type table`

A table is one file in the export. Every query takes the org id as $1 and
returns only text columns (timestamps as UTC), so a row is written as-is.
Credentials, session tokens and password hashes are never selected.

### `type Manifest`

Manifest lists what an export holds.

### `func Build`

Build writes orgID's export as a zip to w, reading every table inside one
repeatable-read snapshot so the files agree with each other.

### `func writeTable`

writeTable streams one query into the zip and returns its row count.

### `type txBeginner`

txBeginner is the part of *pgxpool.Pool the builder needs.

## handler.go

### `const Permission`

Permission is held by org owners only (see migration 011).

### `type Handler`

Handler serves the org data routes.

### `func NewHandler`

NewHandler builds the handler.

### `func (Handler) RegisterRoutes`

RegisterRoutes mounts the routes under /api/org/data, owner-only.

## job.go

### `func exportKey`

exportKey is deterministic, so a re-run overwrites the same object instead of leaking a second one.

### `type ExportHandler`

ExportHandler builds one org export (HandlerExport).

### `func NewExportHandler`

NewExportHandler builds the handler.

### `func (ExportHandler) Handle`

Handle is idempotent: a job whose export is already ready, failed or expired
does nothing, and one interrupted mid-build starts over onto the same object.

### `func (ExportHandler) buildAndStore`

buildAndStore spools the zip to a temp file (an org's export can be large)
and uploads it.

### `func MarkFailedHook`

MarkFailedHook is the dead-letter hook: once retries are spent the export
shows as failed so the owner can ask again.

### `const retentionBatch`

retentionBatch bounds one delete so a large backlog never holds a long lock.

### `type HousekeepingHandler`

HousekeepingHandler expires old exports and applies every org's retention
setting (HandlerHousekeeping, daily).

### `func NewHousekeepingHandler`

NewHousekeepingHandler builds the handler.

### `func (HousekeepingHandler) Handle`

Handle runs both sweeps; the first error is returned after both ran. Every
step only removes what is already past its window, so a re-run is harmless.

### `func (HousekeepingHandler) expireExports`

Object first: if the update then fails, the next run deletes again (a missing key is not an error).

### `func PurgeHistory`

PurgeHistory deletes orgID's activity (xp_events) and attempt-event rows
older than days, in batches, and returns how many rows went. Attempt results
(scores, pass/fail) are not history and are never touched.

## orgdata_db_test.go

### `type memStore`

memStore is an in-memory storage.PrivateStore.

### `func seed`

seed builds two orgs that each have a member, group, course, attempt and
event rows; "Other" rows must never reach org A's export.

### `func TestBuildIsTenantScoped`

An export holds the org's rows and nothing from another org, and never a password hash.

### `func TestExportJobIsIdempotent`

Running the job twice builds and stores one file; the second run changes nothing.

### `func TestExportRequestAndDownloadRules`

One export at a time per org; it is audit-logged; only its own org can download, and only until it expires.

Housekeeping then removes the file and marks the row expired; a second run is a no-op.

### `func TestRetentionPurgesOnlyThatOrgsOldHistory`

Retention removes only the setting org's old events, keeps attempt results, and a re-run finds nothing more.

## service.go

### `package`

Package orgdata lets an org owner take the organisation's data with them
(a zip of CSV/JSON built by a background job, behind an expiring download)
and set how long activity and attempt-event history is kept. Every query is
scoped to one org id.

### `const HandlerExport, HandlerHousekeeping, DownloadTTL, ...`

HandlerExport builds one org's export zip; HandlerHousekeeping expires old
exports and applies every org's retention setting.

DownloadTTL is how long a finished export stays downloadable.

MinRetentionDays and MaxRetentionDays mirror the org_retention check.

exportJobTimeoutMS bounds one build; a big org's tables stream through a temp file.

### `var ErrExportInProgress, ErrExportNotFound, ErrInvalidRetention`

ErrExportInProgress means the org already has a queued or running export.

ErrExportNotFound covers a missing export, another org's export, and one that is not downloadable.

ErrInvalidRetention means history_days is outside the allowed range.

### `type Export`

Export is one export as shown to the owner.

RequestedByName is empty when the requesting account has since been deleted.

Downloadable is true while the file exists and its link has not expired.

### `type Retention`

Retention is an org's history retention setting; a nil HistoryDays keeps everything.

### `func (Retention) Validate`

Validate checks the days are within the allowed range.

### `type Service`

Service owns export requests, downloads and the retention setting.

### `func NewService`

NewService builds the service.

### `func (Service) Request`

Request records an export for orgID and queues the job that builds it. It
returns ErrExportInProgress while another is queued or running.

The request is part of the audit trail: if it cannot be recorded, withdraw it.

### `func (Service) discard`

discard marks a request that could not be queued as failed so it stops blocking the org.

### `func (Service) List`

List returns the org's most recent exports, newest first.

### `func (Service) Download`

Download returns the zip of a ready, unexpired export of orgID and records
the download in the audit log.

The download is audited before any bytes leave.

### `func (Service) Retention`

Retention returns the org's retention setting.

### `func (Service) SetRetention`

SetRetention saves the setting and audit-logs the change, in one transaction.

### `func jsonOf`

jsonOf renders v for a jsonb audit column; the types passed here always marshal.
