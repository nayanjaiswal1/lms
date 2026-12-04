# frontend/components/workspace/dashboard

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## burndown-chart-inner.tsx

### `export default function BurndownChartInner({ burndown }: { burndown: DayPoint[] }) {`

A continuous daily trend (not discrete categories, unlike
assignment-burndown-inner.tsx's grouped bars) — a line chart is the right
mark shape here.

## csv-export-buttons.tsx

### `export function CSVExportButtons({ workspaceId }: { workspaceId: string }) {`

Manager+ (contract-phase5.md 5d) — kept on the dashboard rather than the
owner-only Settings page, since this export is manager-gated at the API,
not owner-gated, and Settings never opens for a non-owner manager to reach
it from there.

## dashboard-filters.tsx

### `export function DashboardFilters({ tracks, members, showTrackFilter, showUserFilter }: ...`

URL-driven (frontend/CLAUDE.md) — from/to/track/user all live in the query
string so a link into the dashboard (e.g. from a digest email) can carry a
specific view. Visibility of the track/user pickers themselves is server-
resolved (D15: track leads only see their own track, members only
themselves) — this component just doesn't render controls the caller
can't use anyway.

## dashboard-health-badge.tsx

### `export function DashboardHealthBadge({ health }: DashboardHealthBadgeProps) {`

Click reveals why (contract-phase4.md 04 §5: "header with health badge
(click → reasons)").

## needs-attention-list.tsx

### `export function NeedsAttentionList({ workspaceId, needsAttention: na }: NeedsAttentionL...`

contract-phase4.md 04 §5 ("Needs attention list (rows link to the filtered
list view")) + models_phase4.go's own comment on AttentionItem ("the UI
links to the filtered list"): each section heading links to the closest
equivalent /list filter ItemFilters actually supports; individual rows
additionally deep-link straight to the item itself, since a manager acting
on one flagged item shouldn't have to find it again in a filtered list.

## plan-tree.tsx

### `export function PlanTree({ workspaceId, nodes }: PlanTreeProps) {`

contract-phase4.md 04 §5: "plan tree (expand/collapse)" — epic -> feature
-> task/bug/subtask, each node showing roll-up progress and its owner.

## team-section.tsx

### `export function TeamSection({ tracks, people }: TeamSectionProps) {`

D15 visibility: `people` may already be narrowed (own track / own row) or
empty (viewer) by the time it reaches this component — no client-side
filtering happens here, the server already decided what this caller sees.

## weekly-summary-card.tsx

### `export function WeeklySummaryCard({ workspaceId, initial }: { workspaceId: string; init...`

Manager+ only (contract-phase5.md 5c/dashboard). Cached per ISO week;
"Regenerate" is capped server-side (SummaryRegenPerDay/day).
