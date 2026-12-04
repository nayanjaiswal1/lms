# frontend/hooks

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## use-active-anchor.ts

### `const READING_BAND = "-96px 0px -60% 0px";`

Headings count as "reached" once they cross the band between the sticky header and 40% down the viewport.

### `const next = ids.findLast((id) => inBand.has(id)) ?? active;`

the last id in page order inside the band (the furthest one the reader has reached); none inside keeps the previous one

### `export function useActiveAnchor(ids: string[]): string | null {`

The id (of `ids`) of the element the reader is currently at, for highlighting a table of contents.

## use-back-in-app.ts

### `export function useBackInApp() {`

Handler for a "Go back" button that never leaves the platform: previous page if the visitor came from the app, home otherwise.

## use-card-fields-settings.ts

### `export function useCardFieldsSettings(): {`

Live view of the persisted question-card field visibility; every consumer re-renders on change.

## use-click-outside.ts

### `export function useClickOutside<T extends HTMLElement>(onOutsideClick: () => void) {`

Detects a pointerdown outside the returned ref's element — no server-component
or hook-library equivalent exists for a global click listener. onOutsideClick is
read through a ref (matching useKeyboardShortcut's pattern) so the listener
doesn't get torn down and re-attached on every render.

## use-countdown.ts

### `export function useCountdown(untilMs: number): number {`

Whole seconds left until `untilMs` (epoch ms); 0 when elapsed or unset. Re-renders once a second.

## use-debug-check.ts

### `failures: Record<string, CheckFailure[]>`

Failing checks from the last Check, per task.

### `cooldownUntil: number`

Epoch ms until which the server refuses another Check (0 = none).

### `onDeadline: (outcome: "completed" | "expired") => void`

The deadline passed while the request was in flight (410 completed / expired).

### `function mergeResults(prev: TaskCompletion[], results: LabSubmitTaskResult[]): TaskComp...`

Folds one batch's per-task outcomes into the completions list.

### `async function submitWithTimeout(sessionId: string): Promise<ActionResult<LabSubmitResu...`

Server actions can throw (Next's "unexpected response" when the connection
drops) or never settle on a hung proxy; both must end as a retryable error,
never a spinner that only a reload clears.

### `export function useDebugCheck({`

The debug lab's Check button: batch-grades every pending task in a clean
room (POST /submit). 429 carries the cooldown's Retry-After, 503 means the
grader is at capacity. State is folded from the response, no re-fetch.

### `const [isChecking, setIsChecking] = useState(false)`

A plain flag, not a transition: the pending state must paint on the click
itself, and the ref makes a second click in the same frame a no-op.

### `function applyWriteupPass(scoreAdded: number) {`

Applies a passed write-up review (the task is identified by its grader).

### `function check(): Promise<void> {`

A second call while a Check runs joins it (callers can await the outcome).

## use-debug-session.ts

### `export function useDebugSession({`

State shared by both debug workspaces (classic and mission): the batch
Check, the write-up review and the hint ladder, wired to the same
session-expiry and result-page handling. A server-side reset bumps
resetNonce, which the workspace uses as its key so all of this restarts.

### `const onDeadline = (outcome: "completed" | "expired") => {`

The deadline hit while a request was in flight: a completed lab is a
success (debrief), an expired one still lands on its result page.

## use-editor-settings.ts

### `export function useEditorSettings(): {`

Live view of the persisted lab IDE settings; every consumer re-renders on change.

## use-editor-value-sync.ts

### `export function useEditorValueSync(value: string, onChange?: (value: string) => void) {`

Keeps Monaco uncontrolled while still following outside changes to `value`.
Replaces @monaco-editor/react's `value` prop, which overwrites fast typing with a stale render.

### `editor.pushUndoStop()`

An undoable edit, so Ctrl+Z brings back what a reset or a loaded submission replaced.

## use-finish-lab.ts

### `export function useFinishLab(sessionId: string, onAuthExpired: () => void) {`

Ends the session as completed (POST /end), which tears the sandbox down and
unlocks the debrief, then opens the result page. An already-ended session
counts as success.

## use-fullscreen.ts

### `export function useFullscreen(ref?: RefObject<HTMLElement | null>) {`

Isolated so callers never need a useEffect or another useState — the Fullscreen API's fullscreenchange event (fired on Esc, F11,
etc.) has no server-component/use()/URL-state equivalent, so a small
subscribing hook is the escape hatch for this one browser-only concern.
Full screen for `ref`'s element, or for the whole page when no ref is given.

### `void request?.catch(() => undefined);`

Refused or unsupported (some phones): the page simply stays as it is.

## use-gated-form.ts

### `export function useGatedForm(submit: (formData: FormData) => Promise<GatedState>) {`

Form state for an org action the platform may hold for approval: toasts the
outcome (saved / sent for approval / already waiting) and returns the state
so the form can show a validation error inline.

## use-grid-row-reveal.ts

### `export function useGridRowReveal(items: PathItem[], onFocus: (itemId: string) => void):...`

The grid's rows live in a shadow DOM, so getElementById can't reach them: take finder jumps (and #path-row-<id> on load)
for items this view holds, run `onFocus` (highlight) and return a request the grid table scrolls to.
The group's accordion opens itself through useRevealRow.

## use-highlight-flow.ts

### `interface Anchor {`

Viewport-relative anchor for popup positioning + context captured at selection time.

### `positionStart: number | null`

Which lesson segment the selection was made in, and which occurrence
(0-based) of `text` within that segment it was — lets a highlight on a
sentence that repeats elsewhere in the lesson be told apart from its
duplicates. Null when the selection couldn't be anchored to a segment
(e.g. selection spans outside any [data-segment-index] element).

### `existing: Highlight | null`

Set when this exact text was already highlighted on this page — lets the
popup show a distinct "already saved" state instead of a plain Save button.

### `return (`

Prefer a highlight already saved for revision over one only created by a
past "Explain" click, since that's the state most worth surfacing.
Position match takes priority so a repeated sentence elsewhere in the
lesson isn't reported as "already saved". Highlights created before
position tracking existed (position_start === null) have no anchor to
match on, so they fall back to text-only.

### `const result = await toggleRevisionAction(current.id, true, trimmedNote)`

Already highlighted on this page — update it in place instead of
creating a duplicate row for the same selected text.

## use-ide-frame-load.ts

### `const IDE_LOAD_TIMEOUT_MS = 12_000`

First wait for the IDE's load event; doubles on every automatic retry.

### `const IDE_PROBE_RETRY_MS = 3_000`

First wait before re-probing an unreachable IDE; doubles on every retry.

### `const IDE_MAX_AUTO_RETRIES = 3`

Silent reloads before the student is asked to reload by hand.

### `isReachable: boolean`

The IDE URL answered the pre-flight probe; the iframe may mount.

### `reloadKey: number`

Bumped on every reload; used as the iframe key and to pick a fresh-token src.

### `export function useIdeFrameLoad(url: string | null) {`

Load tracking for the IDE iframe. A no-cors probe runs first so the iframe
is never mounted while the proxy is unreachable (an error page would fire a
`load` event and look like success). The probe response is opaque, so HTTP
status is unreadable across the labproxy/preview origins (no CORS headers);
only network failures are caught. After mounting, the IDE sometimes comes up
blank on first load and a reload fixes it, so a missing load event reloads
with exponential backoff, then hands over to a manual button.

## use-idempotency-key.ts

### `export function useIdempotencyKey(): <T>(request: (key: string) => Promise<T>) => Promi...`

Runs a request under one Idempotency-Key per user intent: calls that overlap
(a fast double click, a retried server action) share the key, so the backend
runs the POST once; the key is dropped when the call settles, so the next
deliberate click gets a fresh one.

## use-keyboard-shortcut.ts

### `export function useKeyboardShortcut(`

Intercepts a key combo anywhere in the window — no server-component or
hook-library equivalent exists for a global keydown listener. matches/
onTrigger are read through refs (matching useLabTimer's onExpiredRef
pattern) so the listener doesn't get torn down and re-attached on every
render.

### `capture = false,`

Take the key before the focused widget (e.g. a code editor) can act on it.

## use-lab-files.ts

### `function isWithin(path: string, underPath: string): boolean {`

True when `path` is exactly `underPath` or nested under it — used so a
folder rename/delete also remaps or closes every open tab inside it.

### `export function useLabFiles(sessionId: string, autoLoad = false) {`

Encapsulates all file-explorer/editor client state, including the
VS Code-style multi-tab open-files list, so LabEnvironment and its panels
stay under the 2-useState-per-component limit — this hook is the
sanctioned place for the extra state, per frontend/CLAUDE.md.

### `const autoLoaded = useRef(false);`

Web labs open on the file explorer, so the tree must populate without
waiting for a tab click. Runs once per session.

### `function createFile(path: string) {`

create/rename/delete apply their state changes optimistically (before the
server round trip) so the tree updates in one paint like VS Code instead
of flashing draft → old state → new state; on failure they roll back and
resync from the server via loadFiles().

### `const apply = (a: string, b: string) => {`

Applies a→b to every piece of path-keyed state; called again with the
arguments swapped to roll back if the server rejects the rename.

## use-lab-hint.ts

### `export function useLabHint(`

useLabHint owns the AI hint drawer's client-side state: which task's
drawer is open, the hints revealed so far per task (the backend has no
"re-fetch a previous level" endpoint — POST .../hint always advances to
the next level — so once revealed, a hint's text is kept here for the
rest of the session), and the in-flight request.

### `onDeadline?: (outcome: "completed" | "expired") => void,`

The deadline passed while the hint was requested (kind workspaces route to the result).

### `const [serverHintsUsed, setServerHintsUsed] = useState<Record<string, number>>({})`

The server's own hints_used per task, from the last hint response. It is
authoritative: the counter must never depend on the hint text having been
stored client-side (an idempotent replay returns a level already held).

### `const hintsUsedFor = useCallback(`

Falls back to the session's own initial hints_used (from a resumed
session) when nothing has been revealed client-side yet this page load
— so the "X/3 used" count and the disabled state are correct even
before the student opens the drawer, though the earlier hints' TEXT is
only available for hints revealed in this browser session.

### `const idempotencyKey = 'hint-${sessionId}-${taskId}-${hintsUsedFor(taskId) + 1}'`

Same key for every click made while the task is at the same level, so
a double-submit can never consume two levels.

## use-lab-ide.ts

### `ideUrl: string | null`

IDE iframe src; fixed after the first mint so the IDE never reloads.

### `refreshUrl: string | null`

Hidden-iframe src that silently renews the IDE origin's cookie (204).

### `popOutUrl: string | null`

Fresh-token URL for opening the IDE in its own tab.

### `popOut: () => Promise<void>`

Opens the IDE in a new tab with a token minted at click time.

### `retry: () => Promise<string | null>`

Mints a token again after the first mint failed.

### `export function useLabIde(sessionId: string, idePort: number): UseLabIdeReturn {`

The IDE is served like a preview port, so the cookie renewal reuses the
preview entry flow: /preview/{fresh token}/{ide_port}/__mf/ok redirects to
<ide-origin>/__mf/preview-auth?t=…&next=/__mf/ok, which sets the cookie and
answers 204 without touching VS Code.

### `const ideUrlFor = (token: string, path = "") =>`

Path mode swaps the subdomain handshake for /ide/{sessionId}/{port}/?t=token on the main origin.

### `async function popOut() {`

The tab opens synchronously (popup blockers only allow that inside the
click), then navigates once a fresh token exists; a stored token may be
older than labproxy's 5-minute lifetime in a throttled background tab.

## use-lab-navigation-guard.ts

### `export function useLabNavigationGuard({ enabled, onConfirmLeave }: UseLabNavigationGuar...`

Attaches native window listeners to keep the student inside an active lab
session: beforeunload warns on tab close/refresh, and a trapped history
entry intercepts the browser back button with a custom confirm dialog
instead of silently dropping the session. No server-component or
hook-library equivalent exists for either browser API.

## use-lab-ports.ts

### `export function useLabPorts(sessionId: string, enabled: boolean): UseLabPortsReturn {`

Polls the listening TCP ports inside the session container every 5s while
`enabled` and the tab is visible. The visibility gate matters beyond
politeness: the backend resumes a paused container on every poll, so a
backgrounded tab polling forever would defeat idle-pause entirely.

## use-lab-preview.ts

### `previewUrl: string | null`

Full labproxy preview URL for the iframe, or null while minting.

### `refresh: () => void`

Mints a fresh token and reloads the iframe with it.

### `export function useLabPreview(sessionId: string, port?: number): UseLabPreviewReturn {`

Builds the authenticated live-app preview URL served by labproxy
(/preview/{token}/ or /preview/{token}/{port}/ when an explicit container
port is given — sandbox multi-port previews). Tokens are the same
short-lived session JWTs the terminal uses, so refresh() re-mints rather
than reusing — the document request re-sets labproxy's preview cookies,
which is what routes the app's absolute-path subresources.

## use-lab-resources.ts

### `export function useLabResources(sessionId: string) {`

Refresh-on-demand only — no watch/stream, per the plan's scope for the
resources panel. Fetched on first tab open and on explicit Refresh clicks.

## use-lab-run-submit.ts

### `export function useLabRunSubmit(`

Drives the sandbox workspace's HackerEarth-style actions: Run executes the
lab's visible sample tests (unscored), Submit batch-verifies every hidden
task script. One state object keeps the last result of each visible while
the other action runs.

## use-lab-terminal.ts

### `hasGivenUp: boolean`

True once every automatic reconnect attempt (RECONNECT_DELAYS) has been
used up and the hook has stopped retrying on its own — reconnectManually
resets the count and tries again. Lets the UI tell "still auto-retrying"
apart from "gave up, needs a click" instead of showing the same generic
message throughout.

### `giveUpReason: string | null`

Why the hook stopped retrying when retrying cannot help (terminal limit,
revoked session, mint refused); null when it simply ran out of attempts.

### `sendText: (text: string) => void`

Types `text` into the shell as if the user had typed it (no newline).

### `const TTYD_INPUT = "0"`

ttyd wire protocol (github.com/tsl0922/ttyd): the first WS message from the
client must be a plain (unprefixed) JSON auth/size frame, or the server
never spawns the pty. After that, every client->server frame is prefixed
with a single command byte ('0' = input, '1' = resize) and every
server->client frame is prefixed with '0' (output), '1' (window title), or
'2' (preferences) — only '0' frames are terminal data.

### `const router = useRouter()`

Combined into one state value (not two useState calls) — connected and
gaveUp are read together by every consumer and only ever change at the
same handful of call sites, so there is no independent-update case that
would need them split.

### `const [containerNode, setContainerNode] = useState<HTMLDivElement | null>(null)`

`LabTerminal` is loaded via next/dynamic({ ssr: false }), so its ref-bearing
div doesn't exist on this hook's first render — a plain useRef would capture
`current === null` once and never re-run since the ref object's identity
never changes. Storing the node in state instead makes it a real effect
dependency, so the effect re-runs the moment the lazy-loaded div mounts.

### `const unsubscribeSettings = subscribeEditorSettings(() => {`

Apply font-size changes from the settings gear live (VS Code behavior):
restyle, refit, and tell the pty its new dimensions.

### `const connectWS = () => {`

Mints a fresh session token before every connection attempt — the token
is short-lived (5 min), so reusing one across reconnects would mean every
reconnect after the first 5 minutes fails with "unauthorized" forever.

### `if (isLabSessionGone(res.code)) {`

The session was ended elsewhere (another tab/device, timer, backend): drop it everywhere
instead of leaving a dead terminal. clear() also tells this browser's other tabs.

### `if (isFinalMintStatus(res.status)) {`

4xx means the server refused (rate limit, no access): retrying won't help.
Network/5xx failures are transient and keep the backoff.

### `const ws = new WebSocket('${LAB_PROXY_WS_URL}/ws', ["mf-lab", res.data.session_token])`

Token rides the Sec-WebSocket-Protocol header, not the URL (audit M-20).

### `const isCurrent = () => !disposed && wsRef.current === ws`

A reconnect (manual or automatic) closes the outgoing socket and
opens a new one without waiting for the close to complete — close()
is async, so the outgoing socket's handlers are still armed when it
finally fires. Without this identity check, that stale onclose runs
unconditionally: it flips isConnected back to false right after the
new socket connects, and calls scheduleReconnect() a second time,
opening a duplicate WebSocket to the same session (duplicated output,
input landing on a socket that's already being torn down).

### `setConnState({ connected: true, gaveUp: false, giveUpReason: null })`

The retry budget is only refilled by the first output frame (onmessage):
an upgrade that is accepted and then refused (limit, auth) must not
reset the backoff or it would retry forever.

### `ws.send(`

ttyd only spawns the pty after receiving this unprefixed init frame.

### `setConnState((prev) => ({ ...prev, connected: false }))`

Preserves the current gaveUp value — scheduleReconnect below is
what decides whether THIS close was the last attempt.

### `term = new Terminal({`

Terminal canvas theme requires literal hex; xterm.js does not accept CSS variables in theme config.
Values are kept in sync with the --terminal-* tokens in globals.css (bg/chrome/foreground)
plus brand accents (amber primary, cyan ai) mapped onto the ANSI yellow/cyan slots.

### `term.attachCustomKeyEventHandler((e) => {`

xterm.js treats Ctrl/Cmd+V as the raw ^V control byte (shell
"quoted-insert") by default and preventDefaults the keydown itself —
which cancels the browser's native paste before it can fire, so
xterm's own built-in paste listener (bound to the DOM "paste" event)
never gets a chance to run. Returning false here skips xterm's own
handling for just that combo and lets the native paste through.

## use-lab-verify.ts

### `const isLanguageLocked = labLanguage !== null`

A lab with a language on record is locked to it — the editor must never
let the student switch away from the language the task's verification
script was actually authored in. Only a lab with no language on record
(legacy/unset) falls back to a student-selectable default.

### `const selectTask = useCallback(`

Memoized: passed into effect dependency arrays by consumers (e.g. the
course-notes lab bridge) — a fresh identity every render would fire
those effects on every render regardless of real state changes.

## use-media-query.ts

### `export function useMediaQuery(query: string): boolean {`

Live `window.matchMedia(query).matches`; false during SSR.

## use-mission-activity.ts

### `const MAX_QUEUED_EVENTS = 200`

Bounds the retry queue when the endpoint keeps refusing (session ended, offline).

### `export function useMissionActivity(sessionId: string, enabled: boolean) {`

Reports what the browser can see of the attempt to the activity endpoint:
time spent in another tab and pastes into this page. File opens and large
inserts inside the IDE (a cross-origin frame) are captured in the sandbox
and stored when the session closes (backend activity_capture.go).
Batched; flushed on an interval and whenever the tab is hidden.

## use-mission-clock.ts

### `export const MISSION_CLOCK_UNKNOWN = -1`

secondsLeft while the client has not measured the clock yet (server render).

### `expiresAt: string`

Server deadline (session.expires_at); the clock only runs once `active`.

### `onAutoSubmit: () => void`

Fired once, MISSION_AUTO_SUBMIT_LEAD_SECONDS before the deadline (or at once if already past).

### `export function useMissionClock({ expiresAt, active, onAutoSubmit }: UseMissionClockOpt...`

Countdown to the server deadline plus the one-shot auto-submit. The server
only accepts a Check that starts before the deadline, so the submit fires
early instead of at 0. The deadline is compared against the real clock in
the effect, never against the (hydration-safe, initially unknown) rendered value.

## use-page-visit-tracker.ts

### `export function usePageVisitTracker(pathname: string, hrefs: readonly string[]) {`

Counts opens of menu pages and reports them in one batched request: after a quiet FLUSH_MS, and when the tab hides.
A failed report is dropped (ponytail: visit counts are best-effort, so no retry queue).

## use-reveal-row.ts

### `export function useRevealRow(groups: ItemGroup[], openGroup: (label: string) => void) {`

Opens the group that holds a requested row, then scrolls to it. Handles both the finder asking while on the page
and arriving with #path-row-<id> in the URL (a collapsed group has no row in the DOM for the browser to jump to).

### `if (!document.getElementById(rowId)) return false`

Not grouped (a flat list): the row is simply on the page, or this view has none.

### `requestAnimationFrame(() => {`

The group's rows mount on the next paint; a second pass settles rows that size themselves as they render.

## use-row-selection.ts

### `export function useRowSelection(selectableIds: string[]) {`

Generalizes the select-all/indeterminate/toggle-one logic already
duplicated in invite-table.tsx and add-people-panel.tsx.

## use-writeup-review.ts

### `exhausted: boolean`

Set once the backend says the per-session review cap is reached.

### `export function useWriteupReview(`

"Submit write-up": AI review of INCIDENT.md (≤ 3 reviews per session).
