# frontend/components/labs

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## active-labs-bar.tsx

### `export function ActiveLabsBar() {`

Persistent surface for the user's one active lab session — the backend
allows only one at a time (labs.Service.StartSession). Seeded from the
server via LabProvisioningProvider's initialSession (getActiveLabSession),
so a lab left running stays resumable or endable across a page refresh or
a fresh login, not just something remembered in this browser tab.
Provisioning sessions are owned by LabProvisioningWatcher's toast instead —
this only renders once there's something to resume or close. Hidden while
the user is already on that session's own page — the lab environment there
has its own end/pause controls, so a duplicate floating bar is just clutter.
Same for a lesson embedding the lab.
It is the same pill the lesson's docked console shows (LabSessionPill), so a
running lab looks and moves the same on every page; here it also names the lab
and offers Resume.

### `if (session.lab_id === currentPageLabId) return null`

A lesson that embeds this lab shows its own floating pill (status, timer, End Lab), so this one would be a duplicate.

### `if (!isExpanded) {`

By default only the lab's icon (with a status dot) floats here; a click opens the details.

### `<LabSessionPill className="above-bottom-nav flex h-auto py-3.5">`

Visible on every viewport here (the lesson's copy is desktop-only); above the mobile bottom-nav.

## clear-active-lab-session.tsx

### `export function ClearActiveLabSession({ sessionId }: ClearActiveLabSessionProps) {`

Reaching the result page always means this session is terminal server-side —
whether the user ended it themselves, it auto-expired while they were
elsewhere, or they clicked "Resume" on a stale ActiveLabsBar entry and got
redirected here instead. LabProvisioningContext is seeded once in the root
layout and never refetched on client-side navigation, so nothing else
clears its stale "running" entry for this session. No server-component or
URL-state equivalent exists for syncing this client-only global store.

## editor-settings-menu.tsx

### `const keepOpen = (e: Event) => e.preventDefault()`

Keeps the menu open across toggles (VS Code settings behavior): Radix
closes the menu on every item select unless the select is prevented.

### `export function EditorSettingsMenu() {`

VS Code-style editor preferences gear. Settings persist in localStorage and
apply live to every Monaco editor and terminal via the shared settings store.

## filter-select.tsx

### `export function FilterSelect({ allValue, label, allLabel, value, options, onChange }: F...`

A labelled filter select whose first entry clears the filter (`allValue`).

### `<SelectValue>{shown}</SelectValue>`

Explicit label: the portaled items aren't mounted while closed, so the value would render blank.

## hint-drawer.tsx

### `export function HintDrawer({`

HintDrawer — AI content, so .ai-surface/.ai-badge (cyan), never amber
(frontend/CLAUDE.md's amber-is-human / cyan-is-AI rule). Each POST
.../hint call always advances one level (1 -> 2 -> 3); this only ever
shows a "get the next hint" action, never a level picker.

## lab-console-workspace.tsx

### `export function LabConsoleWorkspace({`

Google Cloud Skills Boost style layout: every task is visible at once in a
scrollable checklist with its own "Check my progress" action, and the
terminal/editor lives in a bottom drawer the student can collapse, open, or
expand — instead of the split layout's side-by-side task list + workspace.

## lab-container-workspace.tsx

### `previewPort: number`

Container port of the lab's running app; 0 hides all preview UI.

### `hasCluster: boolean`

Whether the lab's environment has kubectl/a cluster — hides the
 Resources tab and the file editor's Validate button when false, since
 both endpoints 500 on a plain container (see backend hasKubectl).

### `export function LabContainerWorkspace({`

Composes the terminal alongside the file explorer/editor and cluster
resources panel as tabs. The terminal stays mounted (never unmounted)
under an `invisible` class when another tab is active — unmounting it
would tear down its WebSocket connection. The terminal's WebSocket hook is
owned here (not inside LabTerminal) so its connection status and the task
Check action can live in this persistent tab-bar header instead of a
second header duplicated inside the terminal itself.

### `const [activePanel, setActivePanel] = useState<Panel>(previewPort > 0 ? "files" : "term...`

Web labs (previewPort > 0) open on the IDE view — editor + live app —
since that's where all their work happens; pure terminal labs (k8s)
keep the terminal front and center.

### `const filesState = useLabFiles(sessionId, true)`

Always autoload the file list (not just for web labs) so Ctrl+P quick
open can search files before the Files tab is ever visited.

### `if (panel === "files") filesState.loadFiles()`

Re-list on every visit: the terminal writes files behind the tree's back.

### `function onTabKeyDown(e: React.KeyboardEvent, index: number) {`

WAI-ARIA tablist pattern: arrow keys move focus and selection between
tabs, Home/End jump to the ends — Tab key alone only stops once at
whichever tab is currently selected (roving tabindex below).

### `headerSlot ? "h-full min-w-0 flex-1" : "shrink-0 border-b border-border bg-card px-2",`

In the console header the bar shares one row with the panel controls.

### `"flex items-center gap-1.5 px-3 py-1.5 text-xs font-medium border-b-2 -mb-px",`

Compact tabs: desktop-only surface, no 44px touch-target here.

### `<LabQuickOpen`

Ctrl+P go-to-file; opening a result jumps to the Files panel.

### `inert={activePanel !== "terminal"}`

Terminal stays mounted under the other tabs (see comment above) —
inert keeps its focusable xterm.js input out of the tab order and
off pointer events while hidden, instead of leaving a keyboard
trap a Tab press could land in without any visible focus ring.

## lab-environment-top-bar.tsx

### `export function LabEnvironmentTopBar({`

Lab session header. Reset is a quiet icon action; End Lab is the one labelled, bordered action.

## lab-environment.tsx

### `labUi?: DebugUiMode`

The org's debug workspace mode, resolved server-side.

### `const hasOwnTopBar = usesMissionWorkspace(lab.lab_type, labUi)`

The mission workspace brings its own header (timer, Ship, Reset).

### `const endAndGoToResult = async () => {`

Clearing LabProvisioningContext happens on the result page itself
(ClearActiveLabSession), not here — that page is the one guaranteed
destination for every path off a terminal session (manual end, discovered
auto-expiry, stale resume), so it's the single place that needs to know.

## lab-file-editor.tsx

### `onValidate?: () => void`

Manifest validation (kubectl dry-run) for guided container labs; omit to hide the button.

### `<span className="flex min-w-0 items-center gap-0.5 text-xs font-mono text-muted-foregro...`

VS Code-style breadcrumb: path segments with chevron separators.

## lab-file-tabs.tsx

### `"group flex max-w-48 shrink-0 items-center gap-1.5 border-r border-border px-3 py-1.5 t...`

Compact VS Code-style tabs: this surface is desktop-only (the
workspace shows a "larger screen" notice on mobile), so no
44px touch-target enforcement here.

### `onMouseDown={(e) => {`

VS Code behavior: middle-click closes the tab.

## lab-file-tree.tsx

### `type Draft =`

Inline create/rename input state, consolidated into one object so this
component stays within the 2-useState-per-component budget. `parent` is
the folder the entry lives (or will be created) in, empty string for root.

### `interface TreeUI {`

All remaining explorer UI state in one object (second of the two allowed
useStates). VS Code semantics: `focusedPath` is the row keyboard focus /
selection rests on, `focusedDir` is where the header New File/Folder
buttons target (last clicked folder or the parent of the last opened
file), `dropDir` is the folder currently highlighted as a drop target,
and `confirmDelete` drives the single root-level delete dialog.

### `function flattenVisible(`

The visible rows in render order — what ArrowUp/ArrowDown walk over,
exactly like VS Code's list-backed tree.

### `function focusDraftInput(el: HTMLInputElement | null) {`

Autofocus the draft input and, for renames, pre-select the basename
(everything before the last dot) so typing replaces the name but keeps
the extension — VS Code's rename behavior. Guarded by a data attribute
because ref callbacks re-run on every render.

### `setUi((prev) => {`

Keep expansion/focus pointing at the renamed folder (and anything
under it) so the tree doesn't collapse after a rename.

### `function handleDrop(e: React.DragEvent, targetDir: string) {`

Moves a dragged file/folder into targetDir by reusing the rename/move
endpoint — the backend's `mv` already relocates directories with all
their contents in one call.

### `function onTreeKeyDown(e: React.KeyboardEvent) {`

Single keydown handler on the tree container (VS Code's list keyboard
model): arrows move a focus cursor over the visible rows, Left/Right
collapse/expand, Enter/Space activates, F2 renames, Delete deletes.

### `function renderGuides(depth: number) {`

Vertical indent guides, one per ancestor level, matching VS Code's
tree guides. 14px per level (10px guide column + 4px flex gap), so no
unbounded inline padding style is needed anymore.

### `const Icon = getFileIcon(draft.value || "file", isFolder ? "dir" : "file");`

Live icon preview: the icon tracks the typed extension, like VS Code.

### `if (e.currentTarget.dataset.done !== "1") submitDraft();`

Escape/Enter mark the input done before this fires; without
the guard a commit would run twice (or after a cancel).

### `const dropTargetDir = isDir ? node.path : parentOf(node.path);`

Dropping onto a file targets its parent folder (VS Code behavior)
instead of falling through to the root drop zone.

### `"group flex items-center gap-1 py-0.5 pl-2 pr-2 text-sm cursor-pointer select-none",`

Compact flat rows like VS Code's explorer; desktop-only surface,
so no 44px touch-target enforcement.

### `e.stopPropagation();`

Stop the drop from also bubbling to the tree's root drop zone —
otherwise a single drop fires a second, now-stale move attempt.

### `{isDir ? (`

Chevron slot: rotating chevron for folders, spacer for files so names align like VS Code.

### `<div`

Clicking empty space below the rows re-targets New File/Folder at the root, like VS Code.

### `if (e.target === e.currentTarget) setDropDir("");`

Row drag-enters stop propagation, so reaching here means the
drag is over empty space — target the root.

### `<AlertDialog`

One shared confirm dialog (driven by ui.confirmDelete) instead of a
dialog per row, so the Delete key and the context menu share it.

## lab-fixed-console.tsx

### `interface ConsoleHeaderSlots {`

The header's free areas. A workspace inside the panel portals its tab bar into `tabs` and its primary
action into `end` (see LabContainerWorkspace), so the panel needs one bar, not a title bar over a tab
bar. Both are null when the header has no room (collapsed to a side strip) or no panel is around.

### `status: HTMLElement | null`

Connection status, shown in the floating session pill when `actions` is set.

### `positions?: Position[]`

Which edges this panel may dock to, in preference order — the first
entry is the initial position. Defaults to both, starting bottom. Pass
a single entry to lock the panel there and hide the move-to-X toggle
(e.g. LessonCompilerToggle restricts this to ["right"] when
FEATURES.LESSON_COMPILER_BOTTOM_DOCK is off for the org).

### `onClose?: () => void`

Shows a close button in the header when the panel has an owning open/close toggle (e.g. LessonCompilerToggle). Omit for panels that are always mounted, like the main lab workspace console.

### `actions?: ReactNode`

Session controls (a lab's timer and End Lab), shown in a small pill floating at the bottom right, above the console, not in the bar.

### `export function LabFixedConsole({`

Google Cloud Shell style: a full-viewport panel pinned to an edge of the
browser window (bottom by default, or the right side via the dock toggle).
Rendered via a portal to <body> so it escapes the article/sidebar layout
instead of being boxed into the page's own scroll column. The free edge is
drag-resizable; the chevron collapses it to just its header bar.

### `const [sizes, setSizes] = useState({`

Remembered per-axis so swapping edges restores each axis's own last-used
size instead of carrying one number over between them (e.g. a wide
right-docked panel no longer hands its width to the bottom dock's
height, and vice versa).

### `const offset = useSyncExternalStore(`

Distance from the edge when another panel docked to the same edge first (see lib/labs/dock-stack).

### `const isMounted = useSyncExternalStore(`

False on the server and during hydration, so a lesson SSR'd with a running lab doesn't mismatch the portal.

### `const resolvedSize = layout.collapsed ? LAB_CONSOLE_COLLAPSED_HEIGHT : size`

Collapsing always shrinks to a slim bar on whichever edge the panel is
docked to (bottom -> short bar, right -> narrow bar). The header can't
fit its horizontal title row inside a 44px-wide strip, so the collapsed
header drops the title and stacks just the icon buttons vertically.

### `const reserveEdge = (node: HTMLDivElement | null) => {`

Reserves this panel's share of the docked edge (lib/labs/dock-stack sums
every panel on an edge into the <html> var globals.css pads the page
by), so the page can scroll its last lines / right column out from under
the panels. Inline ref re-runs on every render, so the reservation tracks
resize, collapse and re-dock; cleanup releases it on unmount.

### `const CollapseIcon = isRight`

A plain header button on both docks, so the bar reads as one row of controls.

### `const positionToggle = canTogglePosition && (`

Arrow-to-edge icon names the destination: where the panel will go, not where it is.

### `"my-0 shrink-0 touch-none bg-transparent border-0 transition-colors duration-fast hover...`

my-0 cancels the global hr margin (my-8).

### `<div className="ml-auto flex shrink-0 items-center empty:hidden" ref={setEndSlot} />`

Primary action (e.g. Check) a workspace portals in.

## lab-preview-pane.tsx

### `previewPort: number`

Container port the app listens on — shown as context in the toolbar.

### `ports?: LabPort[]`

Detected listening ports (sandbox workspaces). When present, the toolbar
renders a port picker and previewPort is treated as the active selection
routed explicitly through labproxy's /preview/{token}/{port}/ path.

### `export function LabPreviewPane({ sessionId, previewPort, ports, onSelectPort }: LabPrev...`

CodeSandbox-style live preview of the application running inside the lab
container, served through labproxy's authenticated /preview proxy. The
app's own dev server hot-reloads on file save; the Refresh button re-mints
the short-lived token and reloads the frame.

### `const { previewUrl, refresh, hasError } = useLabPreview(`

Explicit port routing only for sandbox (picker) mode — single-port labs
keep the original /preview/{token}/ URL resolved from the lab definition.

### `<a href={previewUrl} rel="noreferrer" target="_blank">`

External labproxy origin — next/link is for internal routes.

## lab-provisioning-watcher.tsx

### `const PROVISION_SAFETY_TIMEOUT_MS = 200_000;`

Must stay above backend's labs.ProvisionTimeoutSeconds (180s) — nested-
Docker labs on a proxied-socket host (Docker Desktop) can legitimately
take close to that full budget (a doomed scoped attempt runs to
completion before the privileged retry boots dockerd for real).

### `export function LabProvisioningWatcher() {`

Mounted once in the root layout. While the tracked session is provisioning,
reports progress via toast instead of a full-page blocking screen, so the
user can keep browsing until the lab container is ready. Once running or
paused, ActiveLabsBar takes over — this component has nothing left to watch.

### `const isInlineHosted = currentPageLabId !== null && currentPageLabId === session?.lab_id;`

Course learn pages host their own inline LabReadinessWait + router.refresh()
flow (see ModuleLabClient / LessonLabProvider) — this watcher must still
sync context status via SSE there, but must never toast/redirect on top
of it, or "ready" yanks the user off the course page into the standalone
session route. Keyed on currentPageLabId (registered by whichever
lesson's own lab component is mounted right now), not just the URL
shape — a generic "/courses/*/learn/*" pathname check can't tell "this
page's inline UI owns this exact session" apart from "I'm on some
other* lesson page that happens to embed a different lab," and would
wrongly suppress the toast (and this component's only Stop control)
for a session provisioning elsewhere entirely.

### `const sessionId = session?.session_id ?? null;`

Keyed on session_id alone — NOT on session.status. This effect's own
updateStatus() call (provisioning -> running) below would otherwise
change `session` and re-trigger this effect mid-flight, tearing down the
countdown timer it had just started. session_id never changes for a
given session, so the effect body reads `session` once (at the render
that introduced this session_id) and manages its own lifecycle from
there without needing to react to further status changes it causes itself.

### `const es = new EventSource('/api/labs/sessions/${sessionId}/events', {`

Relative same-origin URL, proxied to the backend by next.config.ts's
rewrites() — a direct cross-site EventSource to NEXT_PUBLIC_API_URL
never carries the SameSite=Lax auth cookie, same root cause as
lib/client/api.ts's apiFetch.

### `const handleStop = () => {`

Self-service escape hatch: a provisioning session can only ever be
ended, never resumed (there's nothing running yet), so this is the
one place a user stuck behind a hung provision — or one that's simply
not theirs to wait on right now — can free themselves up to start a
different lab instead of waiting out PROVISION_SAFETY_TIMEOUT_MS.

### `safetyTimer = setTimeout(reportFailed, PROVISION_SAFETY_TIMEOUT_MS);`

The connection can drop for transient reasons (proxy hiccup, brief
network loss); the browser retries EventSource automatically, so we
don't treat onerror as a hard failure. The safety timeout below is the
real backstop against a lab that never resolves.

### `}, [sessionId, router, updateStatus, clear, isInlineHosted]);`

`session` is intentionally excluded: this effect must key on sessionId
alone (see comment above `sessionId`'s declaration) — reacting to
session.status changes here is exactly the bug this is avoiding.

## lab-quick-open.tsx

### `export function LabQuickOpen({ files, onOpen }: LabQuickOpenProps) {`

VS Code's Ctrl+P "Go to File" for the lab IDE. Self-contained: owns its
open/query state and the global shortcut listener; hosts just mount it with
the file list and an open callback.

### `const [state, setState] = useState({ open: false, query: "", index: 0 })`

Single state object (open + query + highlighted row) to stay inside the
2-useState budget and reset the highlight atomically with each keystroke.

### `useEffect(() => {`

Global Ctrl+P/Cmd+P. Capture phase so it wins over Monaco's key handling
when the editor has focus; no non-effect equivalent for window listeners.

### `.sort((a, b) => {`

Filename hits above path-only hits, then shorter paths first — the
ponytail version of VS Code's fuzzy scoring.

### `<Input`

No autoFocus needed: Radix DialogContent focuses the first focusable element on open.

## lab-readiness-inline.tsx

### `export function LabReadinessInline({ sessionId, onReady, onFailed }: LabReadinessInline...`

Course-page counterpart to <LabReadinessWait> — same useLabReadiness SSE
wait, but scoped to the lab card's own footprint instead of a fixed
full-screen takeover, so the rest of the lesson (nav, header, article)
stays visible while the session provisions.

## lab-readiness-wait.tsx

### `missionTitle?: string`

Title of a mission-mode lab: shows the "Building your mission" screen instead of the spinner.

### `export function LabReadinessWait({`

Full-screen takeover for the dedicated /labs/sessions/[sessionId] route —
that route *is* the lab, so covering the viewport while it provisions is
correct there. Course-page callers (LessonLabHero, ModuleLabClient) use
<LabReadinessInline> instead, which shares useLabReadiness but stays
scoped to the lab card's own footprint.

### `<div aria-hidden className="absolute inset-0 flex flex-col opacity-20 blur-sm pointer-e...`

Blurred skeleton of the lab layout behind the loading indicator

## lab-reset-button.tsx

### `busy: boolean`

Any in-flight session action (ending or resetting) disables the button.

### `export function LabResetButton({ resetsLeft, busy, isResetting, className, onReset }: L...`

Quiet icon action that confirms before resetting the lab; hidden once no resets are left.

## lab-resources-panel.tsx

### `function groupByKind(resources: LabResourcesData | null): Map<string, ResourceItem[]> {`

Groups the raw kubectl List response's flat `items` array by kind for a
scannable read-only view. Refresh-on-demand only — no watch/stream.

## lab-session-pill.tsx

### `bottom?: number`

Resting distance from the window's bottom edge, in px (above a docked console). Omit to position with `className`.

### `statusRef?: (node: HTMLDivElement | null) => void`

Receives the node a workspace portals its connection status into; omit when `children` carry their own status.

### `className?: string`

Overrides the default desktop-only visibility and placement.

### `movable?: boolean`

False drops the drag grip (the collapsed icon-only form has no room for it). Default true.

### `children: ReactNode`

Session controls: tasks, timer, End Lab.

### `export function LabSessionPill({ bottom, statusRef, className, movable = true, children...`

ponytail: the dragged offset lives in this component only, so it resets on reload; saving it on the account
is the upgrade if people ask for it.
The running lab's floating session pill. Drag the grip (or focus it and use the arrow keys) to move it.

### `function move(dx: number, dy: number) {`

Shifts by (dx, dy), stopping at the window edges.

## lab-start-button.tsx

### `lab: Pick<Lab, "id" | "title" | "lab_type">`

Only what starting needs — catalog rows have no tasks/description.

### `idleVariant?: ButtonProps["variant"]`

Style while idle; an active (resumable) lab always uses the primary style.

### `export function LabStartButton({ lab, className, label = "Launch Lab", idleVariant, siz...`

Starts a lab session. Code-type labs are ready immediately, so we route
straight there. Every other lab type provisions a container in the
background — LabProvisioningWatcher (mounted in the root layout) tracks
readiness via toast so the user isn't stuck on a blocking full-page spinner
and can keep browsing until the environment is ready.
The backend only allows one active lab per user (labs.Service.StartSession),
so this button has three states beyond idle: provisioning this lab, this
lab already running/paused (resumable), or a *different* lab active
elsewhere. That last case stays clickable — it offers a way out (end the
other lab and switch, or jump to resume it) instead of just sitting
disabled with no path forward.

## lab-task-checklist.tsx

### `scrollable?: boolean`

Bound the list in a ScrollArea filling its parent (default — for use
 inside a fixed-height box). Pass false to render as plain flow content
 that scrolls with the page instead (the course notes embed).

### `onHint?: (taskId: string) => void`

AI hint button per pending task (docs/labs.md "AI Integration" § Hint
System). Omit to render the checklist with no hint affordance at all —
kept optional so existing callers (e.g. the course notes embed) are
unaffected until they opt in.

### `hintsUsedByTask?: Record<string, number>`

hints_used per task_id — drives the "Hint (n/max)" label and disables
 the button once a task's hints are exhausted. Required when onHint is
 provided.

### `export function LabTaskChecklist({`

Google Cloud Skills Boost style checklist: every task is visible at once
with its own "Check my progress" action.

## lab-task-panel.tsx

### `onHint?: (taskId: string) => void`

AI hint button for the selected pending task — same contract as
 LabTaskChecklist's onHint; omit for no hint affordance.

### `hintsUsedByTask?: Record<string, number>`

hints_used per task_id, drives the "Hint (n/max)" label.

## lab-terminal.tsx

### `"use client"`

requires: pnpm add @xterm/xterm @xterm/addon-fit @xterm/addon-web-links
Import this component via next/dynamic({ ssr: false }) in parent components.

### `import "@xterm/xterm/css/xterm.css"`

CSS must be imported statically so Next.js bundles it.
If the package is not yet installed, run: pnpm add @xterm/xterm

### `hasGivenUp?: boolean`

True once automatic reconnect attempts are exhausted — see useLabTerminal.

### `giveUpReason?: string | null`

Specific reason retrying cannot help (limit, revoked session); shown instead of the generic text.

### `sendText: (text: string) => void`

Types text into the shell — used to insert a file path dropped from the tree.

### `export function LabTerminal({ containerRef, isConnected, hasGivenUp, giveUpReason, reco...`

Presentational only — the WebSocket connection (useLabTerminal) is owned by
LabContainerWorkspace so its connection status can be shown in that
component's persistent tab-bar header instead of a second header here.

### `sendText(path.includes(" ") ? ''${path}'' : path)`

VS Code behavior: dropping a file inserts its path at the prompt so
the user can run it — it never auto-executes.

## lab-timer.tsx

### `className={cn(`

The countdown derives from Date.now(), so the server-rendered text is
always a few seconds ahead of the client's first render. Without this,
React throws a hydration mismatch and regenerates the ENTIRE client
tree, silently discarding sibling state (e.g. the lab file tree's
initial load). The next interval tick corrects the text anyway.

## lab-workspace-content.tsx

`LabSharingBar` lives here, not on the full-screen page, because the lab inside a lesson uses this component too. A learner must see a request to watch, and who is watching, wherever their terminal is open.

### `export function LabWorkspaceContent(props: LabWorkspaceContentProps) {`

Entry point for a running lab's workspace. Lab kinds registered in
LAB_KIND_WORKSPACES (debug, ...) render their own full-screen workspace;
every other lab type keeps the standard task-panel + code/container
workspace. Hosts (the full-screen `LabEnvironment`, or an inline course
embed) provide their own chrome around it. Must be rendered inside a
`flex flex-col` container.

### `if (!kindBlock) return <KindEmbedNotice sessionId={session.id} />`

Embeds (course notes) don't carry the kind block and can't fit an IDE.

## mission-build-screen.tsx

### `const PROGRESS_CEILING_PERCENT = 95`

The bar tops out here until the real ready signal arrives.

### `const ESTIMATE_SECONDS = 40`

Seconds at which the estimate reaches the ceiling (a typical cold start).

### `export function MissionBuildScreen({ title }: MissionBuildScreenProps) {`

Full-screen "Building your mission" shown while the sandbox provisions, for
orgs on the new debug UI. Step and bar advance with elapsed time (an
estimate); the screen itself disappears on the real ready signal.

## sandbox-terminal-panel.tsx

### `export const MAX_SANDBOX_TERMINALS = 4`

Cap 4 terminals — each is a full bash + WebSocket into a
1-CPU/512MB container; more is a resource sink with no user demand.

### `terminalIds: number[]`

Stable ids of open terminals; each id keeps one mounted WS/shell.

### `activeTab: number | "tests"`

Active bottom-panel tab: a terminal id, or "tests".

### `testsContent: ReactNode`

Rendered inside the Tests tab (run output / submit results).

### `showTests: boolean`

Hide the Tests tab entirely (playground labs — nothing to grade).

### `export function SandboxTerminalPanel({`

VS Code-style bottom panel: terminal tabs plus an optional Tests tab. All
terminals stay mounted — inactive ones are hidden with `invisible`, never
unmounted, because unmounting tears down that tab's WebSocket and shell.

### `"flex items-center gap-1.5 pl-3 pr-1 py-1 text-xs font-medium",`

Compact tabs: desktop-only surface, no 44px touch-target here.

## sandbox-terminal-tab.tsx

### `export function SandboxTerminalTab({ sessionId }: SandboxTerminalTabProps) {`

One sandbox terminal instance. Each mount owns its own WebSocket and
short-lived token via `useLabTerminal` (the hook is fully instance-scoped),
and ttyd spawns an independent bash per connection — so N mounted tabs are
N real shells into the same container. Must stay mounted while hidden or
its connection (and shell) dies with it.

## sandbox-tests-panel.tsx

### `export function SandboxTestsPanel({ tasks, runResult, submitResult, error }: SandboxTes...`

Content of the sandbox bottom panel's Tests tab: raw sample-test output
from Run, and per-task pass/fail from Submit. Purely presentational.

## sandbox-workspace.tsx

### `selectedPort: number`

0 = follow the first detected port.

### `export function SandboxWorkspace({ sessionId, lab, onScoreChange }: SandboxWorkspacePro...`

CodeSandbox-style IDE for sandbox/playground labs: file tree + editor +
auto-detected multi-port preview on top, VS Code-style multi-terminal panel
below, with HackerEarth-style Run (visible sample tests) and Submit (batch
hidden verification) when the lab defines them. Rendered by
LabWorkspaceContent in place of the task-checklist layout; hosts provide
timer/reset/end chrome around it.

### `const activePort =`

Follow detection instead of storing it: the chosen port stays active
while it exists, otherwise fall back to the first detected port.

### `<LabFileEditor`

No onValidate: manifest validation is a guided container-lab
concern — sandbox labs check their work with Run/Submit.

## standard-lab-desktop-layout.tsx

### `export function StandardLabDesktopLayout({`

md+ arrangement of the standard lab workspace: split panels, boxed console or fixed console.

## standard-lab-workspace-types.ts

### `export interface LabVerifyBridge {`

Live verify state reported upward for hosts that need it outside this
component's own checklist/workspace rendering — e.g. the course notes
embed, where "Check my progress" cards are scattered through the lesson
body instead of living in a single checklist. Sourced from this
component's own `useLabVerify` instance so there's exactly one source of
truth: the terminal's built-in Check button and the external cards drive
(and reflect) the same state.

### `verifyError: string | null`

Message from the last failed check of `selectedTaskId`, so hosts without the workspace's alert strip can show it.

### `checkTask: (taskId: string) => void`

Selects the task (so the workspace panel targets it too) and verifies it.

### `orientation?: "horizontal" | "vertical"`

Split direction of the desktop task/workspace panels.

### `resetNonce?: number`

Increment to clear all verify state (completions, score, editor code)
after a successful server-side lab reset.

### `consoleMode?: "boxed" | "fixed"`

How a "console" layout lab renders on desktop: "boxed" keeps the
checklist + terminal drawer confined to this component's own bounded
parent (the full-screen /labs/[labId] environment). "fixed" flows the
checklist inline with the rest of the page and pins the terminal to the
bottom of the browser viewport instead (the course notes embed).

### `hideTaskChecklist?: boolean`

Skip rendering the built-in `<LabTaskChecklist>` in the fixed console
branch. Used by the course notes embed, which renders its own scattered
per-task cards instead — driven by `onVerifyStateChange` below rather
than a second checklist.

### `consoleActions?: ReactNode`

Extra controls in the fixed console's header bar (consoleMode "fixed").

### `kindBlock?: LabKindBlock`

Kind-specific block from GET /sessions/:id; only lab kinds read it.

### `labUi?: DebugUiMode`

The org's debug workspace mode (GET /sessions/:id -> lab_ui); only lab kinds read it.

### `onReset?: () => void`

Reset affordance for kind workspaces that replace the host's top bar.

## standard-lab-workspace.tsx

### `export type { LabVerifyBridge, LabWorkspaceContentProps }`

The session-agnostic core of a running lab: task panel + code/container
workspace with verification wiring. Owns `useLabVerify`; hosts (the
full-screen `LabEnvironment`, or an inline course embed) provide their own
chrome (top bar, dialogs, navigation guards) around it. Must be rendered
inside a `flex flex-col` container.

### `if (lab.lab_type === "sandbox" || lab.lab_type === "playground") {`

Sandbox/playground labs get the CodeSandbox-style IDE instead of the
task-checklist layout — no per-task Check; grading (if the lab has tasks)
happens through the workspace's batch Submit. Early return is safe here:
every hook above has already run unconditionally.

### `taskId={hideTaskChecklist ? undefined : (selectedTaskId ?? undefined)}`

Hosts that list tasks inline (hideTaskChecklist) carry the Check button there.
