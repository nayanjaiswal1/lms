# frontend/lib/courses

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `export async function migrateAnonProgressAction(`

Folds an anonymous visitor's client-side-only progress (lib/courses/anon-progress.ts)
into their real account, called once by <AnonProgressMigrator> right after
login/register finds leftover localStorage progress for this course.

### `export async function getNextTopicAction(skip: string[]): Promise<ActionResult<NextTopi...`

Next suggestion after the ones already shown (`skip` = course ids), used by
the card's "Show another" button.

### `skip_checks?: boolean;`

Learner's hide-knowledge-checks preference — lifts the server's completion gate for them.

### `export async function saveCourseProgressAction(`

Saves a burst of ticks from the course overview: one PATCH per module, in the order the modules were touched,
stopping at the first refusal. Modules saved before it stay saved; the refreshed page shows what the server holds.

### `explanation?: string;`

Present on a correct mcq attempt; the lesson body no longer ships it.

### `export async function recordCheckAttemptAction(input: {`

Records one submit of an embedded lesson knowledge-check question. mcq
answers are graded server-side (see backend RecordCheckAttempt) — the
caller only sends the selection. sql questions have no server-side
executor, so clientCorrect carries the client-graded (sql.js) result,
same trust level the pre-existing sql-challenge segment already uses.

### `export async function updateModuleLabRequiredAction(moduleId: string, isRequired: boole...`

Toggles a lab module's per-placement Required flag (course_modules.lab_is_required,
migration 044) — same lab can be required in one course and optional in another.

### `export async function setNotesModuleLabAction(moduleId: string, labId: string | null): ...`

Attaches (or, with null, detaches) the lab a notes lesson launches via its
[[lab]] marker or right-rail hero (course_modules.lab_id).

### `revalidatePath("/courses/[slug]/edit", "page");`

Slug isn't known here — revalidate the dynamic route pattern itself
(Next.js resolves this to every matching /courses/{slug}/edit instance).

### `export async function upsertFinalTestAction(`

─── Final test + certificates ───────────────────────────────────────────────

## anon-progress.ts

### `const KEY_PREFIX = "mf_anon_progress:";`

Client-side-only progress tracking for anonymous course browsing
(docs/anonymous.md). Nothing here ever reaches the server until the
visitor logs in — see components/courses/anon-progress-migrator.tsx, which
reads exactly this shape and posts it to
POST /api/courses/{courseID}/anon-progress/migrate.
Storage key is per-course (`mf_anon_progress:{courseId}`) rather than one
blob for every course a visitor browsed — keeps each read/write small and
lets listAnonProgress() enumerate courses without parsing unrelated data.

### `}`

Storage full or unavailable (private browsing) — the lesson still
works, it just won't remember this change across reloads.

### `export function listAnonProgress(): { courseId: string; progress: AnonCourseProgress }[] {`

Enumerates every course a visitor built up anonymous progress on, for the
post-login migrator to walk through. Skips a course with nothing worth
migrating (no completions, notes, or reflections) rather than making the
migrator re-derive that.

## compress-image.ts

### `export async function compressImage(`

Resizes and re-encodes an image entirely in the browser (createImageBitmap
+ canvas), stepping quality down until the target byte size is met or the
quality floor is hit. Prefers WebP; falls back to JPEG when a browser's
canvas implementation cannot encode WebP (toBlob returns null).

### `async function encodeAtDecreasingQuality(`

Encodes the canvas at `quality`, stepping down by QUALITY_STEP until the
blob is under `targetBytes` or `minQuality` is reached. Returns null (no
throw) when the browser's canvas cannot encode `type` at all, so the
caller can fall back to a different mime type.

## draft-types.ts

### `export type HeadingLevel   = "h2" | "h3";`

─── Block types ─────────────────────────────────────────────────────────────

### `export interface DraftModule {`

─── Draft structures ─────────────────────────────────────────────────────────

### `title:             string;`

present when editing an existing module

### `title:   string;`

present when editing an existing section

### `const uid = () => crypto.randomUUID();`

─── Factories ────────────────────────────────────────────────────────────────

### `export function parseBlocks(contentBody: string | null): ContentBlock[] {`

─── Load an existing course into a draft (edit mode) ─────────────────────────
Modules created via the block-based wizard store `content_body` as a JSON
array of blocks. Modules created via the plain-text ModuleEditor store raw
text instead — fall back to a single paragraph block so that content is
never silently dropped when opened in the wizard.

### `}`

not JSON — fall through to plain-text handling

## knowledge-check-settings.tsx

### `export function KnowledgeChecksProvider({ hidden: saved, children }: { hidden: boolean;...`

Learner preference: hide every lesson's Knowledge Check across all courses. Stored in the account's ui_prefs
(knowledge_checks: "on" | "off") so it follows the learner to every device (QA #626). The root layout reads it on
the server; a change shows at once and is saved through a debounced server action. The server's completion gate is
lifted for it via updateProgressAction's skip_checks.

## markdown.ts

### `export interface KnowledgeCheckQuestion {`

One question inside a ```knowledge-check block. `correct` (the mcq answer
key) never reaches this type — parseKnowledgeCheck strips it before the
segment is built, so it never ships to the browser. Grading for mcq
happens server-side (see backend/internal/courses/handler_student.go's
RecordCheckAttempt); sql has no server executor and stays client-graded,
same trust level the sql-challenge segment already uses.

### `export type Segment =`

Lesson content split at the two seams the reader UI cares about: code
blocks (live Run button) and images (pulled into the side diagram panel).
Everything else batches into opaque html segments. A code segment can
carry more than one variant when the author writes the same snippet back
to back in multiple languages (see the `+` continuation marker in
markdownToSegments) — LessonCodeBlock then renders a real switcher between
genuinely different source text, not a relabel of one string.

### `function parseSqlChallenge(source: string): { prompt: string; starter: string; solution...`

A sql-challenge fenced block is authored as three `-- marker` sections:
-- prompt
what to write
-- starter
SELECT
-- solution
SELECT title FROM books WHERE price > 15;
The solution section is graded client-side against the seed data and never
rendered to the student.

### `function parseKnowledgeCheck(source: string): KnowledgeCheckQuestion[] {`

A knowledge-check fenced block is authored as a JSON object:
{ "questions": [
{ "id": "...", "type": "mcq", "prompt": "...", "options": [{"id":"a","text":"..."}], "correct": "a", "explanation": "..." },
{ "id": "...", "type": "sql", "prompt": "...", "starter": "SELECT", "solution": "SELECT ..." }
] }
`correct` is the mcq answer key — authored so the generator can extract it
into course_modules.knowledge_check for server-side grading, but stripped
here before the segment reaches any client component.

### `function blockToHtml(block: ContentBlock): string {`

─── Wizard blocks → segments ────────────────────────────────────────────────

### `case "code":`

code/image are handled as dedicated segments before this is called

### `function soleImage(token: Token): Tokens.Image | null {`

─── Raw markdown → segments ─────────────────────────────────────────────────
A paragraph whose only meaningful inline token is an image is a standalone
figure — pull it out as an image segment. Inline images inside running text
stay in the html flow untouched.

### `const fenceInfo = ((token.lang as string | undefined) ?? "").trim();`

Fence info string is "<language>" normally, or "<language> +" to mark
this fence as another language variant of the code segment directly
above it (same snippet, translated) rather than a new segment of its
own (e.g. the same algorithm in Python, then Java). This is opt-in
and explicit on purpose: two unrelated fenced blocks that merely
happen to sit back to back (common throughout existing
lessons) must never silently merge into one switcher and hide the
second block.

### `function annotate(segments: Segment[]): ParsedModuleContent {`

─── Heading ids + TOC + image→section association ───────────────────────────
Walks segments in document order: gives every h2/h3 a slug id (deduped
across the whole lesson), collects the TOC, and stamps each image segment
with the id of the heading it appears under.

### `export function renderModuleMarkdown(body: string): ParsedModuleContent {`

Modules built with the block-based wizard store `content_body` as a JSON
array of ContentBlock. Modules created via the plain-text editor store raw
markdown instead. Detect which shape we have, split it into segments (html /
code / image), then derive an anchor-linkable TOC from the h2/h3 headings so
the content body and the "on this page" rail render off a single source.

## module-types.ts

### `export const ANON_READABLE_TYPES = new Set(["notes", "system_design"]);`

Module types an anonymous visitor can read on a public course (docs/anonymous.md); the rest need an account.

## practice-actions.ts

### `export async function savePracticeSettingsAction(changes: Partial<PracticeSettings>): P...`

Only the changed keys are sent; the server merges them into the account's preferences.

### `export async function savePracticeBookmarksAction(changes: Partial<Record<string, boole...`

Problem id → bookmarked, for the ones that changed.

## practice-settings.ts

### `export interface PracticeSettings {`

Keys are the account's `ui_prefs` keys, registered in the backend's onboarding uiPrefSpecs.

### `practice_font_size: 13,`

Smaller than the 14px lab default: monospace at the body text size looks larger than the description beside it.

### `export function readPracticeSettings(saved: Record<string, unknown> | null | undefined)...`

The saved settings, with the default for anything never saved or not an offered choice.

## practice-shortcuts.ts

### `const mod = (code: string) => (e: KeyboardEvent) =>`

Matched on e.code (the physical key): with Alt held, e.key is a different character on macOS.

### `export const PRACTICE_SHORTCUTS: readonly PracticeShortcut[] = [`

The one list both the key handler and the settings dialog read.

### `export const PRACTICE_EDITOR_SHORTCUTS: readonly Pick<PracticeShortcut, "label" | "keys...`

Handled by the editor itself; listed so learners can find them.

## practice-types.ts

### `export const PRACTICE_DIFFICULTY: Record<string, { label: string; className: string }> = {`

LeetCode's names and colors for the course difficulty levels.

## review-suggestions.ts

### `const SUGGESTIONS: Record<"finished" | "started", Record<Tone, string[]>> = {`

Sentences a learner can start their review from. What fits depends on how they feel (the stars) and on whether they
have finished the course or are still partway through it.

### `export function reviewSuggestions(rating: number, courseComplete: boolean): string[] {`

Starting sentences for a review, fitted to the stars given and to whether the course is finished; none before a rating.

### `export const isSuggestion = (text: string): boolean => ALL.has(text.trim());`

True when the text is one of the suggested sentences untouched, so it can be swapped without losing anything the learner wrote.

### `export function nextSuggestion(rating: number, courseComplete: boolean, current: string...`

The suggestion after `current` in this rating's list; the first when `current` is not one of them.

## run-cache.ts

### `const RETRYABLE = new Set(["runtime_error", "tle"]);`

These can come from a busy engine rather than from the code, so running again is worth it.

### `export class RunCache {`

Results of earlier sample runs, so running unchanged code costs no request.

### `if (this.entries.size > MAX_ENTRIES) this.entries.delete(this.entries.keys().next().val...`

A Map keeps insertion order, so the first key is the oldest.

## runnable-languages.ts

### `export const RUNNABLE_LANGUAGES: Record<string, string> = {`

Must stay in sync with pistonLabLanguages (backend/internal/labs/piston.go).
Plain module (no "use client") so ModuleNotes, a Server Component, can call
isRunnableLanguage() directly — every export of a "use client" file becomes
a client reference, which throws if invoked from server code.

## sanitize.ts

### `const YOUTUBE_EMBED_PREFIX = "https://www.youtube-nocookie.com/embed/";`

Lesson HTML comes from author-controlled markdown (raw HTML passes through
marked untouched) and from block templates, then is injected with
dangerouslySetInnerHTML for every learner and for anonymous public courses.
Everything goes through this allowlist first: no script, no event handlers,
no javascript: URLs, and iframes only for the YouTube embed the block
templates emit.

### `"*": ["class"],`

No id/name: author markup must not clobber page globals (window.<id>) or
collide with the heading ids annotate() adds after sanitizing.

### `allowedClasses: {`

Only the classes the block templates and prose-content CSS use: an
arbitrary utility class (fixed inset-0 …) could overlay the app with a fake login.

### `transformTags: {`

Every external link opens in a new tab and can never reach window.opener.

## section-groups.ts

### `interface GroupedSection<T extends { group_title: string | null }> {`

Nests consecutive course sections that share a group_title (e.g. a
"Backend" heading grouping "Python"/"Django"/"FastAPI" sections) under one
group heading. Sections stay a flat, position-ordered list in the DB
(backend/internal/courses) — this is purely a render-time grouping, so it
assumes `sections` is already ordered by position like every CourseTree/
CourseSection API response already is.

### `isGroupStart: boolean;`

Render a group heading (section.group_title) directly above this section.

## slim-tree.ts

### `export function withoutBodies(tree: CourseTree): CourseTree {`

Lesson markdown can be tens of KB per module; the sidebar only needs
titles/types. Passing the full tree into client components serialized every
lesson body into the RSC payload on each navigation (~300 KB for a 50-lesson course).

## sql-playground.ts

### `const SEED_SQL = '`

Original sample dataset for the SQL Mastery course's in-browser "Try it
Yourself" boxes — a small library domain. Chosen because it naturally
covers every topic in the course on one schema: multi-table joins,
aggregation, NULL handling (an open loan has no return_date), dates, a
self-join (members.referred_by), and a "never happened" subquery (a book
with zero loans).

### `function loadSqlJs(): Promise<SqlJsStatic> {`

Lazily loads the sql.js WASM engine once per page session (module-level
cache, shared by every LessonSqlRunner instance) — no useEffect needed
since this is only ever invoked from an event handler.

### `sqlJsPromise = initSqlJs({ locateFile: () => "/sql-wasm.wasm", useOldExtensionFunctions...`

true is sql.js's own default; its types require it to be spelled out.

### `export async function createSeededDatabase(): Promise<Database> {`

Each try-it box gets its own fresh, isolated database so edits in one
box (INSERT/UPDATE/DELETE) never leak into another box on the same page.

### `export async function gradeQuery(studentQuery: string, solutionQuery: string): Promise<...`

Grades a practice exercise: runs the student's query and the lesson
author's solution query against two independent, freshly-seeded databases
and compares their output. Compares cell values only (not column aliases),
so `SELECT title AS t` still matches a solution written as `SELECT title`.
Row order matters only if the solution query itself contains ORDER BY —
otherwise both result sets are sorted before comparing, since two queries
that are logically equivalent may return rows in a different order.

## sql-wasm.test.ts

### `it("matches the installed sql.js", () => {`

The browser runs sql.js's JS against this checked-in copy, so a dependency bump must update both.

## tidy-code.ts

### `export function tidyCode(code: string, tabSize: number): string | null {`

Whitespace-only formatting for languages the editor has no formatter for (Python): tabs in the
indentation become spaces, trailing spaces go and the file ends in one newline. Returns null
for code with multi-line strings, where any of that would change what the program says.

## tracker.ts

### `const TICKABLE_TYPES: ReadonlySet<string> = new Set(["video", "pdf", "notes", "system_d...`

Mirrors backend/internal/courses (clientCompletableModuleTypes): lab and assessment modules complete only through a
server-checked pass, so the overview never offers a tick for them.

### `export interface TrackerModule {`

What a row needs beyond the shared item shape.

### `hasLab: boolean;`

A lab is attached to this module.

### `problemCount: number;`

Practice problems inside a coding lesson; 0 elsewhere.

### `reason: string | null;`

Why the row has no tick, when it has none.

### `export function notTickableReason(m: CourseModule): string | null {`

Why a learner cannot tick this module from the overview; null when they can.

### `export function lockedIds(sections: CourseSection[], doneIds: ReadonlySet<string>, enfo...`

Same rule as the backend's lockTree: after the first unfinished required module, everything is locked.

### `function uniqueTitles(sections: CourseSection[]): string[] {`

Section titles can repeat across a group; the accordion keys on the title, so repeats get a number.

### `export function toTrackerItems(courseId: string, sections: CourseSection[], progress: M...`

The course's modules as the items the paths page lists: the module id is the key, the section is the category,
and completed modules are "done". Everything the paths page tracks beyond that stays at its empty value.

### `export function trackerModules(sections: CourseSection[]): Map<string, TrackerModule> {`

Per-module extras the row needs, by module id.

### `export function sectionGroups(sections: CourseSection[], visible: PathItem[]): ItemGrou...`

The sections that still have rows after filtering, in course order; a "group_title" heading sits on the first of each run.

### `export function nextUp(sections: CourseSection[], doneIds: ReadonlySet<string>, locked:...`

The first module the learner can open that is not done yet.

### `export function formatMinutes(totalMinutes: number): string {`

"1h 20m", "45m"; "Self-paced" when there is no time to show.

### `export function answeredItem(courseId: string, moduleId: string, completed: boolean): P...`

What the server now holds for a module just saved, in the shape the save queue keeps on screen until the refreshed
page arrives. Only the progress fields are read from it.

### `export function lastChanges(updates: ProgressUpdate[]): ModuleChange[] {`

One change per module: the last tick or untick it got, in the order the modules were first touched.

## use-course-draft.ts

### `const pendingFiles = useRef<Map<string, File>>(new Map());`

File references — not in React state (File objects are not serializable)

### `const removedSectionIds = useRef<Set<string>>(new Set());`

Real backend IDs removed from the draft since load — diffed against on save.

### `const setInfo = useCallback(`

── Info ──────────────────────────────────────────────────────────────────

### `const addSection = useCallback(() =>`

── Sections ──────────────────────────────────────────────────────────────

### `const addModule = useCallback((sectionLocalId: string, type = "notes") =>`

── Modules ───────────────────────────────────────────────────────────────

### `const setBlocks = useCallback(`

── Blocks ────────────────────────────────────────────────────────────────

### `setInfo,`

info

### `addSection,`

sections

### `addModule,`

modules

### `setBlocks,`

blocks

### `setStatus,`

navigation

## use-cover-compression.ts

### `export function useCoverCompression() {`

Runs a newly selected cover image through client-side compression and
holds a before/after preview until the caller confirms which version
(compressed or original) to commit. Object URLs are created once per
compression run and revoked on clear()/re-run, rather than recreated on
every render. Single useState keeps this within the project's per-file
state budget.

## use-practice-bookmarks.ts

### `export function usePracticeBookmarks(problems: PracticeProblem[]) {`

Bookmarked problems: toggled at once, saved in one batched request.

## use-practice-code-actions.ts

### `const BUILT_IN_FORMATTER = new Set(["javascript", "typescript"]);`

The editor ships a real formatter for these.

### `export function usePracticeCodeActions(drafts: ReturnType<typeof usePracticeDrafts>, pr...`

The editor toolbar's code actions. Each change it makes can be undone with Ctrl+Z.

## use-practice-drafts.ts

### `const draftKey = (userId: string, problemId: string, language: string) => 'mf:practice:...`

ponytail: unsubmitted code lives only in this browser's localStorage, keyed by
user; the account keeps submitted code. Move drafts to the backend if learners
need them across devices.

### `}`

server render, or storage blocked
storage full or blocked: the draft still lives in state

### `export function usePracticeDrafts(userId: string) {`

The editor's language and code per problem: draft, then last submission, then starter code.

## use-practice-history.ts

### `export function usePracticeHistory() {`

Submission history, fetched when the learner opens it (never on page load).

### `setHistory((prev) => (prev.problemId === problemId ? { ...prev, error: null } : { probl...`

keep the list on screen while the same problem refreshes

## use-practice-layout.ts

### `export const EDITOR_COLLAPSED_PX = 38;`

The editor's height once collapsed: just its header strip.

### `export const PRACTICE_SIZES: Record<PracticeArrangement, { columns: Record<string, numb...`

Panel sizes in percent. "default" stacks the console under the editor; "leet" puts it in a
third column, so the description gives up some width. `work` is the editor/console split.

### `export function usePracticeLayout() {`

What is open and showing on the workspace, for this visit only. Panels are collapsed, never
unmounted, so the editor keeps its undo history; their sizes are the source of truth, so a
panel dragged shut and one closed by a button look the same.

### `if (!panel.current) patch({ [flag]: collapsed });`

The stacked small-screen layout has no panels, so the flag is set directly.

## use-practice-run.ts

### `cached: boolean;`

The result of an earlier run of exactly this code, shown without running it again.

### `const REPLY_DEADLINE_MS = 45_000;`

Longer than the code engine's own 30s limit, so it only fires when a reply is lost on the way back.

### `function withDeadline<T>(reply: Promise<ActionResult<T>>): Promise<ActionResult<T>> {`

The action's reply, or an error result once the deadline passes, so Run and Submit never stay disabled.

### `export function usePracticeRun(onSubmitted: (problemId: string) => void) {`

Run (sample cases) and Submit (every case) state, plus the problems solved this visit.

### `const runFor = (problemId: string): PracticeRun => (run.problemId === problemId ? run :...`

The console state of one problem; another problem's result never shows under it.

## use-practice-settings.ts

### `export function usePracticeSettings(saved: PracticeSettings) {`

The account's practice settings: applied at once, saved in one batched request.

## use-practice-shortcuts.ts

### `const matches = (e: KeyboardEvent) =>`

Keys typed in a dialog (settings, problem list, report) belong to the dialog.

### `useKeyboardShortcut(enabled, matches, (e) => {`

Capture phase: otherwise the editor takes Ctrl+Enter and inserts a line.

## use-practice-timer.ts

### `startedAt: number | null;`

When the running stretch began; null while paused.

### `bankedMs: number;`

Time from earlier stretches.

### `export function usePracticeTimer() {`

An optional practice stopwatch or countdown. Nothing is enforced when it runs out.

### `const toggle = () => setClock((c) => (c.startedAt === null ? { ...c, open: true, starte...`

Starts (opening the timer if needed) or pauses.

### `const toggleOpen = () => (clock.open ? setClock(CLOSED) : toggle());`

Showing the timer starts it; hiding it clears it.

## `frontend/lib/courses/vim-mode.ts` and `monaco-global.js`

`monaco-vim` imports `monaco-editor/esm/...`, which would bundle a second Monaco beside the self-hosted AMD one.
`next.config.ts` aliases that import to `monaco-global.js`, which re-exports the `window.monaco` already loaded by the
editor. It is imported lazily, so learners who leave vim off never download it.
