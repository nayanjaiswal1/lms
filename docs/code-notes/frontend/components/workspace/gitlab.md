# frontend/components/workspace/gitlab

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## contribution-breakdown.tsx

### `export function ContributionBreakdown({ contributions }: ContributionBreakdownProps) {`

Framed constructively — "here's what the team has contributed" — not a
public shaming leaderboard. A member with zero commits gets a subtle,
neutral badge instead of anything alarming/punitive.

## my-checkpoint-list.tsx

### `export function MyCheckpointList({ checkpoints }: MyCheckpointListProps) {`

Read-only student view of a team's checkpoints — no actions, since
merging/grading/commenting stay staff-only (checkpoint-submissions.tsx /
submission-row.tsx). Reuses that same file's badge/status maps from
lib/constants.ts rather than redefining them here.

## ownership-table.tsx

### `export function OwnershipTable({ files }: OwnershipTableProps) {`

Per-file top contributor, aggregated from real change history (no AI) —
"who to ask about this part of the codebase," not a grading signal.

## showcase-stats-card.tsx

### `export async function ShowcaseStatsCard({ workspaceId }: ShowcaseStatsCardProps) {`

Showcase numbers for a workspace with a GitLab team. Any fetch failure
omits the card rather than breaking the Home page.

## team-activity-feed.tsx

### `const PIPELINE_STATUS_VARIANT: Record<string, "default" | "secondary" | "destructive" |...`

GitLab's own pipeline status enum (not a MindForge-owned fixed set — see
TeamActivityPipeline's own doc comment in lib/workspace/project-types.ts), so this
only maps the common terminal/active states; anything else falls back to
"outline" rather than growing this map to track GitLab's full CI vocabulary.

## team-handoff-dialog.tsx

### `export function TeamHandoffDialog({ workspaceId, title, memberCount }: TeamHandoffDialo...`

Owner-triggered capstone handoff: fork (new project, team's own repo
untouched) or transfer (moves the team's project itself) into a target
namespace, selectable per action (kind-herding-cookie.md §0.5). Default
mode follows team size — fork for multi-member teams (a solo transfer
would strand the rest of the team without their repo), transfer for solo
teams — but the radio group always lets the caller override it.

## workspace-gitlab-section.tsx

### `export async function WorkspaceGitlabSection({ workspaceId, workspaceTitle }: Workspace...`

The backend answers 409 when the caller has no GitLab team in this
workspace; allSettled turns that (or any failure) into a quiet message
instead of taking the whole dashboard down.
