# frontend/lib/finder

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## fuzzy.ts

### `const EXACT = 100;`

Typo-tolerant matching for the finder: "pyhton", "sql mastry", "dashbord" and "pth" (for Paths) all find their page.
Every word of the query must match somewhere in the text (AND); the score says how well, higher is better.

### `const TYPO_STEP = 15;`

minus 15 per edit

### `const allowedTypos = (len: number) => (len <= 3 ? 0 : len <= 6 ? 1 : 2);`

Edits allowed for a word this long: short words must be exact, or "sql" would match "sum".

### `function editDistance(a: string, b: string): number {`

Optimal string alignment distance: insert, delete, replace or swap two neighbours (the usual typing slip).

### `function subsequenceScore(token: string, text: string): number {`

Letters of `token` appear in order in `text` ("pth" in "paths"); tighter runs score higher.

### `export function fuzzyScore(query: string, text: string): number {`

How well `query` matches `text`: 0 for no match, otherwise higher is better. Every query word must match.

## groups.ts

### `object?: { kind: FinderObjectKind; slug: string };`

A course or path: Tab opens what is inside it.

### `level: string;`

Which finder level the group belongs to: a scope group's label, or PAGES_LABEL.

### `export interface Inside {`

The object Tab stepped into; `entries` is null while they load.

### `const PAGE_OBJECTS: Record<string, NonNullable<Row["object"]>> = {`

Pages whose Tab opens a list of their own (Labs > a stack > its labs).

### `const TITLE_WEIGHT = 2;`

Title matches count double, so "sql" opens SQL Mastery before a course that only mentions SQL in its description.
Typos and skipped letters still match (see fuzzy.ts); best matches come first.

### `export const finderLevels = (scope: FinderGroup[]): string[] =>`

The levels Ctrl K steps through: everything, what the page's objects add (courses, paths, this path), then the pages.

### `export const siblingsOf = (parent: string, items: NavItem[], scope: FinderGroup[]): Pic...`

What the › after a breadcrumb step offers: the menu pages directly under `parent` (/paths -> /paths/new) plus
the courses, paths, modules and path items whose parent it is (/paths -> your paths).

### `const ALL_LEVEL_SCOPE_ROWS = 5;`

At the All level an object (a path with hundreds of problems) shows only its first rows, so the pages below stay in view; its own level lists them all.

### `export function buildGroups({ sections, allItems, onPath, scope, inside, query, level, ...`

The finder's list. Inside an object: its entries. Otherwise, at "All": the object you are on, then the pages (menu
sections, or every page once typing); other objects (your courses and paths) join once there is a query. Picking a
level shows only that level.

### `const parents = sections.flatMap((g) => g.items.map((i) => '${i.href}/'));`

The menu leaves out a page that sits under another listed page (/learning/subjects under /learning); typing finds it.

### `const visited: RowGroup[] = [];`

Your own history, only while the box is empty: the pages you opened last, then the ones you open most.

### `const here = new Set(allItems.filter(onPath).map((i) => i.href));`

The page you are on is not a place to go back to.

### `const inHistory = new Set(visited.flatMap((v) => v.rows.map((r) => r.href)));`

A page listed in your history is not repeated in its menu section below.

## page-highlight.ts

### `const HIGHLIGHT_NAME = "finder-match";`

Ctrl+F-style find on the page behind the finder: every match of the typed text is highlighted (CSS Custom
Highlight API, so the page's DOM is not touched) and the first one is scrolled into view.

### `export function highlightInPage(query: string): number {`

Highlights `query` inside the page's <main> and scrolls to the first match; returns how many were found.

### `for (let at = text.indexOf(q); at >= 0 && ranges.length < MAX_MATCHES; at = text.indexO...`

case mapping changed the length: offsets would drift

## scope-actions.ts

### `export type FinderObjectKind = "course" | "path" | "labs" | "labs-stack";`

Something Tab can open: a course or path, the labs catalog, or one stack of it (labs > Django).

### `current?: boolean;`

The object you are on.

### `parent?: string;`

The breadcrumb step this sits under (/paths for a path), so that step's › can offer it as a switch.

### `object?: { kind: FinderObjectKind; slug: string };`

Set on a course or path: Tab on its row opens what is inside it.

### `browse?: boolean;`

Listed even while the box is empty (the object you are on); other groups only show once searched or picked.

### `const NOT_A_PATH = new Set(["discover", "join", "lists", "new", "roadmaps"]);`

Fixed /paths/<word> and /courses/<word> pages that are not an object.

### `const COURSES_LABEL = "Courses";`

Also the filter chips in the finder, so keep them short.

### `export async function getFinderScopeAction(pathname: string): Promise<ActionResult<Find...`

What the page finder offers beyond the app's pages: your courses and paths (each can be opened with Tab), and,
when you are on a course or a path, what is inside it. Each source fails on its own, so one outage keeps the rest.

### `export async function getFinderObjectAction(kind: FinderObjectKind, slug: string): Prom...`

What is inside one object, for the finder's Tab-to-open: path items, course modules, lab stacks, a stack's labs.

## visit-actions.ts

### `export async function recordVisitsAction(visits: { path: string; count: number }[]): Pr...`

Counts of page opens since the last report, sent as one request (backend: one transaction).

## visits.ts

### `export interface VisitLists {`

The user's pages by last visit and by visit count, as the backend stores them (paths of app pages).

### `export function matchNavHref(pathname: string, hrefs: readonly string[]): string | null {`

The page a URL belongs to: the longest menu href that is the path or a parent of it (/paths/python -> /paths).
