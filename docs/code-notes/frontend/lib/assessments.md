# frontend/lib/assessments

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `export async function submitExperienceReportAction(input: {`

The post-attempt "did anything go wrong?" report (feedback kind experience).

## answer-sync.ts

### `export type SendAnswer<V> = (questionId: string, value: V) => Promise<{ ok: boolean; er...`

Sends one answer; resolves with whether the server saved it.

### `export class AnswerSync<V> {`

Tracks which answers the server has not confirmed, so a failed save is retried instead of being graded as
blank. Only the latest value of a question counts: a late result for an older one is ignored.

### `async settle(): Promise<number> {`

Waits for saves on their way, retries the failed ones once, and returns how many are still unsaved.

## card-fields-settings.ts

### `export type CardFieldKey = "type" | "difficulty" | "points" | "tags" | "prompt";`

Which metadata fields show on each question card in the assessment builder
(questions-panel.tsx) — a per-admin display preference, so it persists in
localStorage rather than the URL or the backend. Same module-level store
shape as lib/labs/editor-settings.ts / lib/assessments/header-stats-settings.ts.

### `}`

Storage full/blocked — setting still applies for this session.

## config-schema.ts

### `import { z } from "zod";`

Shared zod schema + option lists for the assessment config form — used by
both the create form and the edit-settings form so the two never drift.

### `export const ASSESSMENT_SCOPE_OPTIONS = [`

Only the two parent types a user picks directly when creating a test from
this generic form. course/module/roadmap/group (see ValidParentTypes on the
backend) are set programmatically by their own builders — never chosen here.

### `export function modeFromProctoring(p: ProctoringConfig): "practice" | "proctored" {`

A record with any proctoring flag on is treated as "proctored" mode for the
initial radio selection — the persisted data has no separate mode field.

## server.ts

### `export async function getMyAssessments(): Promise<AssignedAssessment[]> {`

─── Student reads ───────────────────────────────────────────────────────────

### `export async function getAssessments(query = ""): Promise<Assessment[]> {`

─── Staff reads ─────────────────────────────────────────────────────────────

### `export async function startAttempt(assessmentId: string): Promise<AttemptPayload> {`

startAttempt is a POST but is invoked from a server component on the take page
to obtain the question set, so it lives with the server reads.

### `export async function getEvaluation(attemptId: string): Promise<FullEvaluation> {`

─── Interview evaluation ─────────────────────────────────────────────────────

### `export async function getGradingQueue(limit: number): Promise<GradingQueue> {`

getGradingQueue lists submitted attempts with answers awaiting manual grading
(requires assessments.view_results; callers gate before calling).

## types.ts

### `import type { AwardResult } from "@/lib/server/rewards";`

Shared types for the Assessment & Evaluation domain.
These mirror the Go backend response shapes. They are the single source of
truth for assessment data on the frontend.

### `course_id: string | null;`

Resolved from the course module that actually embeds this assessment
(course_modules.assessment_id) — null when it isn't used in any course.

### `export interface QuestionUsage {`

One (question, assessment) pin — a question can be pinned into several
tests, so a question's usage is a list, not a single value.

### `interface CaseResult {`

─── Code execution (Run against sample cases) ────────────────────────────────

### `export const QUESTION_TYPE_LABELS: Record<StudentQuestion["type"], string> = {`

Display labels for the take-page section navigator, which groups
questions by type (see TestRunner). Keyed off the closed StudentQuestion
union, not a server-configurable option list.

### `export const SESSION_SUPERSEDED_MESSAGE =`

Exact text the backend sends when a device's session_token no longer
matches the attempt's active one (see backend ErrSessionSuperseded). Every
mutating action can return this — callers should show a blocking "moved to
another device" state instead of a normal error toast. Lives here (not in
the "use server" actions file) because Next.js only allows async function
exports from server-action modules.

### `export interface EvaluationRow {`

─── Evaluation types ─────────────────────────────────────────────────────────

### `export interface SkillTrend {`

─── Progress & skills ────────────────────────────────────────────────────────

### `export interface ReviewQueueItem {`

─── Review queue (staff) ─────────────────────────────────────────────────────

### `interface GradingQueueItem {`

GradingQueueItem mirrors GET /api/assessments/grading-queue items (oldest first).

## use-answers.ts

### `export function useAnswers(questions: StudentQuestion[]) {`

useAnswers holds all in-attempt answer state and navigation in a reducer, so
the runner component stays within the project's 2-useState limit.

## use-camera-setup.ts

### `const streamRef = React.useRef<MediaStream | null>(null);`

Stable ref so the unmount cleanup always stops the latest stream

### `React.useEffect(() => {`

Check permission state on mount so "Blocked" is shown immediately without
requiring the user to click the button first. Skipped when camera is not required.

### `void navigator.mediaDevices`

Permissions already granted — get the stream without user needing to click

## use-devtools-detector.ts

### `export function useDevToolsDetector(enabled: boolean): boolean {`

Detects open DevTools via the window outer-vs-inner size differential.
DevTools docked to bottom/top adds to outerHeight; docked left/right adds to
outerWidth. The 160px threshold safely clears normal browser chrome (tab bar
+ address bar + bookmarks bar ≈ 80–120px on most setups) while catching any
meaningfully-sized DevTools panel.
This technique does NOT detect undocked (floating) DevTools. Keyboard shortcut
blocking in use-proctor handles F12 / Ctrl+Shift+I / etc. The two together
cover the most common paths: keyboard-triggered and menu-triggered.
Justified useEffect: setInterval polling and resize event listeners have no
server-component or hook-library equivalent.

## use-proctor.ts

### `isFullscreenViolation: boolean;`

True whenever the student is outside fullscreen while require_fullscreen is on.
 Drives the blocking overlay regardless of which exit action is configured.

### `function isDevtoolsCombo(e: KeyboardEvent): boolean {`

Keys that commonly open developer tools; blocked when block_devtools is on.

### `export function useProctor(options: ProctorOptions): ProctorState {`

useProctor wires the full anti-cheat engine for an in-progress attempt:
fullscreen enforcement, tab/focus tracking, copy/paste/right-click/devtools
blocking, a heartbeat, and a countdown. Every signal is forwarded to onEvent
(which persists it server-side, where the authoritative auto-submit lives).
This hook is the one justified place that uses useEffect: attaching native
window/document listeners and running interval timers has no server-component
or hook-library equivalent.

### `const pausedRef = React.useRef(false);`

pausedRef lets the setInterval callback read the latest pause state without
causing the effect to re-subscribe every time the pause state changes.

### `const onEventRef = React.useRef(onEvent);`

Stable refs so the effect can read latest callbacks without re-subscribing.

### `const mountedRef = React.useRef(true);`

Guard against calling setState or invoking callbacks after unmount. The
effect's cleanup sets this to false; every async path checks it first.

### `} else if (fs) {`

"continue": isFullscreenViolation=true blocks the overlay; timer keeps running

### `const devToolsOpen = useDevToolsDetector(enabled && config.block_devtools);`

Size-based DevTools detection — complements keyboard shortcut blocking above.
Fires an event on the first detection (false → true transition) so the server
can record it; does not re-fire while DevTools stays open.
