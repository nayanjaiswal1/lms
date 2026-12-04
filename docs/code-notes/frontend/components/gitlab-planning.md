# frontend/components/gitlab-planning

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## issue-drawer.tsx

### `<dialog`

Native modal <dialog>: Esc, focus trap and top-layer backdrop for free,
while staying inside the .ae scope so the Stitch tokens still apply.

## issue-list.tsx

### `const [openId, setOpenId] = useQueryState("issue", parseAsInteger.withOptions({ scroll:...`

Open drawer lives in the URL (?issue=104) so refresh/share restores it.

## issue-row.tsx

### `<Button className="m-headline-md text-left after:absolute after:inset-0 after:rounded-x...`

Stretched button: its ::after covers the row, so the whole card opens the drawer.

## markdown-file-box.tsx

### `function inline(text: string) {`

Renders **bold** spans inside a line; the attached step notes are short
Stitch-style outlines, not full markdown (the issue drawer uses react-markdown).

## markdown-split-editor.tsx

### `const FORMATS = [`

[label, icon, before, after] — wraps the current selection.

### `const echo = useRef<HTMLElement | null>(null);`

The pane we just scrolled programmatically — its echo scroll event is ignored.

## planning-nav.ts

### `export const PLANNING_SIDEBAR_NAV: PlanningNavItem[] = [`

Sidebar (lg+) — the Stitch rail, pointed at the pages that exist.

### `export const PLANNING_BOTTOM_NAV: PlanningNavItem[] = [`

Bottom nav (<lg) — Stitch mobile layout.

## planning-sidebar.tsx

### `user: React.ReactNode;`

Server-rendered user block (streams in via Suspense).

## quadrant-card.tsx

### `quadrant.key === "do_now" && "max-sm:order-first",`

Mobile puts "Do it Now" first, like the Stitch touch layout.

## step-card.tsx

### `function stepState(done: number, total: number): StepState {`

Step status follows its checklist, exactly as the Stitch prototype did.

## task-detail-panel.tsx

### `export function tabSlug(label: string): string {`

URL segment for a task section: /gitlab/planning/task/<slug>.

### `activeTab: number;`

Index into task.tabs (URL path segment, see tabSlug), 0 = Steps.
