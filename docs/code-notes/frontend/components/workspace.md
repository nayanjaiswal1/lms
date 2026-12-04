# frontend/components/workspace

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## accept-interest-dialog.tsx

### `export function AcceptInterestDialog({ workspaceId, interest, seatsUsed, teamSizeMax, o...`

Seat check + confirmation before accepting an interest. Whether the email
belongs to an existing MindForge account never surfaces here — the outcome
toast is always "Invitation sent" (see D14 / 02 §4.4: no membership oracle).

## add-member-dialog.tsx

### `canGrantManager: boolean;`

Only the owner may grant the manager role (see 02-auth-security.md §3).

## create-project-form.tsx

### `function localInputToIso(value: string): string | null {`

datetime-local works in local time with no timezone suffix; the API
exchanges UTC ISO strings — same conversion as create-requirement-form.tsx.

### `function suggestKeyPrefix(title: string): string {`

Server default = first letters of the title, upper, padded to 2–6 — mirrors
service_project.go's own fallback so the placeholder previews what an empty
field will resolve to, without duplicating validation client-side.

## forbidden-section.tsx

### `export function ForbiddenSection() {`

Shown instead of a section's controls when the caller's project role is
below what that section needs — never a 404/notFound(), which is reserved
for cross-project id probing and unknown share tokens (see 04-frontend.md §7).

## general-settings-form.tsx

### `function isoToLocalInput(iso: string | null): string {`

datetime-local works in local time with no timezone suffix; the API
exchanges UTC ISO strings — same conversion as create-project-form.tsx.

## gitlab-provision-section.tsx

### `export function GitlabProvisionSection({ workspaceId, project, installations }: GitlabP...`

Provisions the workspace's GitLab repo and shows its links + status.
Only shown while gitlab_enabled is on.

## interest-review-list.tsx

### `function useInterestFeed(workspaceId: string, status: InterestStatus, initialPage: Page...`

Extracted so the component itself stays within the 2-useState budget
(frontend/CLAUDE.md "Component Constraints") — this owns the paginated
item list, the component below owns only the two dialog/pending states.

### `joinUrl?: string;`

Present only when the caller can see the share link (owner/manager).

## invitation-list.tsx

### `export function InvitationList({ invitations }: InvitationListProps) {`

Pending "someone added you as a member" invites — distinct from the
public share-link interest flow (that goes through /join/[token]).

## member-list.tsx

### `canEditStructure: boolean;`

Structure edits are locked once the project leaves draft/recruiting/active (StatusesPlanning).

### `if (member.role === "manager") return isOwner;`

self-leave

## onboarding-checklist.tsx

### `canComplete: boolean;`

member+ can check off their own steps; viewers are read-only.

## project-role-provider.tsx

### `atLeast: (min: ProjectRole) => boolean;`

True when `role` outranks or equals `min` on the viewer/member/manager/owner scale.

### `canManage: boolean;`

True when role is manager or owner.

### `isOwner: boolean;`

True when role is owner.

### `isLeadOf: (trackId: string) => boolean;`

True when the caller leads the given track (from `led_track_ids`).

### `export function ProjectRoleProvider({ role, isOverseer, myTrackIds, ledTrackIds, childr...`

Wraps a workspace's page tree with the caller's role for that one project
(embedded server-side on ProjectDetail — no extra round trip).

## project-settings-form.tsx

### `export function ProjectSettingsForm({ workspaceId, project, members, installations }: P...`

Owner-only settings page body — composes the three settings sections.
health_thresholds tuning is left out of Phase 1 (dashboard-era knob, no
dashboard to preview it against yet).

## project-status-menu.tsx

### `const CONFIRM_TARGETS = new Set<ProjectStatus>(["cancelled", "completed", "archived"]);`

Transitions that discard work in progress (recruiting/interests, active
delivery) get a confirmation step; the rest (e.g. paused → active) don't
need one.

### `canChange: boolean;`

Owner only — callers gate this via useProjectRole().isOwner before rendering as interactive.

## public-interest-form.tsx

### `});`

honeypot — real users never see or fill this

### `setSuccessMessage(result.data?.message ?? FALLBACK_MESSAGE);`

Same static message for every outcome (new/duplicate/cooldown/honeypot) —
no membership or email oracle (see 02-auth-security.md §4.4).

### `<FormField`

Honeypot: real users never see this field (hidden + removed from
tab order + aria-hidden); a naive bot filling every input trips it,
and the backend silently drops the submission (see D14).

## track-list.tsx

### `canEditStructure: boolean;`

Structure edits are locked once the project leaves draft/recruiting/active (StatusesPlanning).
