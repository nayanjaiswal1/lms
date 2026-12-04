# backend/internal/platformaudit/auditapi

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## handler.go

### `package`

Package auditapi serves the platform audit-log viewer. It is split from
platformaudit (the writer every package imports) because it depends on the
auth middleware, which would otherwise make an import cycle.

### `const maxFilterLen`

maxFilterLen bounds free-text filters so a request cannot ship a huge string to the DB.

### `type Router`

Router serves the platform audit-log viewer.

### `func (Router) RegisterPlatformRoutes`

RegisterPlatformRoutes mounts the viewer. Owner-only: the log records staff
actions, so staff do not get to read (or be the only reviewers of) it.

### `func parseFilter`

parseFilter validates the query at the boundary; the second result is a
client-facing message when a parameter is malformed.

the "to" day is inclusive for the caller

## handler_db_test.go

### `func TestListFiltersAndPages`

Keyset paging walks every row exactly once, newest first.

Before/after state reaches the viewer.

Malformed filters are rejected at the boundary, before the DB.

Actions endpoint for the filter dropdown.
