# frontend/app/platform/audit-log

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## audit-filters.tsx

### `actions: string[];`

Action names that exist in the log, fetched server-side.

### `export function AuditFilters({ actions }: AuditFiltersProps) {`

Filters live in the URL (shallow: false re-runs the server page); any change returns to the newest page.

## audit-state-diff.tsx

### `export function AuditStateDiff({ before, after }: AuditStateDiffProps) {`

Before/after state of one audit row, collapsed until asked for; nothing renders when the row recorded neither.

## page.tsx

### `export const dynamic = "force-dynamic";`

Reads the signed-in owner's live audit trail; the image build has no backend to prerender against.
