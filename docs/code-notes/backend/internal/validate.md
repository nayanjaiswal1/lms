# backend/internal/validate

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## schedule.go

### `package`

Package validate holds shared input-validation helpers used at the
boundary (handlers and services) before any DB or AI call.

### `const scheduleEndMessage`

scheduleEndMessage is the single canonical message for an end date that
does not fall after its start date.

### `func CheckRange`

CheckRange validates the shared starts_at/ends_at ordering rule: when both
are set, endsAt must be strictly after startsAt. Violations are recorded
in fields["ends_at"] so callers can return them via
httputil.WriteFieldErrors alongside their other field errors.

### `func ValidRange`

ValidRange reports whether end is strictly after start.

### `func ValidOptionalRange`

ValidOptionalRange reports whether an optional end time is valid against
start: a nil end is always valid, otherwise it must be strictly after
start. Services keep their own sentinel-wrapped error messages and use
this for the ordering predicate only.
