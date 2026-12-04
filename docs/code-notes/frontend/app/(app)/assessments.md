# frontend/app/(app)/assessments

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `export async function publishAssessmentAction(assessmentId: string): Promise<ActionResu...`

Publishing is the "published" status transition (may land on scheduled).

## assessment-card-menu.tsx

### `export function AssessmentCardMenu({ assessment, groups }: AssessmentCardMenuProps) {`

Row-level actions for the assessment list. "Edit settings" jumps
straight to the config editor (not the question builder, which stays a
click on the card title); status moves and group assignment happen inline.

## assessment-list.tsx

### `export function AssessmentList({ page, loadMore, ...props }: Omit<Props, "assessments">...`

Loads further pages as the reader scrolls; filters and groups apply to what is loaded.

## create-assessment-form.tsx

### `const [parentType, setParentType] = useState<AssessmentParentType>(ASSESSMENT_PARENT_TY...`

Scope isn't part of the shared config schema (the edit form never exposes
it — parent_type is immutable after creation), so it stays outside
react-hook-form as one plain field, same as the other two-option radios.

## page.tsx

### `const [assessments, org, groups] = await Promise.all([`

Analytics need view_results; the group list needs view_results or manage_batches. Authors without them still get the list.
