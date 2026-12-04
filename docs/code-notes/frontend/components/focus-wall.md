# frontend/components/focus-wall

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## add-category-tab.tsx

### `export function AddCategoryTab({ onAdd }: AddCategoryTabProps) {`

Mirrors sticky-note.tsx's draft pattern (plain input + onBlur, no
react-hook-form) — a single-field inline toggle, not a page-level form.

## category-tabs.tsx

### `const CATEGORY_TAB_CLASS: Record<string, string> = {`

Folder-tab color per built-in category, full screen only — every custom
category takes the base kraft tone from .tab itself.

### `export function CategoryTabs({`

Chrome-tab-style management: a single pencil at the end of the row toggles
edit mode, which reveals a delete "x" on every custom tab (built-ins have
no backing row to delete). Deleting a category that still has notes in it
never silently drops them — it asks whether to move them elsewhere or
delete them along with the category.

## focus-wall-canvas.tsx

### `const CANVAS_MIN_WIDTH = 1000;`

The corkboard's scrollable size is derived from where notes actually are,
floored at these minimums (comfortably narrower/shorter than a typical
desktop content area) so a wall with only a couple of notes near the top
shows no scrollbar at all — a fixed oversized canvas would otherwise force
one even when there's nothing to scroll to. Grows to fit once notes get
dragged further out, still paired with the scroll spacer below so native
scrolling reaches zoomed-in content (a bare `transform: scale` alone
doesn't grow the scrollable area).

### `const NOTE_MIN_HEIGHT = 160; // min-h-40`

w-64

### `const ANCHOR_X = 36;`

min-h-40
The master pin the red thread radiates from — a fixed spot near the
board's top-left corner, in the same unscaled coordinate space as
note.position_x/y.

### `const [category, setCategory] = useQueryState("category", parseAsString.withDefault(NOT...`

Categories are now an open set (built-ins + whatever the user has
created), so the URL filter is a plain string, not a fixed literal union.

### `const canvasWidth = Math.max(`

Sized off all notes (not just the filtered-visible ones) so switching
category filters never changes the canvas size or scroll position.

### `const clampedX = Math.max(x, 0);`

Keep the note's top-left non-negative — the canvas grows to fit
wherever it's dropped (see canvasWidth/canvasHeight above), so there's
no upper bound to clamp against.

### `<div`

Title — plain in the windowed view; becomes a stamped case-file
wordmark once full screen (see .wordmark in the CSS module). Needs
a fade backing in both states since the board sits edge-to-edge
underneath it in the windowed view (see .headerBacking).

### `<div className="absolute inset-x-0 top-16 z-sticky flex justify-center px-4 sm:top-20">`

Category filter — a plain pill group in the windowed view; becomes
folder tabs hanging off the board's top edge full screen.

### `<div className={styles.frame}>`

Frame + corkboard — edge-to-edge in the windowed view (.frame is
inset:0 by default), gains a picture-frame margin + wood/cork
texture full screen only (see .frame/.board in the CSS module).

### `{/* eslint-disable-next-line no-restricted-syntax -- scroll spacer must track the live ...`

Spacer sized to the zoomed canvas so the scroll container's
scrollWidth/scrollHeight cover the scaled content — a bare
`transform: scale` on the inner canvas alone doesn't grow the
ancestor's scrollable area, leaving zoomed-in content unreachable.

### `<svg`

Red thread from the master pin to every urgent note,
full screen only — redrawn from live position_x/y on
every render, so it tracks a drag once dropped. It
doesn't follow the note mid-drag (that's an
imperative style mutation, not state) — acceptable
for a decorative flourish.

## focus-wall-page-content.tsx

### `export async function FocusWallPageContent({ standalone = false }: { standalone?: boole...`

Shared by both entry points to /focus-wall:
- app/(app)/focus-wall/page.tsx            — direct URL / refresh, normal sidebar shell
- app/(standalone)/{now,habits}/(.)focus-wall/page.tsx — intercepted from within the
standalone What Now?/Habits cluster, no sidebar, stays immersive
`standalone` only changes the sizing math: the (app) shell contributes a
mobile header + app-content padding that the (standalone) shell doesn't.

### `"-mx-4 -mt-4 h-[calc(100dvh-var(--header-height)-5rem)] sm:-mx-6 sm:-my-6 sm:h-[calc(10...`

Cancels .app-content's own padding so the wall runs edge-to-edge.
.app-header is `lg:hidden` (desktop uses the sidebar, no top bar),
so only mobile/sm subtract --header-height; the top-bar nav layout subtracts it on lg too.

## sticky-note.tsx

### `const CATEGORY_ICON: Record<string, LucideIcon> = {`

Decorative background icon per category — matches the mockup's science-flask
mark on study notes. Faint and pointer-events-none, purely tactile flourish.
Custom (user-created) categories fall back to a generic tag icon below.

### `const CARD_CLASS: Record<string, string> = {`

Card "material" per note color — kept as static literal classes (not
string-templated) so Tailwind/CSS-modules can see them at build time.

### `function hashCode(s: string): number {`

Deterministic per-note "randomness" (stable across re-renders) for the
background icon's corner + tilt, derived from the note's own id.

### `elRef.current.style.left = '${drag.startX + (e.clientX - drag.startClientX) / zoom}px';`

Divide by zoom: the note sits inside a scaled wrapper, so a screen-pixel
pointer delta maps to a larger/smaller delta in the note's own (unscaled)
position_x/position_y coordinate space.

## use-focus-categories.ts

### `export function useFocusCategories(initial: FocusCategory[]) {`

Isolated so FocusWallCanvas's own useState count stays at the two that
actually drive its canvas (notes, zoom) — category CRUD is a self-contained
concern with its own state, same reasoning as useFullscreen.
