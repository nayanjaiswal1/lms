# frontend/app/(app)/question-bank

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `prompt: string;`

MCQ

### `languages?: string[];`

Coding

### `export async function createQuestionAction(input: CreateQuestionInput): Promise<FormSta...`

createQuestionAction builds the typed content payload and posts a new question.

## create-question-form.tsx

### `const NO_CATEGORY = "none";`

Sentinel for "no category" — Radix Select items can't carry an empty string value.

### `function CategoryField({ form, categories }: { form: FormType; categories: Category[] }) {`

CategoryField lets an author group this question under a folder-style
category, with an inline "New category" affordance so grouping never
requires leaving the form. New categories appear because createCategoryAction's revalidatePath
re-renders the server-rendered category list this form is passed.

## question-bank-panel.tsx

### `export function QuestionBankPanel({ categories }: QuestionBankPanelProps) {`

QuestionBankPanel is the client island that toggles and hosts the create form,
refreshing the server-rendered list on success.

## question-list.tsx

### `export function QuestionList({ page, loadMore, ...props }: Omit<Props, "questions"> & {...`

Loads further pages as the reader scrolls. The type filter is a server filter (`?type=` is passed to `GET /api/questions`, `shallow: false`), so the count line ("Showing N of total") and every page match it; grouping applies to what is loaded. Default grouping is by course: course-quiz questions carry no category (the content generator assigns none), so category grouping put them all in "Uncategorized".

### `function questionTitle(q: Question): string {`

Course-quiz titles are the first 80 characters of the Markdown prompt (generator `questionTitle`), so the table shows them through `plainSummary` and falls back to the raw title when that leaves nothing (a heading-only prompt). Tags show the first three plus a `+N` count; generated questions inherit every course tag, which `skillgap` matches on, so they are not trimmed at the source.

### `const coursesByQuestion = new Map<string, Map<string, string>>();`

A question can reach the same course through several tests — dedupe to
one (course_id -> course_title) map per question first.
