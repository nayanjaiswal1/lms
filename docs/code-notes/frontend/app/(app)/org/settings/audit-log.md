# frontend/app/(app)/org/settings/audit-log

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## audit-log-filters.tsx

### `export function AuditLogFilters({ actions, actorName }: AuditLogFiltersProps) {`

Action and person filters for the org audit log, kept in the URL (`action`,
`actor`) with `shallow: false` so the server page refetches; any change drops
`offset`. The action list is `GET /api/admin/rbac/audit/actions`. A person is
picked by clicking their name in a row, like the platform audit log.

## page.tsx

### `const pageHref = (n: number) =>`

Newer/Older keep the active filters.
