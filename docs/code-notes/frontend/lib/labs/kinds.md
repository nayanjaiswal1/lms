# frontend/lib/labs/kinds

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## catalog.ts

### `categories: string[]`

Catalog categories that belong to this group, in display order.

### `export interface LabKindCatalogConfig {`

Per-kind catalog extras: filter options and the learning-path grouping.

### `export const LAB_KIND_CATALOG: Partial<Record<LabType, LabKindCatalogConfig>> = {`

Lab kinds that appear in the catalog. A new kind adds one entry here.

### `export function groupCatalog(entries: LabCatalogEntry[]): GroupedCatalog[] {`

Buckets entries by their kind's learning-path groups; unknown categories land in "Other".

## debug-mission.ts

### `export const MISSION_AUTO_SUBMIT_LEAD_SECONDS = 20`

Mission workspace of the debug lab kind (org setting Labs > debug UI = "new").
Server counterparts: backend/internal/labs/mission.go.
Auto-submit fires this long before the server deadline: the grade is a clean-room
run that takes a while and the server only accepts a Check that starts before the
deadline, so submitting at 0 would always be refused.

### `export const MISSION_WARNING_SECONDS = 120`

The timer turns destructive below this.

### `export const ACTIVITY_FLUSH_INTERVAL_MS = 5_000`

Activity reporting: batched, flushed this often (server cooldown is 2s per session).

### `export const ACTIVITY_MIN_AWAY_MS = 1_000`

A tab-away shorter than this is a glance, not a signal.

### `export interface ActivitySummary {`

Response of GET /sessions/:id/activity.

### `export const ACTIVITY_DISCLOSURE =`

Shown on the briefing and the result page: exactly what is recorded.

### `export const MISSION_BUILD_STEPS = [`

Steps of the build screen shown while the sandbox starts (a progress estimate,
advanced by elapsed time; the last step waits for the real ready signal).

### `export function formatMissionClock(totalSeconds: number): string {`

mm:ss, or h:mm:ss from an hour up — the mission clock face.

## debug-results.ts

### `export function parseCheckFailures(stdout: string | undefined): CheckFailure[] {`

Extracts `FAIL <check name>: <author message>` lines from a grader's stdout.

## debug-ticket.ts

### `export const RESTART_COMMAND = "mf-svc restart-workspace"`

Shell command (in the lab terminal) that restarts every scenario-owned service.

### `export const RESTART_NOTE =`

Shown under every debug ticket: the app does not reload itself after an edit.

### `body: string`

Brief markdown with the metadata lines removed (they render as header chips).

### `const META_LINE = /^\s*(?:[-*]\s+)?(?:\*\*|__)?(severity|reporter)(?:\*\*|__)?\s*:\s*(?...`

Matches "Severity: P1", "**Severity:** P1", "- **Reporter**: Dana (Support)".

### `export function parseTicketMeta(brief: string): TicketMeta {`

Pulls optional Severity/Reporter lines out of a ticket brief; the rest stays markdown.

## debug.ts

### `export interface DebugDebriefResponse {`

Response of GET /sessions/:id/debrief for a debug lab (completed only).

### `writeup_review?: WriteupReviewResult`

Latest persisted write-up review, when the student submitted one.

### `export interface WriteupReviewResult {`

Response of POST /sessions/:id/writeup-review.

### `export const DEBUG_WRITEUP_MAX_REVIEWS = 3`

Backend caps fresh write-up reviews per session at 3.

### `export const DEBUG_WRITEUP_FILE = "INCIDENT.md"`

Path of the write-up file the reviewer reads (labkinds.DebugKind).

### `export const DEBUG_CATALOG: LabKindCatalogConfig = {`

Learning path from docs/debug-labs.md §5 — a recommended order, not gated.

## diff.ts

### `lineNumber: number | null`

Line number in the new file (add/context) or the old file (remove); null on hunk headers.

### `export function parseUnifiedDiff(diff: string): DiffFile[] {`

Splits a unified diff into per-file row lists with line numbers. The git
header lines (diff --git, index, ---/+++, mode lines) are consumed, not rendered.

### `if (line.startsWith("\\")) continue // "\ No newline at end of file"`

git metadata before the first hunk

### `if (line.startsWith("+")) {`

"\ No newline at end of file"
