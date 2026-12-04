# frontend/app/(app)/users

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `export async function bulkUpdateUserStatusAction(`

No bulk endpoint exists on the backend for member status/removal, so this
fans out over the existing single-member endpoints — same permission
checks, just N requests instead of one.

### `export async function setAccountStatusAction(`

Locks or restores the platform ACCOUNT, which is a different thing from the
org-membership suspend above: updateUserStatusAction only removes access to
this organization, while this refuses every sign-in path platform-wide and
kills the user's live sessions. Distinct endpoint, distinct wording in the UI.

### `export async function resetUserPasswordAction(email: string): Promise<ActionResult> {`

Re-triggers the same self-service "forgot password" email flow on the
user's behalf — the admin never sees or sets the password itself.

### `export async function revokeInviteAction(`

─── Org role / invites (MANAGE_ORG) ───────────────────────────────────────
Distinct from the org-membership suspend/remove above (MANAGE_MEMBERS):
these cover the coarse owner/admin/instructor/mentor/learner role, and
bringing new people into the org in the first place.

### `export async function bulkCreateInvitesAction(`

Queues one org invite per email (async, emailed in the background — see
invite.bulk job handler) instead of the single-invite round trip above.
`skipped` reports emails the backend rejected up front (bad format,
already invited, already a member) so the caller can surface them inline.

## add-people-panel.tsx

### `export function AddPeoplePanel({ orgId }: Props) {`

Same trigger/dialog/view-switching pattern as AddPeoplePanel on the group
roster page (app/(app)/groups/[groupId]/add-people-panel.tsx). That panel also
lets you pick from existing org members since a group is a subset of the
org — but every org member already lives on this page, so here it's just
invite plus a history view over everything ever sent. One email or fifty
go through the same bulk-capable form (see bulk-invite-form.tsx) — no
separate single-invite step, since it was identical work either way.

## bulk-invite-form.tsx

### `export function BulkInviteForm({ orgId }: Props) {`

Invites are queued and emailed async (see bulkCreateInvitesAction) — the
backend doesn't expose per-invite progress for this endpoint, so success
just reports how many were queued vs. skipped, not a live send status.

## invite-history.tsx

### `export function InviteHistory({ orgId }: Props) {`

Loaded on demand when the history view opens — every other status (pending
invites) is already server-fetched for the page, but "all invites ever
sent" is only useful here, so it isn't worth carrying on every page load.

## invite-list.tsx

### `function isInviteExpired(expiresAt: string): boolean {`

Outside the component so the render stays pure (react-hooks/purity).

### `iconOnly?: boolean;`

Compact icon variant for the denser invite-history list.

### `export function RevokeInviteButton({ invite, orgId, iconOnly }: RevokeInviteButtonProps) {`

Shared by the pending list below and invite-history.tsx — one revoke
endpoint, two densities.

## manage-features-dialog.tsx

### `export function ManageFeaturesDialog({ orgId, userId, userName }: Props) {`

Opened via the `manageFeatures` URL param (set by the row's "Features"
button in member-table.tsx), so only one instance needs to be mounted per
member row — same wiring as ManageRolesDialog in this same directory.

## manage-roles-dialog.tsx

### `const OWNER_SYSTEM_ROLE = "org_owner";`

Follows the member's owner label, never assigned by hand (backend refuses it).

### `orgRole: OrgRole | null;`

null when the caller can't see org-membership data for this row.

### `grantableOrgRoles: OrgRole[];`

Org roles the caller may assign (server-computed from their own rank).

### `export function ManageRolesDialog({ userId, userName, orgId, memberId, orgRole, grantab...`

Opened via the `manageRoles` URL param (set by UserActionsMenu), so only
one instance needs to be mounted per users table. Covers both role systems
in one place: the coarse org membership role (owner/admin/instructor/
mentor/learner) and the granular RBAC roles/permissions below it.

### `const canManage = useHasPermission(PERMISSIONS.ADMIN.MANAGE_MEMBERS);`

PATCH /orgs/{id}/members/{id} and the RBAC role routes both need manage_members.

### `const hasManagePermissions = useHasPermission(PERMISSIONS.ADMIN.MANAGE_PERMISSIONS);`

Direct permission overrides skip the curation a role provides, so they
need both codes — a stricter bar than plain role assignment. Mirrors the
backend guard on POST/DELETE .../permission-overrides (routes.go).

### `useEffect(() => {`

`open` flips to true from outside (the row's "Manage roles" menu item sets
the `manageRoles` URL param) rather than via a Radix-owned DialogTrigger,
so Radix's onOpenChange never fires to kick off the load — this dialog has
no trigger of its own, only a controlled `open` prop.

## page.tsx

### `function mergeUsers(members: Member[], users: UserSummary[]): MergedUser[] {`

Merges the two permission-gated fetches below into one row per person —
`members` carries org role/invite data (MANAGE_ORG), `users` carries RBAC
roles/account status (VIEW_MEMBERS). Either can be empty if the caller
lacks that permission; the row just shows "—" / no roles for that half.

### `const canManageMembers = myPerms.includes(PERMISSIONS.ADMIN.MANAGE_MEMBERS)`

Invites and member writes are gated on manage_members alone by the API.

### `const mergedUsers = mergeUsers(members, users).slice(0, usersData ? users.length : unde...`

Members the directory does not list are appended only when it lists nobody (no view_members).

### `<div className="flex flex-wrap items-center gap-2 rounded-lg border border-border bg-ca...`

One bordered bar instead of loose floating controls — search +
filters are one filtering system, so they read as one grouped
unit; Add people sits apart, right-aligned, since it isn't a
filter. The role-icon legend moved to the Roles column header
itself — that's where the icons needing decoding actually live.

## role-badges.tsx

### `export const ROLE_ICONS: Record<string, LucideIcon> = {`

System role name → icon. Tenant-created custom roles fall back to Shield.

### `export function RoleBadges({ roleNames }: Props) {`

One circular avatar per role, overlapping like a member/reviewer stack —
later roles paint over earlier ones via DOM order, no z-index needed.

## role-legend.tsx

### `export function RoleLegend() {`

Sits right next to the "Roles" column header, since that's where the
icon-only stack that needs decoding actually lives. Hover, not click —
it's a passive hint, not an action, so it shouldn't look or behave like
a button. The trigger is still a real <Button variant="unstyled"> (unstyled) so it stays
keyboard-focusable and announced to screen readers.

## user-actions-menu.tsx

### `status: string;`

Org-membership status — scoped to this organization.

### `accountStatus: string;`

Platform account status — governs whether they can sign in at all.

### `export function UserActionsMenu({ userId, memberId, name, email, status, accountStatus,...`

Rendered only through UserRowControls, which already checked manage_members
and that the caller outranks this member.

## user-filters.tsx

### `export function UserFilters({ roleOptions }: Props) {`

Lives in the same toolbar row as the search input, next to the role
legend. Reads/writes the `status`/`role` URL params — UserTable reads the
same params (via nuqs, which keeps every subscriber in sync) to filter.

### `const [roleName, setRoleName] = useQueryState("role", { defaultValue: "all" });`

Value is the role NAME, not its id — `UserSummary.role_names` (user-table.tsx)
only exposes names per user row, so that's the only thing this filter can match against.

### `<Select value={status} onValueChange={(v) => void setStatus(v as (typeof STATUS_FILTERS...`

h-11 matches the search Input next to it — the Select primitive's
own default is h-10, and this row previously clipped it to h-9,
leaving three controls in one row at three different heights.

## user-row-controls.tsx

### `manageable: boolean;`

Server-computed: the caller outranks this member (never themselves).

### `grantableOrgRoles: OrgRole[];`

Org roles the caller may assign, from the same API response.

### `export function UserRowControls({`

Per-person controls shared by the users table and the user detail page.
Shown only for rows the backend would accept the write for: the caller needs
manage_members and must outrank the member, so a plain admin never sees
actions on an owner or a peer admin.

## user-table.tsx

### `status: string;`

Org-membership status, scoped to this org.

### `account_status: string;`

Platform account status — whether they can sign in at all.

### `manageable: boolean;`

The caller outranks this member (never themselves); see UserRowControls.

### `export interface MergedUser {`

One row of the merged table: org membership (role/status) + RBAC roles, keyed by user.

### `orgRole: OrgRole | null;`

null when the caller can't see org-membership data (no MANAGE_ORG/VIEW_MEMBERS).

### `export function UserTable({ users, orgId, grantableOrgRoles }: Props) {`

Search already narrows `users` server-side (see page.tsx); status/role stay
as client-side filters over that same result set, matching the pattern in
app/(app)/groups/[groupId]/people-list.tsx. The filter controls themselves live
in UserFilters (same toolbar row as search) — both read the same `status`/
`role` URL params via nuqs, which keeps every subscriber in sync.

### `const [roleName] = useQueryState("role", { defaultValue: "all" });`

URL param is the role NAME, not its id — see user-filters.tsx.

### `const selection = useRowSelection(filtered.filter((u) => u.manageable).map((u) => u.id));`

Only rows the caller may act on can be bulk-selected.

### `{user.status !== "active" && (`

Quick-glance echo of the Status column's badge,
same "only the exception is worth a mark" rule —
skipped for active so most avatars stay plain.

### `<div className="truncate">`

div, not p — globals.css sets `p { leading-7 }` for
prose, which blows out the gap between two small
stacked lines like this (see lab-usage-view.tsx
for the same fix on the same name+email pattern).

### `{user.status !== "active" && (`

Status folded in here instead of its own column —
active is the default for nearly every row, so
showing it every time was a wall of identical
badges. Only the exceptions get a mark. Literal
superscript, like an exponent, not a pill badge.

### `<div className="flex items-center gap-2 flex-wrap">`

Read-only here — two distinct backend systems (org
membership role vs RBAC role assignment, see
actions.ts) shown as one column since both answer
"what can this person do". Edited via the row's
Manage roles dialog, not inline.
