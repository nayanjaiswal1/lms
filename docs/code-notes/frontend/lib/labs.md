# frontend/lib/labs

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## auth-error.ts

### `export function isLabAuthError(res: { status?: number }): boolean {`

A lab server action failed because the session is gone (HTTP 401), not because of the lab.

## catalog-params.ts

### `export const CATALOG_ALL = "all"`

URL value meaning "no filter" (a Select can't hold an empty string).

### `export const labCatalogParsers = {`

Shared by the server loader (page.tsx) and the client filter bar so the URL
is the single source of truth for catalog filters.

### `export function hasActiveCatalogFilters(filters: LabCatalogFilters): boolean {`

True when any filter narrows the catalog (empty state wording depends on it).

### `export function catalogQuery(filters: LabCatalogFilters): string {`

GET /api/labs/catalog query string; "all" filters are omitted.

### `export function humanizeSlug(slug: string): string {`

"react-hooks" -> "React hooks".

### `const GENERIC_SKILLS = new Set([`

Plumbing skills shared by (almost) every lab of a stack; they don't tell labs apart.

### `export function distinctSkills(skills: string[]): string[] {`

At most two skills that distinguish this lab, humanized.

### `export function displayTitle(title: string): string {`

Catalog titles are stored as "Lab: <scenario>"; the prefix is noise on a page of labs.

## dock-stack.test.ts

### `setDock("terminal", "bottom", 44);`

Resizing keeps the order; closing the lower panel drops the other to the edge.

### `setDock("toc", "right", 200);`

Re-docking to the other edge moves its reservation there.

## dock-stack.ts

### `export type DockEdge = "bottom" | "right";`

The panels docked to the viewport's bottom and right edges (LabFixedConsole). Panels on the same
edge stack in the order they first docked; each edge's total size is published on <html> as
--lab-console-bottom / --lab-console-right so the page can scroll its content out from under them.

### `export function setDock(id: string, edge: DockEdge, size: number): void {`

Docks (or re-sizes / re-edges) panel id; a no-op when nothing changed, so it is safe to call every render.
A panel moved to another edge stacks outermost there, like a newly docked one.

### `export function dockOffset(id: string): number {`

How far panel id sits from its edge: the summed sizes of panels docked to that edge before it.

## editor-settings.ts

### `export interface EditorSettings {`

VS Code-style user preferences for the lab IDE (editor + terminal),
persisted in localStorage. A plain module-level store (not React state) so
the imperative xterm hook can read/subscribe to it the same way React
components do via useEditorSettings.

### `fontSize: number`

Applied to both Monaco and the terminal, like VS Code's editor.fontSize default flowing into terminal.

### `}`

Storage full/blocked — settings still apply for this session.

## file-icon.ts

### `export function getFileIcon(path: string, type: "file" | "dir", isExpanded?: boolean): ...`

VS Code-style per-extension icon lookup for the lab file explorer/tabs.
Kept monochrome (callers apply text-muted-foreground/text-primary) since
raw color classes are banned outside globals.css tokens.

## files.ts

### `export const LAB_FILE_DRAG_MIME = "application/x-mindforge-lab-path"`

Drag-and-drop payload MIME type for lab file paths, namespaced so drop
targets (file tree, terminal) only react to drags started by the tree
itself — not files dragged in from the OS or other browser tabs.

### `export function buildFileTree(entries: LabFileEntry[]): FileTreeNode[] {`

Turns the flat, recursive `find`-style listing the backend returns into a
nested tree for the VS Code-style explorer. Synthesizes any intermediate
directory the backend didn't list explicitly, so the tree is always
well-formed even if a "dir" entry is missing for some ancestor.

### `export type LabResourcesData = Record<string, unknown>`

Raw passthrough of `kubectl get all,ns,pv,pvc,cm,secret -A -o json` — shape
is whatever the apiserver returns, rendered generically rather than typed
item-by-item.

## ide-token-store.ts

### `const IDE_TOKEN_REFRESH_MS = 4 * 60 * 1000`

labproxy preview tokens live 5 minutes; refresh a minute early.

### `first: string | null`

Token the IDE iframe was first loaded with — never changes, so VS Code never reloads.

### `latest: string | null`

Most recently minted token; feeds the hidden cookie-refresh iframe and pop-out.

### `mintNow: () => Promise<string | null>`

Mints a fresh token right now (for a click that must not use a stale one); null on failure.

### `export function createIdeTokenStore(sessionId: string): IdeTokenStore {`

External store for useSyncExternalStore: mints a token on first subscribe
and every IDE_TOKEN_REFRESH_MS while anything is subscribed, stopping when
the last subscriber leaves. Keeps the token lifecycle out of components
(no effects, no timers in render).

### `if (state.latest === null) set({ ...state, failed: true })`

A failed refresh keeps the last good token; only the first mint is fatal.

## preview-url.ts

### `export const LAB_PROXY_WS_URL = process.env.NEXT_PUBLIC_LAB_PROXY_URL ?? "ws://localhos...`

Single source for the labproxy WebSocket origin (csp.ts, the lab terminal, and
preview URLs all read it). NEXT_PUBLIC_* is inlined at build time.

### `export function buildLabPreviewUrl(token: string, port?: number, path = ""): string {`

Builds a labproxy entry URL: /preview/{token}/[{port}/][{path}]. labproxy
validates the token, then redirects to the per-port preview origin where
the token becomes a host-only cookie (backend/cmd/labproxy/preview.go).

### `export const LAB_IDE_PATH_MODE = process.env.NEXT_PUBLIC_LAB_IDE_PATH_MODE === "1"`

Path-mode IDE (no wildcard preview DNS, e.g. a Tailscale hostname): labproxy serves the
IDE on the main origin at /ide/{sessionId}/{port}/ (backend/cmd/labproxy/ide_path.go).

## provisioning-context.tsx

### `currentPageLabId: string | null`

currentPageLabId is the lab_id of whatever lesson-embedded lab is
mounted on the page right now (LessonLabProvider registers/unregisters
it on mount/unmount) — null on every page without one. Lets
LabProvisioningWatcher tell "this page owns the provisioning session I'm
tracking, its own inline UI has it covered" apart from "I'm just on some
course learn page that happens to have a different lab embedded,"
which a pathname-shape check alone can't distinguish.

### `export function LabProvisioningProvider({ children, initialSession }: LabProvisioningPr...`

Mounted once in the root layout, seeded with the user's active lab session
(if any) fetched server-side in getActiveLabSession() — so a running lab
survives a page refresh or a fresh login instead of only living in
client-side state. The backend allows only one active session per user
(see labs.Service.StartSession), so this holds at most one entry.

### `useEffect(() => {`

Ending a lab in one tab must close it in every other tab of this browser: they'd otherwise keep a dead
terminal ("Couldn't reconnect") for a session that no longer exists. Other tabs drop the session and refresh
so the lesson's server-rendered running state goes with it.

## result-origin.ts

### `label: string`

Where "back" goes, e.g. "Kubernetes Basics".

### `export async function getResultOrigin(moduleId: string | null | undefined): Promise<Res...`

Where a finished lab session sends the learner back to: the course lesson
that launched it, else the labs catalog for authors, else the dashboard.

## stack-images.ts

### `export function stackImage(stack: string): string {`

Per-stack illustration under public/labs; unknown stacks get the generic mark.

## start-with-queue.ts

### `const MAX_ATTEMPTS = 5`

A full free-tier pool answers 429 lab_capacity_reached + Retry-After.
Wait and retry instead of making the learner click again; give up after
MAX_ATTEMPTS and surface the server's message.

### `export async function startLabSessionQueued(`

startLabSessionAction that queues behind a full free pool.

## terminal-retry.ts

### `const CLOSE_CODE_BASE = 4000`

Retry policy for the lab terminal WebSocket (hooks/use-lab-terminal.ts).
labproxy refuses a connect after the upgrade with close code 4000 + the HTTP
status it would have answered (cmd/labproxy closeCodeBase). Codes listed here
are final: retrying with a fresh token cannot change the outcome.

### `export function finalCloseMessage(code: number): string | null {`

Message to show when `code` is a final close, or null when retrying is worthwhile.

### `export function isFinalMintStatus(status: number | undefined): boolean {`

A 4xx from minting the token is a refusal (limit, no access); network/5xx is transient.

## usage-format.ts

### `export function containerHours(seconds: number): string {`

Container seconds -> compute hours with one decimal (dashboard tile).

## use-lab-readiness.ts

### `const PROVISION_SAFETY_TIMEOUT_MS = 200_000`

Safety backstop against a lab that never resolves — must clear the
longest legitimate provisioning path server-side (see
labs.ProvisionTimeoutSeconds, 180s: nested-Docker labs on a proxied-
socket host run a doomed scoped attempt to completion before their
privileged retry boots dockerd for real).

### `export function useLabReadiness(sessionId: string, { onReady, onFailed }: UseLabReadine...`

Watches a provisioning lab session over SSE until it's ready or failed.
Shared by <LabReadinessWait> (full-screen, the dedicated /labs/sessions
route) and <LabReadinessInline> (course-page footprint) — same wait
mechanics, different chrome around it.

### `const es = new EventSource('/api/labs/sessions/${sessionId}/events', {`

Relative same-origin URL, proxied to the backend by next.config.ts's
rewrites() — a direct cross-site EventSource to NEXT_PUBLIC_API_URL
never carries the SameSite=Lax auth cookie, same root cause as
lib/client/api.ts's apiFetch.

### `return () => {`

The connection can drop for transient reasons (proxy hiccup, brief
network loss); the browser retries EventSource automatically, so this
must not be treated as a hard failure — the safety timeout above is
the real backstop. See the identical comment in
lab-provisioning-watcher.tsx, which this mirrors.
