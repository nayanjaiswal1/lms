# frontend/app/(app)/assessments/[id]/edit

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## assessment-breadcrumb.tsx

### `export function AssessmentBreadcrumb({ assessmentId, title }: Props) {`

Renders "Assessments / {title} / {tab}" above the header for the tab
pages this layout owns (questions/groups/settings). results/review are
siblings of edit/, not children — they render their own breadcrumb outside
this layout entirely.

## assign-action.tsx

### `export function AssignAction({ assessmentId }: AssignActionProps) {`

Rendered directly by layout.tsx. Group selection lives in the "selected"
URL param (shared with groups-panel.tsx's checkboxes) rather than local
state, since this button and the checkbox grid are separate components
with no other way to share selection without portaling into the header.

## edit-assessment-settings-form.tsx

### `function toScopeValue(parentType: string): AssessmentParentType {`

The real course/roadmap/group link is course_modules.assessment_id (see the
courseLinkJoin comment in repo_assessment.go) — parent_type/parent_id on the
assessment row are cosmetic and the backend nulls parent_id automatically
for standalone/hiring, so switching scope here is safe for any assessment.

### `const [parentType, setParentType] = useState<AssessmentParentType>(toScopeValue(assessm...`

Same reasoning as the create form: scope isn't part of the shared config
schema, so it stays outside react-hook-form as one plain field.

### `const isEditable = assessment.status === "draft";`

The backend only accepts this PATCH while status = 'draft' (see
repo_assessment.go UpdateAssessment) — changing timing/proctoring on a
test students are actively taking is deliberately blocked. Publish/status
moves live in the Questions tab, not here — this form only edits config.

## header-stats.tsx

### `export function HeaderStats({ questionCount, totalPoints, durationMinutes }: HeaderStat...`

Small stat-tile row for the assessment builder header, replacing the
plain "9 questions · 73 points · 15 min" text line with the same tile
look used for meta stats elsewhere (see proctor-preflight.tsx).

## page.tsx

### `function sharedFilterParams(sp: Awaited<PageProps["searchParams"]>): string {`

Every filter/search param is forwarded straight to the API — the backend
(not this page or the client component) owns filtering, search, and
ordering for both the attached-questions and question-bank queries.

## publish-action.tsx

### `export function PublishAction({ assessmentId, isDraft, attachedCount }: PublishActionPr...`

Rendered directly by layout.tsx (not portaled) so it stays in the
server-rendered header on first paint — no client-only mount guard needed.

## questions-panel.tsx

### `const keepOpen = (e: Event) => e.preventDefault();`

Keeps the menu open across toggles (VS Code settings behavior), same as
components/labs/editor-settings-menu.tsx.

### `const TYPE_FILTER_OPTIONS = [{ label: "All types", value: ALL_FILTER }, ...QUESTION_TYP...`

Type/difficulty options mirror the same server-driven constants used
across the question bank (lib/constants.ts) — they're fixed backend
enums. Tags are free-form per question, so their options come from the
live org tag list (the `tags` prop, fetched server-side) instead.

### `const TYPE_ICONS: Record<Question["type"], LucideIcon> = {`

Same type→icon mapping as components/assessments/section-sidebar.tsx.

### `const DND_TYPE = "application/x-question-id";`

Native HTML5 drag-and-drop payload — plain question id, no library needed
for a same-page two-column transfer.

### `function getPrompt(content: unknown, title: string): string | null {`

Returns null when there's no prompt worth previewing separately from the
title — including when a question was authored with the full question
text as its title, which would otherwise render the same text twice.

### `export function QuestionsPanel({ assessment, attached, bank, tags }: QuestionsPanelProp...`

attached and bank arrive pre-filtered, pre-searched, and pre-ordered by
the API (see page.tsx) — this component never re-filters or re-sorts them
client-side. Every control here just updates the URL; the server round
trip does the actual work.

### `const setQuery = (v: string) => {`

One search box drives both lists — they're disjoint (bank excludes
attached questions), so a term filters "am I already testing this" and
"what else could I add" at once instead of duplicating the input twice.
