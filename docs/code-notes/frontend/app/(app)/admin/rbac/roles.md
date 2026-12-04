# frontend/app/(app)/admin/rbac/roles

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `export async function bulkDisableRolesAction(roleIds: string[]): Promise<ActionResult<{...`

No bulk endpoint exists on the backend, so these fan out over the existing
single-role endpoints — same permission checks, just N requests instead of one.

## role-actions-menu.tsx

### `export function RoleActionsMenu({ roleId, roleName, isActive }: Props) {`

Edit already lives on the role name link in role-table.tsx (same base
destination) — no need for a duplicate "Edit" entry here. Disable/Enable
are the only distinct actions left, so each is a single icon button, not
a menu. Disabling loses the role's grants for every assigned member, so
it's confirmed; re-enabling just restores the prior state, so it isn't.

## role-bulk-actions.tsx

### `export function RoleBulkActions({ roles, onDone }: Props) {`

Mirrors role-actions-menu.tsx: a role is either Enable-eligible (disabled)
or Disable-eligible (active), never both, so a mixed selection can show
both actions at once, each acting only on its matching subset.

## role-filters.tsx

### `export function RoleFilters() {`

The full role list is already fetched in one page.tsx round-trip (roles
are a small, bounded set, unlike users) — search/type/status all filter
client-side against that same list, read back out in role-table.tsx via
the same URL params so the two stay in sync without prop drilling.

## role-table.tsx

### `const SYSTEM_ROLE_ICONS: Record<string, LucideIcon> = {`

Fixed system-role name → icon (see docs/rbac.md § System Roles). Custom
(org-created) roles have no fixed identity, so they all share UserCog;
an unrecognised system role name falls back to Lock.

### `const selectableIds = filtered.filter((r) => !r.is_system).map((r) => r.id);`

System roles have no bulk action (mirrors RoleActionsMenu, which never
renders for them) — any custom role is selectable, active or not, since
role-bulk-actions.tsx offers Enable and Disable as separate actions.

### `<div aria-hidden className="touch-target ml-auto" />`

Same footprint as the button below (.touch-target on both) so a
system row's action cell doesn't collapse shorter than a custom
row's — the row's height should never depend on which role type it is.

### `function actionLabel(code: string): string {`

Permission codes are "<resource>.<action>" (e.g. "courses.create") and the
resource always matches the module — so one line per module, actions
comma-joined, replaces what would otherwise be a full row per permission.
