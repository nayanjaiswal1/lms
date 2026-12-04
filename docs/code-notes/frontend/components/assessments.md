# frontend/components/assessments

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## assessment-form-fields.tsx

### `export function ToggleRow({`

Shared visual pieces for the assessment config form — used by both the
create form and the edit-settings form so the two never drift apart.

## camera-pip.tsx

### `export function CameraPip({ stream, phoneConnected }: CameraPipProps) {`

Rendered inline as a section of the question palette sidebar (not fixed/
floating) so it never overlaps the Next/Submit controls or question content.

## camera-video.tsx

### `export function CameraVideo({ stream, ...props }: CameraVideoProps) {`

Attaches a MediaStream to a video element imperatively — srcObject cannot be
set as a JSX prop so we use a ref + effect instead.

## coding-console.tsx

### `export function CodingConsole({ sampleCases, tab, running, result, error, onTabChange }...`

Result cases come back in the same order the (non-hidden) sample cases were
sent to the executor, so zipping by index against `sampleCases` is safe —
both are derived from the same server-side test-case list filtered to
non-hidden entries in the same relative order.

## coding-question.tsx

### `export function CodingQuestion({`

CodingQuestion uses a LeetCode-style split panel, draggable via the same
react-resizable-panels wrapper the labs feature already uses (see
lab-container-workspace.tsx / sandbox-workspace.tsx): an outer horizontal
group divides problem prompt from editor+console, an inner vertical group
divides the editor from the console. The left panel shows the problem
description, constraints, and sample cases; the right panel is a dark
monospace editor with line numbers, Tab-key indent, language tab selection,
a Run button, and a console (Testcase/Result tabs) below the editor. Run only
ever executes against non-hidden sample cases via runCodeAction — it never
affects grading, which happens exclusively at final Submit.
The editor uses a CSS module for the dark theme because Tailwind cannot express
hardcoded hex values in JSX class names (ESLint rule).

### `const handleScroll = (e: React.UIEvent<HTMLTextAreaElement>) => {`

Sync line-number gutter scroll with the editor scroll

### `const handleKeyDown = (e: React.KeyboardEvent<HTMLTextAreaElement>) => {`

Tab key → insert 2 spaces instead of moving focus

### `React.useEffect(() => {`

Restore cursor position after the controlled value update following Tab press

## evaluation-card.tsx

### `export function EvaluationCard({ evaluation }: EvaluationCardProps) {`

EvaluationCard renders the AI evaluation for a completed subjective attempt.
It shows the overall readiness score, 7-dimension breakdown, and per-question
qualitative feedback. This is a Server Component — no interactivity needed.

## experience-report-prompt.tsx

### `export function ExperienceReportPrompt({ attemptId, alreadyResponded, onDone }: Experie...`

Separate from the star-rating FeedbackPrompt (components/feedback) — this
asks "did anything go wrong" right after the attempt, not "how would you
rate this". subject_id is the attempt ID, not the assessment ID, so an
issue is tied to the specific run the learner just finished.

## format-countdown.ts

### `export function formatCountdown(total: number): string {`

Remaining test time as m:ss, or h:mm:ss once an hour or more is left.

## hire-test-flow.tsx

### `interface Props {`

─── Types ────────────────────────────────────────────────────────────────────

### `const LandingSchema = z.object({`

─── Landing form ─────────────────────────────────────────────────────────────

### `function TestRunner({`

─── Test runner ──────────────────────────────────────────────────────────────

### `const [answers, setAnswers] = React.useState<Record<string, string[]>>({});`

answers: {assessment_question_id: selected_option_ids[]}

### `function ResultView({ name, result }: { name: string; result: PublicSubmitResult }) {`

─── Result view ──────────────────────────────────────────────────────────────

### `export function HireTestFlow({ code, testInfo }: Props) {`

─── Root flow orchestrator ───────────────────────────────────────────────────

## question-palette.tsx

### `export function QuestionPalette({`

Right-side question number grid (desktop only). Collapsible to a slim
glimpse rail — with the new left section nav also taking width, both
panels should be optional rather than always eating into the question
column.

### `{(proctoring.require_camera || proctoring.allow_secondary_camera) && (`

Cameras — inline in the sidebar so it never overlaps the
question content or the Next/Submit controls below

## section-sidebar.tsx

### `const SECTION_ICONS: Record<StudentQuestion["type"], LucideIcon> = {`

Icon per question type for the collapsed glimpse rail — tied to the closed
StudentQuestion union, not a server-configurable option list.

### `export function SectionSidebar({ sections, currentType, onJump }: SectionSidebarProps) {`

Desktop-only left nav for jumping between question-type sections (MCQ,
Coding, Subjective). Hidden on mobile per the sidebar rule — a mobile
equivalent lives in <SectionTabs>. Collapsible to a slim icon-only glimpse
rail so it doesn't compete with the right question palette for width.

## section-tabs.tsx

### `export function SectionTabs({ sections, currentType, onJump }: SectionTabsProps) {`

Mobile/tablet equivalent of <SectionSidebar> — a horizontal scrollable tab
row instead of a squished sidebar (never collapse a sidebar on mobile).

## test-runner.tsx

### `function proctorDurationSeconds(expiresAt: string | null, fallbackMinutes: number): num...`

Proctor window duration: seconds left to expires_at (min 1), else the
attempt's minutes. Stands at module scope so the impure Date.now()/new
Date() calls never run in render (React Compiler purity rule).

### `export function TestRunner({ payload }: TestRunnerProps) {`

All UI state lives in two useState calls; answer/nav/timing state in hooks.

### `const orderedQuestions = React.useMemo(() => {`

Group questions by type (MCQ / Coding / Subjective) so the take page can
present them as jumpable sections, like a leetcode-style test runner.
Stable grouping by type, preserving each type's original position order —
no backend change needed since `type` already exists per question.

### `const markSupersededIfNeeded = React.useCallback((error: string | undefined) => {`

Every mutating action can come back superseded (another device/tab opened
this same attempt). Once that happens, lock the UI — nothing further
should be written from this window — and never let it be dismissed.

### `const flush = React.useCallback(`

goto() fires and forgets this; a failed save stays in answerSync and is retried before submit.

### `if (current) {`

Flush the currently-displayed answer first — without this, an answer
entered on the last question and submitted without navigating away
was never persisted to the server before grading.

### `if (unsaved > 0 && !automatic) {`

Time-up and policy submits cannot wait: the server closes the attempt either way.

### `const isCoding = !isMCQQuestion(current) && !isSubjectiveQuestion(current);`

Coding questions get a full-bleed, non-scrolling column so the resizable
panels (see CodingQuestion) can claim the entire available viewport height
instead of being boxed into page-container's centered max-w-7xl column —
that centering makes sense for a reading-width MCQ/subjective card, but
for a LeetCode-style editor it just wastes width and forces a small fixed
panel height inside an outer page scroll.

### `{confirming === "superseded" && (`

Superseded-session lock — another device/tab opened this attempt.
Covers everything, including the exit/submit dialogs, and is never
dismissible: this window can no longer write to the attempt.

### `{confirming === "rules" && (`

Proctoring rules overlay — opened from the help icon in the banner

### `{confirming === "submit" && (`

Submit confirmation overlay — covers question area + palette

### `<div className={cn("flex-1", isCoding ? "flex flex-col overflow-hidden" : "overflow-y-a...`

Scrollable question content — coding gets a full-bleed, non-scrolling
column (its resizable panels scroll internally); MCQ/subjective keep
the centered, page-scrolling reading column.

### `"page-container py-6"`

This is the fixed full-screen exam takeover, not a page rendered
inside .app-shell/.app-content, so there is no ambient page padding
to double up on.

### `<div className={cn("flex select-none flex-col gap-2", isCoding ? "mb-3 shrink-0" : "mb-...`

Question meta — select-none prevents students from copy-pasting
the question title and type labels out of the test.

### `<div className="shrink-0 border-t border-border bg-background/95 px-4 py-3 backdrop-blu...`

Zone 3: Previous/Next navigation — Submit lives in the top banner now,
so this line is just prev/next (no position count, per design).

### `{proctoring.require_fullscreen && proctor.isFullscreenViolation && (`

Fullscreen-exit overlay — fully opaque so questions are never visible
while the student is outside fullscreen. Content and timer behaviour
vary by the assessment's configured fullscreen_exit_action.

### `{proctoring.block_devtools && proctor.devToolsOpen && (`

DevTools blocking overlay — fully opaque so question content cannot
be read in the Elements panel. Appears on top of the pause overlay
(later in DOM) so both violations are handled simultaneously.

## transcript-input.tsx

### `interface TranscriptUIState {`

All mutable UI state in one object so the component stays within the 2-useState
rule. Speech support is not part of that object: it is read through
useSyncExternalStore instead, so it is SSR-safe (server snapshot false) and
only turns true after hydration — the mic button never mismatches.

### `export function TranscriptInput({ prompt, value, onChange, onSave }: TranscriptInputPro...`

TranscriptInput is the answer area for subjective questions. The prompt is
rendered prominently above the textarea. The caller owns the value and the
autosave side-effect; debouncing and mic state live inside the hook.

### `<div className="card-base p-4">`

Question prompt — styled as a callout so it reads as a question, not a label

### `<div className="flex flex-col rounded-lg border border-border bg-muted/40">`

Answer panel — textarea + footer live in one bordered surface

### `{hasSpeech && (`

Mic button — only mounted after hydration confirms browser support
