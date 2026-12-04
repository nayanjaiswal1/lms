# frontend/components/labs/kinds/debug

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## debug-change-viewer.tsx

### `studentDiff: string`

The student's own diff; empty when the workspace is gone.

### `export function DebugChangeViewer({ studentDiff, referenceDiff }: DebugChangeViewerProp...`

Per-file diff viewer: Your fix / Reference fix, plus side-by-side on wide screens.

## debug-check-bar.tsx

### `variant?: ComponentProps<typeof Button>["variant"]`

Button variant; the primary default when omitted.

### `cooldownUntil: number`

Epoch ms until which the server refuses another Check.

### `export function DebugCheckBar({ variant, isChecking, cooldownUntil, onCheck }: DebugChe...`

The single batch Check: grades the whole workspace in a clean room.

## debug-check-notice.tsx

### `export function DebugCheckNotice({ problem, message, onRetry }: DebugCheckNoticeProps) {`

Strip under the toolbar when the last Check could not run.

## debug-debrief.tsx

### `export async function DebugDebrief({ sessionId }: LabDebriefProps) {`

Post-completion debrief: what the root cause was, and the reference fix beside the student's own diff.

### `const data = await apiGet<DebugDebriefResponse>(`

The debrief is a bonus on the result page — never fail the page over it.

## debug-diff-view.tsx

### `export function DebugDiffView({ rows, label, emptyMessage }: DebugDiffViewProps) {`

One file's diff with line numbers. The +/- markers stay as text so colour is
never the only signal; long lines wrap, so nothing is clipped or scrolled sideways.

### `key={i}`

Diff rows have no identity beyond their position.

## debug-failure-list.tsx

### `export function DebugFailureList({ failures }: DebugFailureListProps) {`

Failing checks from the last Check, as the grader's author messages.

## debug-finish-bar.tsx

### `enabled: boolean`

All required tasks passed — Finish only appears enabled then.

### `export function DebugFinishBar({ sessionId, enabled, onAuthExpired }: DebugFinishBarPro...`

Finish ends the session as completed (POST /end), tears the sandbox down
and unlocks the debrief. The course module was already credited when the
required tasks passed.

## debug-ide-frame.tsx

### `reloaded: boolean`

After a manual reload the iframe uses the fresh-token URL.

### `export function DebugIdeFrame({ ide, sessionId, labId, reloaded }: DebugIdeFrameProps) {`

The browser IDE (openvscode-server) served through labproxy like a preview
port. The iframe src is fixed after the first token mint so VS Code never
reloads on its own; a hidden iframe renews the origin cookie every 4 minutes.
The parent remounts this (key) to reload.

### `const freshSrc = reloaded || reloadKey > 0`

The IDE sometimes comes up blank on first load; retries use the fresh-token URL.

### `e.currentTarget.focus()`

Hand keyboard focus to VS Code so Ctrl+P and friends reach it, not the page.

### `<iframe`

Unsandboxed on purpose: a 204 from our own labproxy whose only job is
to re-set the IDE origin's cookie via the preview-auth redirect.

## debug-ide-unavailable.tsx

### `onRetry: () => Promise<unknown>`

Re-mints the IDE token; the frame renders again once it succeeds.

### `export function DebugIdeUnavailable({ sessionId, labId, onRetry }: DebugIdeUnavailableP...`

Shown when the IDE token cannot be minted (the session ended or its sandbox
is gone). Offers a retry for a transient failure, or ending the session so
the student can start a fresh one from the lab page.

## debug-main.tsx

### `leading?: ReactNode`

Left of the IDE/App tabs: panel toggle + progress.

### `trailing?: ReactNode`

Right end of the row: Check / Finish.

### `variant?: "classic" | "mission"`

"mission" is the dense layout of the mission workspace: Code | Live preview, one slim row.

### `export function DebugMain({`

IDE / App tabs with the IDE reload + pop-out actions on the same row. Both
panes stay mounted (forceMount + hidden) so switching tabs never reloads
VS Code or the running app.

## debug-shell.tsx

### `notice?: ReactNode`

Optional strip above the split (grader problems).

### `panel: ReactNode`

Ticket / checks / write-up tabs.

### `children: (panelToggle: ReactNode) => ReactNode`

The IDE + app area; receives the panel toggle so it can sit in its own tab row.

### `export function DebugShell({ notice, panel, children }: DebugShellProps) {`

LeetCode-style split: description panel on the left, IDE on the right, a
draggable divider between them and no chrome of its own. The panel
collapses on md+ and becomes a bottom sheet below md (closed by default).

## debug-side-panel.tsx

### `export function DebugSidePanel({ passed, total, ticket, checks, writeup }: DebugSidePan...`

Ticket / Checks / Write-up as tabs — one section visible at a time.

## debug-task-list.tsx

### `dense?: boolean`

Mission rail: no progress header, tighter rows.

### `export function DebugTaskList({`

Compact checks list: one flat row per task, failures from the last Check inline.

## debug-ticket-panel.tsx

### `export function DebugTicketPanel({ title, brief }: DebugTicketPanelProps) {`

The incident ticket the student starts from — reporter, severity, then the authored brief.

### `const hasOwnTitle = /^#\s/.test(body)`

A brief that opens with its own "# Title" already names the incident.

## debug-workspace.tsx

### `export function DebugWorkspace(props: LabKindWorkspaceProps) {`

Workspace of the "debug" lab kind: ticket + checks + write-up in a collapsible
side panel, browser IDE / running app full width. A server-side
reset bumps resetNonce, which remounts this body so all state restarts.

## debug-writeup-panel.tsx

### `export function DebugWriteupPanel({`

Write-up step: AI reviews INCIDENT.md against the rubric (AI content = cyan surface).

## debug-writeup-review-card.tsx

### `export function DebugWriteupReviewCard({ result }: DebugWriteupReviewCardProps) {`

One AI write-up review: verdict, feedback and the rubric points it credited (AI = cyan surface).

## lab-markdown.tsx

### `dense?: boolean`

Mission rail: 12px body on 20px lines instead of 14px on 24px.

### `const LAB_PROSE = [`

Compact reading scale for a narrow panel: 14px body on 24px lines, a 16px
title, 12px uppercase section labels, 0.85em mono code chips. Global `p`/`code`/`pre`
base styles are sized for full-width pages, so they are overridden here.

### `const LAB_PROSE_DENSE = LAB_PROSE.replaceAll("leading-6", "leading-5").replace("text-sm...`

The same prose at the dense scale: every leading-6 / text-sm of LAB_PROSE tightened one step.

### `export function LabMarkdown({ children, dense = false }: LabMarkdownProps) {`

Lab-authored markdown (ticket, root cause). Raw HTML stays escaped by react-markdown.
