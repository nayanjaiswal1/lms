# frontend/components/algo-visualizer

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## algo-visualizer-page-content.tsx

### `function runAndPlay() {`

Edited code has no trace yet: Play runs it first, then starts playing.

## array-chart.tsx

### `const POINTER_ARROW_CLASS: Record<(typeof POINTER_COLORS)[number], string> = {`

Tailwind's scanner needs each class name literally in source — a template
literal like `text-${color}` would never be picked up at build time.

## call-stack-list.tsx

### `export function CallStackList({ frames }: { frames: StackFrame[] }) {`

The calls that are open at this step, the running one first. The recursion tree (call-stack-view) shows every call so far.

## call-stack-view.tsx

### `function layout(nodes: CallNode[]): Placed[] {`

Leaves take consecutive columns, a parent sits centred over its children, depth sets the row.

## code-view.tsx

### `foldComments?: boolean;`

While true (a finished run, code unedited) comment blocks fold into accordion rows.

### `export function CodeView({`

Highlighted rows are the visible code; a transparent textarea laid exactly over them takes the typing.

### `const [wasFolding, setWasFolding] = useState(foldComments);`

A new run folds everything again. Adjusted during render, so no frame shows the stale state.

### `function handleKeyDown(e: KeyboardEvent<HTMLTextAreaElement>) {`

Editor shortcuts (Tab / Shift+Tab / Enter / Ctrl+/) stay inside the block instead of moving focus.

## live-preview-panel.tsx

### `footer?: ReactNode;`

Rendered pinned to the bottom of the same card (playback controls).

### `const kinds = useMemo(() => {`

Classification looks at the whole run, so it scans every step for array
names (not just the current one — a variable like "stack" doesn't exist
yet in locals at step 0, so limiting the scan to the current step would
permanently miss it). `steps` is a stable reference for the run's
lifetime (the parent only replaces it on a new run), so this only
recomputes when a new run is loaded.

## playback-controls.tsx

### `runnable?: boolean;`

Edited code with no trace yet: Play stays enabled and runs it.

## result-console.tsx

### `lines: string[];`

Every line the full run prints; lines past `printed` are not reached yet.

### `export function ResultConsole({`

LeetCode-style run result: status headline + run stats, then Result / Variables / Call stack tabs.
Comparisons, writes and swaps are counted by the interpreter up to the highlighted line, which has not run yet.
The headline row wraps (flex-wrap) instead of clipping, so the sample's Time and Space complexity stay visible on narrow panes.

## structure-view.tsx

### `const EASE_SMOOTH = [0.22, 1, 0.36, 1] as const;`

Matches globals.css --duration-normal / --ease-smooth.

### `const isLast = i === values.length - 1;`

"last" means TOP for a stack, REAR for a queue — same tail position either way.

## visualizer-panels.tsx

### `const CONSOLE_HEADER_PX = 40;`

The collapsed console keeps its status row in view, so there is always something to pull it back with.

### `export function VisualizerPanels({ code, preview, console: output }: VisualizerPanelsProps) {`

lg+: three resizable panels in one viewport; the code panel collapses fully and is inert while hidden, so Tab skips it.
Enter on a focused handle collapses or restores. Below lg the panels are stacked at fixed heights.

## use-visualizer-state.ts

### `function isEditableTarget(node: EventTarget | null): boolean {`

Monaco's real input target isn't consistently e.target across browsers/CDP-driven
input, so this checks tag/contentEditable AND walks up for the editor's own
container rather than trusting a single element reference.

### `export function useVisualizerState(getInitial: () => TraceResult) {`

Playback and keyboard shortcuts are inherently browser-API concerns, not
data fetching, so useEffect here doesn't trip the fetch-in-useEffect lint rule.
