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

Loads further pages as the reader scrolls; filters and groups apply to what is loaded.

### `const coursesByQuestion = new Map<string, Map<string, string>>();`

A question can reach the same course through several tests — dedupe to
one (course_id -> course_title) map per question first.
