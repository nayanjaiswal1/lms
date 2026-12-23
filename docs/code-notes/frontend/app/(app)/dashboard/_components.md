# frontend/app/(app)/dashboard/_components

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## admin-dashboard.tsx

### `async function OrgStats({ orgId, canOrg, canModerate }: { orgId: string; canOrg: boolea...`

One KPI row; each tile is fetched in parallel and silently dropped when its
backend call fails or the caller lacks the permission.

### `async function RoleBreakdown() {`

Members by RBAC role, from the roles list's `member_count`: the same roles and
the same member set the Users page role filter returns, so each row's count
equals the list it links to (`/users?role=<name>`). It used to count
`org_members.role`, which drifts from the RBAC roles a member actually holds.
Hidden when the caller cannot list roles (no `admin.view_members`).

## age-chip.tsx

### `const TONE_CLASS = {`

Same 1-day / 3-day steps the mentorship escalation job uses (ESCALATION_LABEL).

### `since: string;`

When the item started waiting.

### `export function AgeChip({ since }: AgeChipProps) {`

"Waiting 2 days" chip for dashboard queues; the tone warns before the item escalates.

## dashboard-hero.tsx

### `subtitle: string;`

Persona-specific one-liner under the greeting.

### `roleLabel: string;`

Persona label chip, e.g. "Teach".

### `children?: ReactNode;`

Right-hand quick actions.

### `export function DashboardHero({ firstName, subtitle, roleLabel, children }: DashboardHe...`

Single greeting banner for every role dashboard, so tone and spacing can't drift.

## empty-state.tsx

### `compact?: boolean;`

One-line row for queues that are usually non-empty, instead of the tall centred block.

### `export function DashboardEmptyState({ icon: Icon, message, action, compact = false }: D...`

Single config-driven empty state for dashboard sections — icon, message,
and an optional CTA, so sections can't drift apart.

## grading-queue.tsx

### `export async function GradingQueue() {`

"Awaiting review" list shared by the teach and mentor dashboards.
Caller gates on assessments.view_results; the count lives in the KPI row.

## learner-dashboard.tsx

### `coursesOnly?: boolean;`

Viewer persona: courses only, no practice/standing/review widgets.

### `export function LearnerDashboard({ firstName, userId, scope, scopeId, coursesOnly = fal...`

Action-first learner home: one "Up next" step (deadlines first) with the week so far, then
what's due and everything in progress on the left; reviews, standing and discovery on the right.

### `<div className={cn("grid grid-cols-1 gap-8", !coursesOnly && "lg:grid-cols-3")}>`

Courses-only viewers have no aside, so the main column takes the full width.

### `<Suspense fallback={<Skeleton className="h-72 rounded-xl" />}>`

Your standing: XP, level and leaderboard rank, scoped by group or group.

## mentor-dashboard.tsx

### `export function MentorDashboard({ firstName, userId, perms }: MentorDashboardProps) {`

Action-first mentor home: today's briefing, then the queues in urgency order on the left
(reply, sessions, students, grading) and group health on the right. Totals live on /groups.

## section-header.tsx

### `size?: "section" | "subsection";`

"section" for page-level sections, "subsection" for headers inside cards.

### `id?: string;`

Heading id, for a section's aria-labelledby.

### `export function DashboardSectionHeader({ title, size = "section", link, id }: Dashboard...`

Single config-driven header for every dashboard section — title plus an
optional trailing link, so the markup can't drift between sections.

## stat-tiles.tsx

### `hint?: string;`

Short secondary line under the value.

### `attention?: boolean;`

Marks a count that needs action (warning tint).

### `export function StatTiles({ tiles }: { tiles: StatTileData[] }) {`

Shared KPI row for the role dashboards. Icon chip + label, big number, optional hint.

## upcoming-row.tsx

### `href: string | null;`

null renders a dimmed non-interactive row (e.g. an exhausted assessment).

### `export function DashboardUpcomingRow({`

Single config-driven row for the merged Upcoming timeline — assessments and
calendar events share the icon tile, truncated title, sub-line, and arrow,
so the two item kinds can't drift apart.
