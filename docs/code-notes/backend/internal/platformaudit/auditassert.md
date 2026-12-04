# backend/internal/platformaudit/auditassert

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## auditassert.go

### `package`

Package auditassert is the test helper every platform write site's test uses
to check the platform_audit_logs rows its actor produced.

### `func Rows`

Rows returns "action target_type:target_id" for each row actorID wrote, oldest first.
