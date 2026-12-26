# frontend/app/demo/tour

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## courses-demo.tsx

### `export async function CoursesDemo({ slug }: CoursesDemoProps) {`

Real catalog + real course outline, fetched from the backend's anonymous
/api/public endpoints. Lessons open in the real anonymous learning flow.

## dashboard-demo.tsx

### `const DASHBOARD_COURSE_LIMIT = 3;`

Mirrors app/(app)/dashboard: courses + upcoming in the main column,
standing in the right rail.

## docker-engine.ts

### `export function dockerTasksPassed(state: DockerState): Set<string> {`

One predicate per task id, evaluated against the current container state.

## docker-lab-demo.tsx

### `export function DockerLabDemo() {`

Browser terminal over an in-memory Docker simulator. The real labs attach to
a sandboxed container over WebSocket; anonymous visitors can't start one.

## ide-lab-demo.tsx

### `export function IdeLabDemo() {`

VS Code-style workbench: explorer, tabbed Monaco editor, live preview and a
terminal panel. The real debug labs embed openvscode-server in a container;
this runs the same edit → run → grade loop entirely in the browser.

## lab-shell.tsx

### `export function LabTaskPanel({ tasks, passed, hints }: LabTaskPanelProps) {`

Task checklist + 3-level hint ladder shared by every demo lab workspace.

## live-preview.tsx

### `html: string;`

Body markup of the previewed page.

### `script: string;`

Learner code, run before the harness.

### `harness: string;`

JS expression evaluating to one boolean per lab task.

### `runKey: number;`

Bumped on every Run to force a fresh iframe.

### `const nonce = useSyncExternalStore(neverChanges, documentNonce, () => "");`

The preview iframe inherits the CSP of the document the browser loaded, so its inline script needs that document's nonce.
After a client-side navigation the server's latest nonce belongs to a different response, which blocked the preview; the nonce is
read from the live document instead, and nothing renders until it is known.

### `function safe(source: string): string {`

Escape "</" so learner code can never close the injected tag early.

### `export function LivePreview(props: LivePreviewProps) {`

The learner's code runs in a sandboxed iframe (scripts only, no same-origin
access) and reports task results back by postMessage.

### `useEffect(() => {`

Subscribing to window messages is an external-system sync, not data fetching.

## mock-data.ts

### `export const DEMO_PATHS: (LearningPath & { solved: number })[] = [`

Mock rows for the tour's Paths tab; `solved` becomes the card's solvedCount.

### `harness: "[total(cart) === 31, total([{ price: 5 }]) === 5]",`

Run inside the preview iframe after the learner's code; one boolean per task.

## paths-demo.tsx

### `export function PathsDemo() {`

The real /paths index (cards, CTA, Discover) fed mock paths; the cards link to the public path pages.
