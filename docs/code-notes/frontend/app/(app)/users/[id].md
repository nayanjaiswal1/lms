# frontend/app/(app)/users/[id]

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## types.ts

### `interface CourseSummary {`

Mirrors backend/internal/useroverview.Overview and the RBAC admin types it
sits alongside (roles/permissions/audit) — one file since every tab
component on this page reads from this same shape.

## user-detail-tabs.tsx

### `export function UserDetailTabs({ tabs, active, userId }: { tabs: TabDef[]; active: TabV...`

Each tab is its own route (/users/<id>, /users/<id>/courses, …) so a refresh or a shared link lands on the
same section. Only the active tab's content is rendered.
