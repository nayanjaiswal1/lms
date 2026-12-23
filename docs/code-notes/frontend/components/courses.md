# frontend/components/courses

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## anon-course-banner.tsx

### `export function AnonCourseBanner({ nextPath }: AnonCourseBannerProps) {`

Sits above the lesson content on every anonymously-viewed public course
page (docs/anonymous.md) — the one place that tells the visitor their
completions/notes/reflections are browser-local, and gives them a way out
(sign in) that carries them back to the exact lesson they were on.

## anon-lesson-notes.tsx

### `export function AnonLessonNotes({ courseId, moduleId, initialContent }: AnonLessonNotes...`

Anonymous counterpart to lesson-notes.tsx — same floating panel, saved to
localStorage instead of via saveLessonNoteAction. Migrated into a real
lesson note on login (see anon-progress-migrator.tsx).

## anon-lesson-page.tsx

### `const READABLE_TYPES = new Set(["notes", "system_design"]);`

Module types docs/anonymous.md scopes anonymous reading to — everything
else (video/pdf/assessment/lab) needs a signed URL or a session tied to a
real user, so it prompts sign-in instead.

### `export function AnonLessonPage({ course, currentModuleId, translations, activeLocale }:...`

Anonymous rendering of the course-learn page (docs/anonymous.md) — the
unauthenticated branch of app/(app)/courses/[slug]/learn/[moduleId]/page.tsx.
Reuses every purely-presentational piece of the authenticated page
(sidebar rail/drawer, progress bar/rail, TOC, nav footer) driven by a
ModuleProgress[] array computed from localStorage instead of the server —
only the interactive leaves (complete button, notes) have
anonymous counterparts, since those are the ones that write somewhere.

### `useEffect(() => {`

localStorage only exists client-side — hydrate once after mount rather
than during render, so server and first client render match.

## anon-module-complete-button.tsx

### `export function AnonModuleCompleteButton({ completed, onToggle, className }: AnonModule...`

Anonymous counterpart to module-complete-button.tsx — no server round trip
(the caller, anon-lesson-page.tsx, owns the localStorage write) and no
knowledge-check/lab gate, since anonymous access is only offered for
notes/system_design modules, which never carry either.

## anon-module-notes.tsx

### `function SignInToTry({ what }: { what: string }) {`

Placeholder for segment types that need a real account to be meaningful —
grading a knowledge check, tracking a SQL-challenge attempt, or opening a
lab task all write server-side progress an anonymous visitor doesn't have.

### `export function AnonModuleNotes({ segments, isSystemDesign }: AnonModuleNotesProps) {`

Read-only anonymous counterpart to module-notes.tsx (docs/anonymous.md):
same segment rendering, but interactive segments that need a real account
(knowledge checks, SQL challenges, lab tasks) become a sign-in prompt
instead, and code blocks never get the live in-page runner.

## anon-progress-migrator.tsx

### `export function AnonProgressMigrator({ user }: AnonProgressMigratorProps) {`

Mounted once in the authenticated app shell (app/(app)/layout.tsx). The
first time an authenticated user's session includes leftover anonymous
progress (docs/anonymous.md — built up browsing a public course before
logging in, see lib/courses/anon-progress.ts), this folds it into their
real account and clears the local copy. Renders nothing; no-ops instantly
when there's nothing pending or no one is logged in.

## browse-more-card.tsx

### `const FAN = [`

Fanned left / centre / right; each spreads a little further on hover.

### `const topicOf = (title: string) => title.split(":")[0]?.trim() || title;`

"SQL Mastery: From Scratch to Interview-Ready" -> "SQL Mastery".

### `courses: Course[];`

Catalog courses the learner is not enrolled in (active or archived).

### `export function BrowseMoreCard({ courses }: BrowseMoreCardProps) {`

Last tile of My Courses: shows how much more the catalog holds and links to it. Renders nothing when there is nothing left to browse.

### `const covers = [...courses]`

Real covers first so the fan looks like the catalog, initials only fill the gaps.

### `{covers[0]?.cover_url && (`

Backdrop: the lead cover blurred for colour, a soft glow, and rings radiating behind the fan.

## catalog-page.tsx

### `async function CatalogFilters({`

Filter bar whose options (tags, levels, price) come from the catalog; the
fallback renders without them until the catalog loads.

### `const merged = filterAndSortCourses(`

Own drafts don't appear in the published catalog `courses` already covers
— append any owned course not already listed there.

### `discovery?: boolean;`

Continue-learning row; off on the browse page, whose job is the catalog only.

## course-actions-menu.tsx

### `export function CourseActionsMenu({ courseId, archived, isFree }: CourseActionsMenuProp...`

Learner's course menu: archive/unarchive (access and progress stay) and unenroll (deletes progress, free courses only).

## course-card-cover.tsx

### `export function CourseCardCover({ course }: CourseCardCoverProps) {`

5:2 cover with no overlays; shared by the grid card and its hover popover so they stay identical.

## course-card-hover-panel.tsx

### `const SEGMENT_CAP = 12;`

More lessons than this are bucketed so each segment stays wide enough to read.

### `export function CourseCardHoverPanel({`

Content of the enrolled card's hover popover: a larger copy of the card (cover included). `ExpandableCourseCard`
owns the positioning and the open/close animation; the description clamps to three lines.

## course-card.tsx

### `export async function CourseCard({`

Async only to read the deployment's currency — getPaymentsCurrency is
React-cached, so a grid of cards still resolves it once per render.

### `const expandable = enrolled && !owned;`

Netflix-style: a learner's own enrolled cards open into a larger card on hover.

### `{showPrice && wishlisted !== undefined && (`

Heart on a card the viewer can still buy or enroll in. Callers pass `wishlisted` only for a signed-in viewer (the guest catalog leaves it out).

### `<div className="flex-1" />`

Spacer so footers align across the grid regardless of title length

### `className="absolute inset-x-px bottom-px h-1.5 overflow-hidden rounded-b-[calc(var(--radius-xl)-2px)] bg-muted"`

The progress bar is inset 1px, with the radius reduced by the border and ring, so the inset ring marking the
last-opened course stays visible around it.

## course-cover.tsx

### `export function CourseCover({ title, url, className }: CourseCoverProps) {`

The course's thumbnail; nothing when the course has none.

## course-details.tsx

### `showPreviews?: boolean;`

Visitors see how many lessons they can open without enrolling.

### `export function CourseIncludes({ course, showPreviews = false }: CourseIncludesProps) {`

"This course includes": the lesson types and how many of each.

### `export function CourseDetails({ course }: { course: CourseDetailForViewer }) {`

The course's numbers at a glance, plus what it includes; the enrolled page keeps it below the lessons.

## course-docs-toggle.tsx

### `import { createSpaceAction } from "@/lib/wiki/actions";`

Course management reaches into the wiki feature deliberately — enabling
"Course Docs" creates a course-linked wiki space, per docs/wiki.md's
"Course-linked spaces — auto-created when instructor enables wiki for a
course" — see the matching boundaries/dependencies allow-list entry in

## course-extras.tsx

### `export function CourseExtras({ slug, certificateUuid, hasFinalTest, docsSlug }: CourseE...`

Everything an enrolled learner uses around the lessons: certificate or final test and the course docs.

## course-filters.tsx

### `const DURATIONS = [`

Total course length buckets over estimated_hours; max is exclusive.

### `priceMin: number | null;`

Price bounds in major units (499, not paise); null = unbounded.

### `export function parseCourseFilters(raw: RawParams): CourseFilterState {`

Unknown values fall back to "all" so a hand-edited URL never yields an empty page.

### `function parsePriceRange(min: string | undefined, max: string | undefined) {`

An inverted range is swapped rather than emptying the catalog.

### `function collectTags(courses: Course[]): string[] {`

Distinct tags across a course list, most used first, for the tag filter menu.

### `export function catalogFacets(courses: Course[], f: CourseFilterState) {`

Options come from the courses in view: only levels some course has, and the
price filter, price range and price sorts only when a course is paid. An
option already in the URL stays listed so it can be cleared.

### `const byNewest = (a: Course, b: Course) => b.created_at.localeCompare(a.created_at) || ...`

Stable total order: every sort falls back to newest, then id, so pages never reshuffle.

### `courses?: Course[];`

Courses the options are derived from; the Tags chip is hidden when none carry tags and the Level chip when fewer than two levels exist.

### `const tagOptions = [...new Set([...f.tags, ...tags])];`

Selected tags stay listed even when no course in view carries them.

## course-header.tsx

### `actions?: ReactNode;`

Right-aligned control beside the title (the learner's course menu).

### `export function CourseHeader({ course, currency, actions }: CourseHeaderProps) {`

The course's title block, laid out like a path's: title, chips, description. The price shows only before enrolling.

### `{actions && <div className="-my-2 shrink-0">{actions}</div>}`

Negative margin: the menu's 44px touch target must not make the title row taller than the title.

## course-module-row.tsx

### `const TICK = "inline-flex h-6 w-6 shrink-0 items-center justify-center rounded-full bor...`

a small circle; the button's ::after grows its tap area to 44px without growing what is drawn

### `locked: boolean;`

The course order keeps this module closed until the earlier ones are done.

### `cta?: string;`

Set on the next lesson to open: the label of the button that opens it.

### `export function CourseModuleRow({ item: serverItem, module, href, locked, cta }: Course...`

One module in the overview: a tick (or the reason there is none), its type, and a link into the lesson.

### `const isLastOpened = useLastOpenedId(serverItem.path_id) === serverItem.id;`

coming back from a lesson: mark the module you left from

## course-progress-bar.tsx

### `<svg aria-hidden className="h-14 w-14 -rotate-90" viewBox="0 0 36 36">`

-rotate-90 only on the circles (no text inside) so the arc starts
at 12 o'clock instead of SVG's default 3 o'clock, without having
to counter-rotate a nested <text> element back upright.

## course-progress-provider.tsx

### `const NO_INTERVALS: number[] = [];`

A course has no revision steps: the status ops it queues never read the schedule.

### `export function CourseProgressProvider({ courseId, slug, children }: { courseId: string...`

The course's one save queue: the overview's ticks and the lesson's "Mark as Complete" both queue into it, so a burst
of changes is one debounced request and the page shows each result at once (see ProgressSyncProvider).

### `const skipChecks = useRef(false);`

read at send time so a changed preference does not rebuild the queue (and drop what it still holds)

## course-progress.tsx

### `export function CourseProgress({ done, total, minutesLeft }: CourseProgressProps) {`

The learner's progress: the ring with its percentage, the count in words, and the time left.

## course-reviews-list.tsx

### `reviewCount: number;`

Every rating, written or not; the list below holds only the written ones.

### `export function CourseReviewsList({ reviews, avgRating, reviewCount }: CourseReviewsLis...`

What every learner wrote about the course, newest first, under its average rating.

## course-row-card-v2.tsx

### `export function CourseRowCardV2({ course, progress }: CourseRowCardV2Props) {`

Horizontal course row: cover on the left, stats + CTA on the right, chips
along the bottom. The CTA link is stretched over the whole card.

## course-sidebar-drawer.tsx

### `export function CourseSidebarDrawer({`

The full course tree lives in a right-anchored drawer on mobile — kept
distinct from the app's own left-anchored nav drawer (mobile-nav.tsx) so
the two never look interchangeable.

## course-sidebar-rail.tsx

### `defaultCollapsed?: boolean;`

Initial state only; change the element's `key` to apply a new default.

### `export function CourseSidebarRail({`

Desktop rail for the course-learn page — flush against the viewport edge
(replaces the product sidebar there) with its own back-to-dashboard link,
course module tree, a drag handle to resize, and a collapse button that
leaves a slim strip with the expand button.

## course-sidebar.tsx

### `onNavigate?: () => void;`

Closes the mobile drawer after a module link is clicked.

### `progressClassName?: string;`

At xl+ the progress bar moves into the ModuleProgressRail; pages without that rail pass "".

### `const revealCurrent = useCallback((list: HTMLDivElement | null) => {`

Brings the open lesson to the middle of the list. Scrolls the list only (scrollIntoView would move the page too),
and only when the list appears or the lesson changes, so it never undoes the learner's own scrolling.

### `const iconOffset = sectionTitle ? "" : "mt-0.5";`

Centres the icon on the first line: a section label is shorter than a title line, so it needs no nudge.

### `if (mod.locked) {`

Sequentially locked: not a link, so it can't be opened; the tooltip says why.

### `const onlyLesson = section.modules.length === 1 && section.modules[0].problems ? sectio...`

A section that is one lesson of problems lists them directly: a lesson row would only repeat the header.

### `{section.modules.length === 1 && !section.modules[0].problems ? (`

A one-module section is a direct link: no accordion to open first. A lesson with problems
is a list of its own, so it gets the same group header as any other section.

## course-tab-page.tsx

### `export function CourseTabPage({ course, currency, active, groupId, children }: CourseTa...`

An enrolled course's Revision, FAQ or Reviews tab: breadcrumb, the course's title block, the tabs, then the tab's content.

## course-tabs.tsx

### `groupId?: string;`

A group the learner came from; carried along so "Ask a question" keeps working on the FAQ tab.

### `export function CourseTabs({ slug, active, groupId, className }: CourseTabsProps) {`

Content, Revision, FAQ and Reviews of an enrolled course: one page each, so a refresh or a shared link keeps the tab.

## course-tracker-filters.tsx

### `type: string;`

A module type, or "all".

### `types: string[];`

The module types this course actually has.

### `export function CourseTrackerFilters({ status, type, types }: CourseTrackerFiltersProps) {`

Status and Type chips; the choice lives in the URL, so a refresh or a shared link keeps it.

## course-tracker.tsx

### `header: ReactNode;`

The course's title block (title, instructor, description).

### `cover: ReactNode;`

The thumbnail, top of the right column.

### `details: ReactNode;`

The course details card, in the right column.

### `tabs: ReactNode;`

The Content / Revision / FAQ / Reviews tabs, above the filters.

### `export function CourseTracker(props: CourseTrackerProps) {`

The enrolled course page: the paths layout over the course's sections, with ticks that save in batches.

### `const live = useOptimisticItems(items);`

the rows apply their own queued ticks; the counts, filter and lock below read the same ticks through `live`

### `const started = doneIds.size > 0 || progress.some((p) => p.status !== "not_started");`

"Continue" once the learner has finished or opened any lesson, "Start" before that

### `return (`

title and the lesson list on the left; the cover, progress and details are one column on the right (below the title on phones)

## course-wizard.tsx

### `finalTest?: FinalTestConfig | null; // present only in edit mode`

present in edit mode, absent when creating a new course

### `certificateRule?: CertificateRule | null; // present only in edit mode`

present only in edit mode

### `}`

present only in edit mode

### `async function resolveBlockFiles(`

─── Helpers ─────────────────────────────────────────────────────────────────

### `const TABS: { id: WizardTab; label: string }[] = [`

─── Tab bar ─────────────────────────────────────────────────────────────────

### `export function CourseWizard({ course, finalTest, certificateRule }: Props) {`

─── Wizard ───────────────────────────────────────────────────────────────────

### `let coverUrl = wiz.draft.info.cover_url;`

1. Upload cover image if a new file was selected

### `for (const sectionId of wiz.removedSectionIds.current) {`

Deletions are best-effort: a module whose parent section was also
removed is already gone via cascade, so a redundant delete 404s harmlessly.

### `const originalSections = new Map(existing.sections.map((s) => [s.id, s]));`

Diff against the tree the wizard was loaded with — only write what the
user actually touched, instead of resending every section/module on
every save.

## design-attempt-selector.tsx

### `export function DesignAttemptSelector({ moduleId, attempts, selectedAttemptId, onSelect...`

The reference product's colored-dot "attempt" row — restart a question
from a blank canvas without losing earlier tries.

## design-canvas.tsx

### `const Excalidraw = dynamic(`

@excalidraw/excalidraw is a heavy, canvas/DOM-dependent client library —
dynamic-imported with ssr:false per the frontend heavy-dependency rule
(same pattern as components/shared/code-editor.tsx for Monaco). This file
is itself only reachable from a system_design module, so the CSS import
above never ships on pages without one. (A dynamic import() of a bare CSS
file inside the loader below fails under Turbopack — "not an ecmascript
client module" — so it has to be a static import instead.)

### `export function DesignCanvas({ moduleId, attemptId, initialScene }: DesignCanvasProps) {`

Keyed by attemptId from the parent (module-system-design-client.tsx) so
switching attempts remounts this component with fresh initialData instead
of needing state to resync an already-mounted Excalidraw instance.

## design-chat-panel.tsx

### `export function DesignChatPanel({ moduleId, initialMessages }: DesignChatPanelProps) {`

"Ask clarifying questions" tab — a chat thread grounded in the question's
guidance, scoped per student per question (persists across attempts).

## design-feedback-panel.tsx

### `export function DesignFeedbackPanel({ moduleId, attemptId, initialFeedback }: DesignFee...`

"Get feedback" action — critiques the current attempt's canvas content
against the question's guidance. Re-running replaces the stored feedback,
matching the reference product's re-gradable "Get feedback" button.

## design-guidance-panel.tsx

### `export function DesignGuidancePanel({ segments }: DesignGuidancePanelProps) {`

The "How to answer" tab — reuses the same markdown segment rendering as
ModuleNotes (html/code/image), minus lab-task handling which doesn't apply
to system_design modules. The guidance content itself is the module's
existing content_body (e.g. "Why interviewers ask this" / "Requirements")
— no separate question-bank authoring needed.

## difficulty-pill.tsx

### `export function DifficultyPill({ difficulty }: Pick<Course, "difficulty">) {`

Difficulty as a small pill in a card's meta row, so it never covers the cover art.

## expandable-course-card.tsx

### `children: ReactNode;`

The card's normal content.

### `popover: ReactNode;`

What the enlarged card shows; rendered on the server and passed through.

### `export function ExpandableCourseCard({`

Netflix-style card shell: a hover (after a short intent delay) or keyboard focus opens an enlarged copy of the
card over the grid. The popover is a child of the article, so moving onto it keeps the card hovered.

### `const schedule = (next: boolean, delay: number) => {`

One pending timer at a time: entering and leaving each replace whatever the other scheduled.

## final-test-client.tsx

### `useEffect(() => {`

Countdown timer — browser-clock side effect with no server-component
alternative, same justification as components/assessments/eval-poller.tsx.
Auto-submits once time runs out so a stalled tab can't dodge the limit.

## format-sql-cell.ts

### `export function formatSqlCell(value: SqlValue): string {`

Display text for one sql.js result cell; blobs are shown as a placeholder.

## guest-catalog.tsx

### `export async function GuestCatalog({ basePath, searchParams, title }: GuestCatalogProps) {`

Signed-out view of the course catalog: only the published, opted-in courses
(`/api/public/courses`), with the same filters as the member catalog.

## instructor-hover.tsx

### `export function InstructorHover({ name, instructor }: InstructorHoverProps) {`

Author name on a course card with a hover/focus preview. Sits above the
card's full-area link overlay (relative z-raised) so hovering reaches it.

## lazy-sql.tsx

### `const loading = () => <Skeleton className="h-40 w-full" />;`

The SQL widgets pull in sql.js; load it only on lessons that actually contain one.

## lesson-code-block.tsx

### `locked?: boolean;`

Course-level kill switch (courses.disable_code_run) — Run never shows here, regardless of the selected variant.

### `export function LessonCodeBlock({ variants, locked = false }: LessonCodeBlockProps) {`

Learner-facing entry point for every lesson code segment: picks the live
runner vs. a static display based on the currently selected variant's own
language. A segment usually carries one variant, in which case the header
is just a label; a segment authored with the `+` continuation marker
(see markdownToSegments) carries the same snippet in 2-3 real languages,
and the switcher picks between genuinely different source text — never a
relabel of one string. Switching variants remounts the runner/static block
(key={selectedIndex}) so each language gets its own fresh edit state.

### `if (!original && variants.length === 1) {`

Untagged fences (bare ``` blocks) are usually terminal output, not code
in a specific language — leave those exactly as before: no header at
all, just the block and a copy button. Multi-variant segments are always
language-tagged (the `+` marker requires a language), so this only ever
applies to a single-variant untagged block.

## lesson-code-runner.tsx

### `minLines?: number;`

Editor floor in lines — the solve page wants a tall LeetCode-style editor.

### `fill?: boolean;`

Stretches the editor to the height of its container instead of sizing to line count — used inside LabFixedConsole, where the panel itself provides the height.

### `languageSwitcher?: ReactNode;`

Replaces the static language label in the header with a caller-owned control (see LessonCodeBlock's language switcher). Falls back to plain text when omitted.

### `export function LessonCodeRunner({ language, initialCode, minLines = 4, fill = false, l...`

Interactive code block for lesson content: the snippet from the lesson is
editable and runnable in place (feature 2). Runs go through the session-less
snippet endpoint — no lab session, no scoring, just stdout/stderr.

## lesson-compiler-toggle.tsx

### `export function LessonCompilerToggle({ language }: LessonCompilerToggleProps) {`

Right-rail entry point for a blank scratch compiler in this lesson's
language — separate from the inline runners already sitting on each code
block, for practicing without scrolling back to find one.

### `const bottomDockAllowed = useIsOrgFeatureEnabled(FEATURES.LESSON_COMPILER_BOTTOM_DOCK)`

Bottom-dock is a code-level toggle (FEATURES.LESSON_COMPILER_BOTTOM_DOCK,
see backend/internal/features/service.go's alwaysOrgEnabled) rather than
a live admin switch — org-disabled restricts this panel to right-dock only.

### `return (`

Hidden below md: LabFixedConsole only renders md+, so the toggle would
open nothing on phones — inline per-block runners still cover them.

## lesson-figure.tsx

### `export function LessonFigure({ src, alt, caption }: LessonFigureProps) {`

Inline diagram card for lesson (notes) modules: bordered canvas with a
fullscreen toggle, caption below. Client leaf — the surrounding lesson
stays a server component.

## lesson-html.tsx

### `segmentIndex?: number;`

Index of this segment within the lesson's segment list — lets the
highlight flow anchor a selection to "segment N, occurrence M" instead
of matching by text alone. Omit for html rendered outside a highlight
context (e.g. the design guidance panel).

### `export function LessonHtml({ html, segmentIndex }: LessonHtmlProps) {`

Lesson html segment with one job on top of dangerouslySetInnerHTML:
clicks on LeetCode problem links open the in-app solve page instead of
navigating away. Course slug and module id come from the learn-page path
(/courses/[slug]/learn/[moduleId]) so the solve page can link back.

## lesson-knowledge-check.tsx

### `export function LessonKnowledgeCheck({ moduleId, questions }: LessonKnowledgeCheckProps) {`

Layout-only — owns no state of its own. Each question tracks its own
submit/outcome locally and reports a pass up through useModuleGate(),
which ModuleCompleteButton reads to decide whether Mark Complete unlocks.

## lesson-lab-hero.tsx

### `pageTitle?: string`

The lesson page's own title — when it matches the lab's title (the
common case: one lab per lesson, same name), the not-started card skips
its own heading instead of repeating a title already visible above it.

### `export function LessonLabHero({ pageTitle }: LessonLabHeroProps = {}) {`

Rendered once, immediately before the first [[lab-task:N]] marker in the
lesson body — the Google Cloud Skills Boost equivalent of the top
"instance details" panel that precedes the per-task check cards.

### `if (initialSession && (initialSession.session.status === "running" || initialSession.se...`

Once running, the workspace and the floating session pill (status, tasks, timer, End Lab) live in
<LessonLabWorkspacePane>, so the hero has nothing left to show.

### `<div className="flex flex-wrap items-center gap-1.5">`

lab_type now shown in the lesson header's badge row (page.tsx
moduleMeta) instead — duration stays here rather than joining it
up there, since the header already has the lesson's own estimated
reading-time clock badge; two clock badges with different meanings
but often the same number read as one duplicated fact.

## lesson-lab-provider.tsx

### `export function LessonLabProvider({ lab, initialSession, children }: LessonLabProviderP...`

Mirrors ModuleLabClient's start/end flow (same actions, same
router.refresh()-driven provisioning->running transition) but exposes
state via context instead of owning the render, since the lesson body
needs to render a hero *and* scattered per-task cards around it.
verifyBridge is *not* a second useLabVerify instance — LabWorkspaceContent
(rendered by LessonLabHero) owns the one true instance and reports it up
here via onVerifyStateChange, so the terminal's own Check button and the
inline task cards always agree.

### `useEffect(() => {`

Tells LabProvisioningWatcher "this page's own inline UI covers lab.id" —
otherwise it can't distinguish that from "I'm on some *other* course
learn page that happens to embed a different lab," and would wrongly
suppress its toast for a session provisioning elsewhere. See that
component's isInlineHosted for the read side.

## lesson-lab-task-card.tsx

### `export function LessonLabTaskCard({ position }: LessonLabTaskCardProps) {`

Google Cloud Skills Boost style "Check my progress" card, placed inline at
a task's own point in the lesson via the [[lab-task:N]] marker. Reads the
same verify state LabWorkspaceContent's terminal Check button reads, via
LessonLabProvider's bridge — there's only one source of truth.

## lesson-lab-workspace-pane.tsx

### `export function LessonLabWorkspacePane() {`

Running-lab counterpart to LessonLabHero: the terminal, docked to the bottom
of the window under the lesson, with the lab's timer and End Lab in its
header so they stay usable however far the lesson is scrolled.

### `const dockedLab = useMemo(() => ({ ...lab, layout: "console" as const }), [lab])`

The lesson docks every lab's terminal and lists its tasks inline in the lesson body, so whatever workspace
layout the lab authored (the default is the split Tasks + terminal one) must not decide the look here.

## lesson-language-menu.tsx

### `export function LessonLanguageMenu({ options, activeLocale }: LessonLanguageMenuProps) {`

Searchable language picker. Navigation (not state) selects the language: the
choice lives in the URL (?lang=), so it survives refresh and can be shared.

## lesson-language-switcher.tsx

### `function languageName(locale: string): string {`

Language names come from the browser/ICU locale data (Intl.DisplayNames)
rendered in the language's own tongue, so there is no list to maintain.

### `export function pickTranslation(translations: ModuleTranslation[], lang: string | undef...`

Picks the translation a `?lang=` value selects; anything unknown or absent
falls back to the original lesson body.

### `export function LessonLanguageSwitcher({ basePath, translations, activeLocale }: Lesson...`

Renders nothing for an untranslated lesson. Plain links — the language lives
in the URL (?lang=), so it survives refresh and can be shared.

## lesson-mcq-question.tsx

### `export function LessonMcqQuestion({ index, moduleId, question }: LessonMcqQuestionProps) {`

The mcq-typed sibling of LessonSqlCheckQuestion inside an embedded
knowledge check. Grading happens server-side (RecordCheckAttempt compares
the selection against the module's stored answer key) — this component
never sees or trusts a correctness claim from anywhere but the response.

## lesson-more-menu.tsx

### `hasKnowledgeChecks: boolean;`

The toggle only appears on a lesson that actually shows knowledge checks.

## lesson-notes.tsx

### `export function LessonNotes({ moduleId, initialContent, className }: LessonNotesProps) {`

A student's personal, editable overlay on a lesson — separate from the
lesson content itself (always visible on the page behind this panel).
Closing this panel never replaces or hides the underlying lesson content,
only sits alongside it. The same content this panel edits can also be
written by the student's connected AI client via the apply lesson_note op (note)
MCP tool (see mcpconnect docs).

### `const [lessonPanel, setLessonPanel] = useQueryState("lessonPanel");`

Shared with HighlightProvider — only one lesson overlay (notes or
highlight explain) may be open at a time.

## lesson-sql-challenge.tsx

### `export function LessonSqlChallenge({ moduleId, prompt, starter, solution }: LessonSqlCh...`

A graded practice exercise embedded directly in a lesson — write a query,
Run it to preview the result (ungraded), Submit to check it against the
lesson author's solution query. A correct submission calls the same
progress action ModuleCompleteButton uses, so solving it marks the lesson
module complete and awards the same XP/reward toast.

## lesson-sql-check-question.tsx

### `export function LessonSqlCheckQuestion({`

The sql-typed sibling of LessonMcqQuestion inside an embedded knowledge
check. Grading is client-side sql.js (gradeQuery, same as the standalone
lesson-sql-challenge.tsx) — ponytail: there is no server-side SQL executor
in this codebase (backend/internal/assessment/executor.go has no "sql"
entry either), so this stays client-graded; add a server SQL sandbox if
that trust level ever needs tightening. Unlike lesson-sql-challenge.tsx
this does NOT complete the module itself — it records the attempt and
marks the question passed in the shared gate, leaving ModuleCompleteButton
to gate on all questions in the check being passed.

## lesson-sql-runner.tsx

### `export function LessonSqlRunner({ initialQuery }: LessonSqlRunnerProps) {`

Runs entirely client-side against an in-browser SQLite engine (sql.js) —
the w3schools-style "Try it Yourself" box for the SQL Mastery course. No
backend round-trip, no container: each instance owns its own isolated,
seeded database so edits in one box never affect another on the page.

## lesson-static-code-block.tsx

### `languageSwitcher?: ReactNode;`

Replaces the static language label in the header with a caller-owned control (see LessonCodeBlock's language switcher). Falls back to plain text when omitted.

### `export function LessonStaticCodeBlock({ language, code, languageSwitcher }: LessonStati...`

Chrome-matched sibling of LessonCodeRunner for languages that aren't
runnable in-page (see isRunnableLanguage) — same header bar and copy
button, no editor/run affordances since there's nothing to execute.

## module-coding-practice.tsx

### `account: React.ReactNode;`

The account menu: it belongs to the app layout, so the page passes it in.

### `menu: React.ReactNode;`

The course outline button: the page holds the course tree.

## module-complete-button.tsx

### `export function ModuleCompleteButton({ courseId, moduleId, initialCompleted, className ...`

Ticks the lesson through the course's save queue (see CourseProgressProvider): shown at once, saved with the next batch.

### `aria-disabled={locked || undefined}`

aria-disabled, not disabled: a locked button stays focusable and hoverable so its tooltip can say why.

### `const hydrated = useSyncExternalStore(subscribeNever, () => true, () => false);`

useCountdown reports 0 seconds on the server and during hydration, which showed the button unlocked on a slow phone
until the client took over. Until hydration the read wait counts as the full minReadSeconds, so the button renders locked.

## module-gate-provider.tsx

### `labRequired: boolean;`

Whether this lesson has an attached lab, and whether that lab's session
has reached "completed" — independent of the knowledge-check gate above,
both must clear before ModuleCompleteButton unlocks. labCompleted is
meaningless when labRequired is false (no lab attached).

### `export function ModuleGateProvider({`

Shares "has this lesson's embedded knowledge-check been passed" state
between LessonKnowledgeCheck (marks a question passed on a correct submit)
and both ModuleCompleteButton instances (mobile, inside ModuleNotes, and
desktop, in the page's ModuleProgressRail) — they live in separate DOM
subtrees under page.tsx, so a shared Context is needed instead of lifted
component state. requiredIds is empty for any module without an embedded
check, so the gate is a no-op everywhere else.
labRequired/labCompleted piggyback on the same context for the attached-
lab gate — no client-side "mark passed" action exists for it (unlike the
knowledge check), it's just re-read from the server on every
router.refresh() the lab start/end/complete actions already trigger.

## module-lab-attach.tsx

### `export function ModuleLabAttach({ moduleId, currentLabId, options }: ModuleLabAttachPro...`

Picks the lab a notes lesson launches — via a `[[lab]]` marker in its body,
or the right-rail Launch Lab card when the body has no marker.

## module-lab-client.tsx

### `export function ModuleLabClient({ lab, title, moduleId, initialSession }: ModuleLabClie...`

Inline course-page counterpart to LabEnvironment/LabStartButton — same
start/end calls, but renders in place instead of navigating to
/labs/sessions/[sessionId]. router.refresh() re-runs the server-side
ModuleLab fetch (lab + active session), so provisioning->running and
end->overview transitions just fall out of a fresh server render.

### `router.push(ROUTES.labSession(result.data.id));`

Open the full-screen IDE workspace (CodeSandbox-style) instead of the
boxed in-page embed — the session page owns the provisioning wait.

### `const isConsoleLayout = lab.layout === "console";`

Console-layout labs flow the task checklist inline with the rest of
the notes and pin the terminal to the bottom of the viewport instead
(see LabFixedConsole) — they don't need a bounded box of their own.

## module-lab-required-toggle.tsx

### `export function ModuleLabRequiredToggle({ moduleId, initialRequired }: ModuleLabRequire...`

Per-placement Required toggle for a lab module row — course_modules.lab_is_required
(migration 044), not the lab's own legacy default.

## module-notes.tsx

### `disableCodeRun?: boolean;`

Course-level kill switch (courses.disable_code_run) — locks Run on every code block in this lesson.

### `disableKnowledgeCheck?: boolean;`

Course-level kill switch (courses.disable_knowledge_check) — drops the embedded Knowledge Check.

### `const isLabOpen = Boolean(lab && initialSession && isLabSessionActive(initialSession.se...`

True once the linked lab is actually running — ModuleNotes then puts the
notes and the live workspace side by side instead of stacking the
workspace inline where the [[lab-task:N]] marker happens to fall.

### `const body = (`

While the lab is not-started OR provisioning, page.tsx's rail owns the
hero (badges, title, Launch button / provisioning status) — see
showLabInRail there. Once running, the hero draws nothing: the floating
session pill (LessonLabWorkspacePane) carries status, tasks, timer and End Lab.

### `return (`

The block owns its own language switcher and picks the live
runner vs. a static display for whichever language is
currently selected — see lesson-code-block.tsx.

## module-problem-links.tsx

### `href: string | null;`

The lesson's URL; null while the lesson is locked, which leaves the problems as plain text.

### `flat?: boolean;`

The list stands in for the lesson's own row, so it is not indented under one.

### `isCurrentLesson: boolean;`

True on this lesson's page, where the open problem is highlighted.

### `export function ModuleProblemLinks({ problems, href, onNavigate, flat = false, isCurren...`

The problems inside a coding lesson, as listed in the course outline.

### `const openId = isCurrentLesson ? (problems.find((p) => p.id === requested) ?? problems[...`

The practice page opens the first problem when the URL names none.

### `const row = cn(ROW, flat ? "pl-4" : "pl-11");`

Unindented rows share the lesson rows' left edge; indented ones start where a lesson title does.

## module-progress-rail.tsx

### `export function ModuleProgressRail({ children }: ModuleProgressRailProps) {`

Right rail at xl+ (sticky, beside the article). Below xl it stacks under
the article at the article's width, so its actions (Launch Lab, My notes,
compiler) stay reachable; callers hide xl-only children (TOC, progress)
themselves.

## module-system-design-client.tsx

### `useEffect(() => {`

In-page overlay, not the browser's real Fullscreen API — it fills the
viewport inside the tab (browser chrome, tabs, etc. stay visible), so
Esc has no built-in meaning here; wire it and lock background scroll
ourselves while the overlay is up.

### `return createPortal(`

Portaled to document.body: this page's right rail is `position: sticky`
with no z-index of its own, and a `fixed` overlay nested inside the
article does not reliably paint above a sticky sibling in the same
stacking context — it was bleeding through next to the canvas. A body
portal sidesteps ancestor stacking entirely, same as Radix's own
popper/dialog content.

## module-toc.tsx

### `renderTrailing?: (id: string) => ReactNode;`

Extra content at the end of an entry's row (e.g. a count); the entry's id is passed.

### `function revealInList(li: HTMLElement | null) {`

Keeps the highlighted entry inside the scrolling list (scrolls the list itself, never the page).

### `<a`

Plain anchor, not next/link: this is a same-page fragment
scroll, and next/link's client routing mishandles hash-only
hrefs (it can jump to the wrong heading).

## module-type-icon.tsx

### `hasLab?: boolean;`

The module carries a hands-on lab besides its own content.

### `export function ModuleTypeIcon({ type, hasLab = false, className }: ModuleTypeIconProps) {`

A module's type icon; a reading (or video) with a lab attached shows a page with a terminal prompt, so it is not mistaken for plain reading.

## next-topic-card.tsx

### `export function NextTopicCard({ initialTopic }: NextTopicCardProps) {`

"What to learn next" card. initialTopic is the server-ranked first pick;
"Show another" walks down the ranking by passing the ids already shown, and
starts over once the list runs out.

## practice-case-pills.tsx

### `passed?: boolean[];`

Per-case outcome after a run or submit; omitted before one.

## practice-console.tsx

### `return (`

A submit result includes hidden cases, whose order doesn't line up with the
samples, so its cases are shown without sample input.

## practice-course-menu.tsx

### `export function PracticeCourseMenu(props: PracticeCourseMenuProps) {`

The course outline, in a drawer: the practice page has no sidebar of its own.

## practice-editor-tools.tsx

### `export function PracticeEditorTools({ bookmarked, onFormat, onToggleBookmark, onRetriev...`

The icons above the code: format, bookmark, last submission, reset and full screen.

## practice-editor-window.tsx

### `collapsible: boolean;`

False when the console sits beside the editor: collapsing would leave an unreadable sliver.

### `export function PracticeEditorWindow({ maximized, collapsed, collapsible, onToggleMaxim...`

The icons on the code panel's header: maximize and collapse.

## practice-editor.tsx

### `footer: React.ReactNode;`

The Run and Submit buttons, when the learner keeps them under the editor.

### `windowControls: React.ReactNode;`

Maximize and collapse; absent on small screens, where the panels are stacked.

## practice-layout-menu.tsx

### `const LAYOUTS: readonly { value: PracticeArrangement; label: string; thumbnail: React.R...`

Each thumbnail draws the panels where the layout puts them: description, editor, console.

### `export function PracticeLayoutMenu({ arrangement, descriptionHidden, onArrangement, onT...`

LeetCode's layout picker: a thumbnail per layout, then the panel actions.

## practice-nav-tools.tsx

### `streak: number | null;`

null when the streak could not be loaded.

### `account: React.ReactNode;`

The account menu, supplied by the page.

## practice-nav.tsx

### `menu: React.ReactNode;`

The course outline button, supplied by the page.

### `center: React.ReactNode;`

The Run and Submit buttons, unless the learner keeps them under the editor.

## practice-panel.tsx

### `export function PracticePanel({ header, children }: PracticePanelProps) {`

One rounded card of the workspace, with LeetCode's slim header strip.

## practice-panels.tsx

### `const HANDLE = { horizontal: "w-2 bg-transparent", vertical: "h-2 bg-transparent" };`

Panels sit apart on the page background, so the drag handles stay invisible until hovered.

### `export function PracticePanels({ isDesktop, arrangement, view, side, editor, output }: ...`

Description beside the editor, with the console below it or in a third column; stacked on small screens.

### `const work = arrangement === "leet" ? "horizontal" : "vertical";`

Only the orientation changes between layouts, so the editor stays mounted and keeps its undo history.

## practice-problem-list.tsx

### `export function PracticeProblemList({ problems, index, solvedIds, bookmarkedIds, open, ...`

The "Problem List" drawer that slides in from the left.

## practice-result.tsx

### `verdict: PracticeVerdict | null;`

Set on a submit; a run has no verdict of its own.

### `function runVerdict(result: RunResult): PracticeVerdict {`

A run's verdict, by the rule the server applies to a submit: the first failing case decides.

### `export function PracticeResult({ result, verdict, sampleCases }: PracticeResultProps) {`

Verdict headline, one pill per case, then the picked case's input and output. Opens on the first failure.

## practice-run-buttons.tsx

### `pending: "run" | "submit" | "other" | null;`

What is executing now; "other" is a run started on another problem.

## practice-tabs.tsx

### `export function PracticeTabs<T extends string>({ tabs, value, onChange }: PracticeTabsP...`

Flat panel-header tabs separated by thin dividers.

## practice-timer.tsx

### `const elapsed = useSyncExternalStore(`

Only this component re-renders as the clock ticks.

## practice-workspace.tsx

### `export function PracticeWorkspace({ problems, userId, savedSettings, streak, account, m...`

Full-screen LeetCode-style practice: top bar, description beside the editor, console below it.

## problem-solver.tsx

### `export function ProblemSolver({ title, url }: ProblemSolverProps) {`

LeetCode-style solve pane: language picker + tall editor + Run. Runs go
through the same session-less snippet endpoint as lesson code blocks —
no scoring, just stdout/stderr; the problem statement stays on LeetCode.

## progress-ring.tsx

### `export function ProgressRing({ pct, completed, total }: ProgressRingProps) {`

Donut with the exact percent inside; hover/focus shows modules done. Sits
above the card's full-area link overlay (relative z-raised) so it can be hovered.

## review-form.tsx

### `initialComment?: string;`

The review text saved earlier.

### `courseComplete?: boolean;`

The learner has finished every lesson; shapes the suggested sentences.

### `function pick(n: number) {`

a star choice puts a fitting sentence in the box, unless the learner has written their own

## section-library-menu.tsx

### `export function SectionLibraryMenu({ sectionId }: SectionLibraryMenuProps) {`

"Add from library" trigger next to "Add module" in the course-builder
section menu (app/(app)/courses/[slug]/edit/page.tsx) — opens the picker
dialog, which appends the placed item at the end of the section and
refreshes the page itself.

## unarchive-button.tsx

### `export function UnarchiveButton({ courseId, courseTitle }: UnarchiveButtonProps) {`

Restores an archived enrollment; the row leaves the list when the action revalidates the page.
