# frontend/components/workspace/project

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## assignment-burndown-inner.tsx

### `export default function AssignmentBurndownInner({ checkpoints }: { checkpoints: Burndow...`

Two series (open vs closed) per checkpoint — a status pair, not a
categorical set, so this reads off the semantic success/warning tokens
rather than a generic categorical ramp. Grouped bars (not a trend line):
checkpoints are discrete milestones here, not a continuous time axis, so a
line would imply a trend the data doesn't actually carry.

## assignment-burndown.tsx

### `export function AssignmentBurndown({ checkpoints }: AssignmentBurndownProps) {`

GET /api/projects/assignments/{assignmentID}/burndown legitimately returns
an empty checkpoint list today — project_checkpoints has no rows until
Batch 5 ships checkpoint CRUD and milestone->checkpoint issue mapping. This
is that clean empty state, not a workaround for a bug.

## assignment-leaderboard.tsx

### `export function AssignmentLeaderboard({ leaderboard }: AssignmentLeaderboardProps) {`

Ranked commit-count table across every team under an assignment —
GET /api/projects/assignments/{assignmentID}/leaderboard. LeaderboardRow
carries no is_free_rider field of its own (unlike ContributionRow), so the
same "zero commits" signal the backend uses for IsFreeRider is derived
here from commit_count === 0, shown as a subtle badge — not the alarming/
punitive red a "0 commits" flag could otherwise read as.

## assignment-tabs.tsx

### `const TAB_VALUES = ["teams", "checkpoints", "originality", "insights"] as const;`

One route per tab (/groups/<id>/projects/<id>, …/checkpoints, …/originality, …/insights) so a shared link or a
refresh lands on the same section. Only the active tab's content is rendered.

## checkpoint-dialog.tsx

### `function isoToLocalInput(iso: string | null): string {`

datetime-local <-> ISO conversion — matches edit-assignment-panel.tsx's
own localInputToIso/isoToLocalInput convention exactly.

### `checkpoint?: ProjectCheckpoint;`

Editing an existing checkpoint — omit to render the "create" form.

### `nextPosition?: number;`

Next free position — only used for the create form's default.

### `export function CheckpointDialog({ assignmentId, checkpoint, nextPosition = 1 }: Checkp...`

One dialog handles both create and edit — the field set is identical
either way (only defaultValues and the action called on submit differ), so
a single component avoids duplicating the ~10-field form twice.

### `const result = checkpoint`

Position has no place in CheckpointPatch (backend/internal/gitlab/
models.go — confirmed by reading it directly, not assumed): it's only
ever set at creation time, so the field below is create-only and never
sent on an update.

### `{!checkpoint && <FormInputField control={form.control} label="Position" name="position"...`

Position is create-only — see onSubmit's own comment on why
it's never part of the update payload.

## checkpoint-list.tsx

### `const PROPOSAL_KINDS = new Set(["design_review", "architecture_review"]);`

A design_review/architecture_review checkpoint is settled by proposal
voting (DesignProposalStaffPanel), not an MR submission — same "kind
changes what's shown" split the backend's CheckpointKindNeedsProposal
encodes.

### `export function CheckpointList({`

Staff checkpoint CRUD + per-checkpoint submissions, embedded directly under
each checkpoint card rather than behind a separate expand/collapse toggle —
an assignment has few enough checkpoints that always showing submissions
needs no extra client-side "which one is open" state at all.

## checkpoint-submissions.tsx

### `export function CheckpointSubmissions({`

Per-checkpoint submission view (staff): every team's MR state, approval
progress, CI status, and the Merge/Grade/Comment actions — one
<SubmissionRow> per team, this component just supplies the team name join
(submissions carry team_id only, not a name) and the empty state.

## create-assignment-form.tsx

### `const DEFAULT_INSTALLATION_VALUE = "__default__";`

Sentinel for "follow the org's default connection" — Radix Select's
SelectItem rejects an empty-string value, so this is translated back to
`undefined` (omit installation_id entirely) at submit time.

### `function localInputToIso(value: string): string | null {`

datetime-local inputs work in local time with no timezone suffix; the API
exchanges UTC ISO strings, so convert at the edges (matches
app/(app)/groups/[groupId]/edit-group-panel.tsx's convention).

## design-proposal-panel.tsx

### `export function DesignProposalPanel({ proposals, checkpointId, workspaceId, currentUser...`

Team-member view of a design/architecture review checkpoint: submit a
proposal, vote on teammates' proposals, see which one staff accepted.
Accepting itself is staff-only (design-proposal-staff-panel.tsx).

## design-proposal-staff-panel.tsx

### `export function DesignProposalStaffPanel({ proposals, teamsById }: DesignProposalStaffP...`

Staff view of every team's proposals against one design/architecture
review checkpoint — grouped by team, ranked by vote count within each
(ListAllDesignProposals already orders that way server-side).

## new-project-view.tsx

### `defaultGroupId?: string;`

Preselects this group in the picker (the per-group "New project" entry).

### `export async function NewProjectView({ defaultGroupId }: NewProjectViewProps) {`

Body of both /groups/projects/new and /groups/[groupId]/projects/new.

### `const groupOptions = flattenGroupOptions(buildGroupTree(groups.filter((g) => g.access !...`

Only groups the viewer can run a project in; the ancestors the API adds for context carry access "none".

## originality-match-row.tsx

### `function similarityBand(similarity: number): "warning" | "destructive" {`

A single 0–1 Jaccard similarity per row is a magnitude, not a category —
per the dataviz skill's form heuristic this is an inline meter (reusing
globals.css's .progress-track/.progress-fill), not a chart. Color is a
status encoding (concern level), not sequential magnitude: every match
here already crossed the backend's 0.6 report threshold (originality.go's
originalityMatchThreshold), so the meaningful split is "flagged" (warning)
vs. "near-duplicate" (destructive) rather than a smooth low->high ramp.

## originality-report.tsx

### `function ScanPoller({ status }: { status: string }) {`

Auto-refreshes the page while the latest scan is still pending/running —
same setInterval(() => router.refresh()) shape as RefreshPoller
(components/assessments/eval-poller.tsx), this codebase's established
convention for "async job in progress, poll for completion" on a
server-rendered page. Kept as a private helper here (not its own file)
since it's a one-line wrapper only OriginalityReport ever mounts — mirrors
team-card.tsx's own private RenameTeamDialog helper.

### `if (document.visibilityState === "visible") router.refresh();`

Each tick re-renders the whole RSC tree; skip it while the tab is hidden.

## project-detail.tsx

### `export async function ProjectDetail({ project, activeTab }: ProjectDetailProps) {`

Detail view shared by /groups/[groupId]/projects/[id] and the group-less
/groups/projects/[id]; links stay under whichever URL space the project lives in.

### `const proposalCheckpoints = checkpoints.filter((cp) => cp.kind === "design_review" || c...`

design_review/architecture_review checkpoints are settled by proposal
voting, not an MR submission.

## projects-overview.tsx

### `export function ProjectsOverview({ projects, newHref }: ProjectsOverviewProps) {`

Project cards with a "New project" action and an empty state; shared by the
org-wide list and the per-group list.

## submission-row.tsx

### `function mergeBlockedReason(row: ProjectTeamCheckpoint, checkpoint: ProjectCheckpoint, ...`

Why the Merge button is disabled, mirroring Service.TryMergeCheckpoint's
own gate (service_checkpoint.go) so the UI never offers a click the
backend would reject anyway — checked in the same order the backend
checks it (already merged/graded, no MR, approvals, CI).

## template-sync-button.tsx

### `export function TemplateSyncButton({ assignmentId }: TemplateSyncButtonProps) {`

Fire-and-confirm trigger for gitlab.template_sync — opens one cross-fork
merge request per team's fork in the background (see
service_template.go's RunTemplateSync). No live result view: the MRs land
directly on each team's own GitLab project, there's nothing on this page
to reflect back.
