# frontend/app/(app)/courses/[slug]/learn/[moduleId]

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## page.tsx

### `function LabProviderWrapper({ children, lab, initialSession }: { children: React.ReactN...`

LessonLabProvider needs a non-null lab, so it can't wrap unconditionally —
the no-lab branch is a Fragment stand-in with the same `{children}` shape
for modules with no attached lab, letting the JSX below wrap once instead of
duplicating the whole article+rail block per branch.

### `export async function generateMetadata({ params }: Props): Promise<Metadata> {`

A public lesson is what search engines index, so it gets its own title and summary; the lookup is the same
cached public-tree fetch the page makes. Signed-in visitors keep the plain title.

### `const [tree, content, translations] = await Promise.all([`

One call resolves slug → tree + enrollment + progress (was catalog list +
enrollments + tree + progress across two serial rounds).

### `if (currentModule.type === "coding" && !isLocked) {`

Coding practice is its own full-screen page: none of the lesson chrome below.

### `const requiredCheckIds = originalNotes && !tree.disable_knowledge_check`

Quiz gating always keys off the ORIGINAL body: the server's answer key
belongs to it, so a translation can't add or drop required checks.

### `const firstRunnableLanguage = notes && !tree.disable_code_run`

First runnable-language snippet in the lesson, if any — surfaced as a
standalone scratch compiler in the right rail (LessonCompilerToggle) so
a reader doesn't have to scroll back to a specific code block to try
the language. Inline per-block runners (LessonCodeRunner) are unaffected.
Suppressed entirely when the course locks code execution — this toggle
opens a live Piston sandbox independent of any lesson code block, so it
has to honor the same course-level kill switch (courses.disable_code_run).

### `const [myCourseFeedback, passedCheckIds, initialNote, initialHighlights, moduleLab] = a...`

One parallel round instead of six serial cross-region hops.

### `const isLabOpen = Boolean(`

True once a lab linked to this notes lesson is actually running — its
terminal then docks to the bottom of the window (see LessonLabWorkspacePane);
the left nav, lesson and right rail stay put.

### `const hasUnstartedLab = Boolean(moduleLab?.lab) && !moduleLab?.initialSession;`

True before the student has ever started a lab attached to this lesson —
the Launch Lab hero (badges, title, button) then renders in the right
rail below instead of inline in the lesson body (see ModuleNotes).

### `const hasInlineLabMarker = Boolean(notes?.segments.some((s) => s.type === "lab-launch"));`

Whether the rail should keep hosting <LessonLabHero> at all — not just
"not started" (hasUnstartedLab) but also mid-provisioning: once the
student clicks Launch Lab the session isn't running yet (isLabOpen is
still false, since isLabSessionActive excludes "provisioning"), so the
layout hasn't switched to the wide no-rail treatment yet either. Gating
this on hasUnstartedLab alone made the rail's End Lab / provisioning
status disappear the instant the student clicked Launch Lab, with
nothing replacing it until isLabOpen flips true — this keeps
LessonLabHero mounted through that gap so its own provisioning-card
branch has somewhere to render. Once running/paused, isLabOpen goes
true and the hero leaves the rail, so it never doubles up with the
End Lab in the docked console's header.
An authored [[lab]] marker puts the hero in the lesson body instead.

### `const lessonSegments: Segment[] = notes`

A lab attached to a lesson that places no markers of its own still gets
its launch card and per-task progress on this page, after the body.

### `const isWideLayout = currentModule.type === "lab";`

system_design uses the default layout: its view is a compact guidance card like any other module, and the
whiteboard opens in its own fixed-position overlay that already escapes
this page's layout — so it gets the same right rail (progress bar,
badges) and bottom nav footer (Mark as Complete, next module) as every
other module type.

### `{hasUnstartedLab && moduleLab?.lab && (`

Lab type moved here from <LessonLabHero>'s own badge row — that row
was cramming 4 badges into the w-80 rail card and wrapping.
Duration stays out of here deliberately: this row already has the
lesson's own estimated_minutes clock badge, and the lab's
max_duration is a different number that happens to coincide with
it in most fixtures — two identical clock badges side by side
reads as a duplicate, not two facts. Duration, task count, and
points all stay on the lab card itself.

### `<CourseSidebarRail`

Collapsed while a lab runs, expanded again when it ends: the key remounts the rail on each change.

### `<div className="mx-auto flex max-w-7xl flex-col gap-8 py-6 lg:py-8 xl:flex-row xl:items...`

No gap-* / justify-* on this row: article's own mx-auto (below)
splits 100% of the row's leftover width evenly as its left/right
margins, so article ends up centered between the nav edge and
the rail, with the rail flush to the row's right edge (mirrors
the nav sidebar pinned to the left — no dead strip past the
rail). A gap-* here would sit on top of that auto-margin split
rather than replace it, making the article-to-rail side bigger
than the nav-to-article side by the gap amount — exactly the
lopsided spacing this replaced. No effect on the isWideLayout
case (article alone, no max-w cap, already fills the row).
Below xl the row stacks (flex-col) so the rail's tools — Launch
Lab, My notes, compiler — sit under the article instead of
vanishing with the side column.
No px-* here (unlike .page-container elsewhere): this column
already sits inside <main class="app-content">'s own edge
padding, so adding a second edge gutter here would just push the
rail further from the page edge for no reason.

### `{firstRunnableLanguage && <LessonCompilerToggle language={firstRunnableLanguage} />}`

Mark as Complete sits beside My notes below; Delete lesson / Report live in
<LessonMoreMenu> next to the title above.

### `{showLabInRail && <LessonLabHero pageTitle={currentModule.title} />}`

Launch Lab card (and its provisioning/End Lab states) for a
lesson's attached lab — lives here instead of inline in the
lesson body (see ModuleNotes) so it doesn't interrupt the
reading flow. showLabInRail (not hasUnstartedLab) keeps it
mounted through the provisioning gap — see that variable's
comment above.
