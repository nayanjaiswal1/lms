# backend/internal/orgstorage

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## handler.go

### `type Standing`

Standing is one limited key's used/limit. A nil Limit means unlimited.

### `type Usage`

Usage is the org's plan and where it stands against each limit.

### `func (Ledger) Usage`

Usage reports orgID's standing for every enforced limit key.

### `func WriteLimitError`

WriteLimitError answers 413 with the stable code and the key and standing, so
a client can name what ran out. It reports whether err was a limit error.

### `func RegisterRoutes`

RegisterRoutes mounts GET /api/org/usage for org admins.

## ledger.go

### `package`

Package orgstorage enforces the per-org course-file storage quota. Every
stored upload (course files, lesson videos, group images) is a course_assets row with its size, and the running total
lives in usage_counters under entitlements.StorageQuotaKey, so a check +
reserve is one atomic UPDATE and a release gives back exactly what the
upload reserved.

### `var ErrLimitExceeded`

ErrLimitExceeded is a reservation that would pass the org's plan limit.

### `type LimitError`

LimitError carries the stable code, key and standing the API returns.

### `const LimitCode`

LimitCode is the stable machine-readable code of a LimitError response.

### `const unlimited`

unlimited stands in for "no limit row"; far from int64 overflow when added to.

### `func NewLedger`

NewLedger builds the ledger. defaultOrgID is the shared org every individual
user sits in: it is recorded but never limited, since its org tier is not a
customer's plan.

### `func (Ledger) Reserve`

Reserve records an upload of size bytes under key and counts it against orgID's
limit, in one transaction. Re-reserving a key that is already recorded is a
no-op, so a retry never double-counts. Over the limit it returns a *LimitError.

The WHERE on the conflict branch is the check: no row back means the
total would pass the limit. A first row has no conflict, so its size is
compared up front.

### `func Release`

Release removes key's ledger row and gives its bytes back inside tx, so the
caller's delete and the decrement commit together. A key with no row is a no-op.

### `func (Ledger) Discard`

Discard releases key in its own transaction, for an upload that failed after
it was reserved.

### `func (Ledger) Used`

Used returns the bytes counted against orgID.

## ledger_db_test.go

### `func TestReserve_LimitErrorCarriesKeyAndStanding`

Re-reserving the same key (a retry) must not double-count.

A file bigger than the whole limit is refused even on a fresh counter.

### `func TestDiscard_GivesBackExactlyWhatWasReserved`

already gone: no double decrement
