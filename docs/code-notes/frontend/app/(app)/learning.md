# frontend/app/(app)/learning

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## layout.tsx

### `export default async function LearningLayout`

One "My learning" area. Tabs: Overview, Questions, Revision, Mistakes, Notebook, Knowledge, JD prep, Highlights. Questions are learning content, not a separate interview bank: each one is a knowledge point. The weekly recap is linked from Overview and gets a tab only when Overview is hidden (no practice.use). Every tab shares one page-container width so switching tabs never shifts the layout. Revision and the recap need the revision permission their pages' APIs check.

### `learningAccess` (lib/server/questions.ts)

knowledge is the same test as requireAccess on the notebook pages: org on and the user not opted out. Questions need only practice.use; the AI buttons also need practice_ai.

## page.tsx

### `export default async function LearningOverviewPage`

Readiness, counts, per-concept mastery and what to practise next, all from /api/learning/questions/overview. Users without practice.use go straight to Mistakes.

## mistakes/page.tsx

### `const VIEWS`

Weak spots, Improving and Mastered used to be three tabs; they are one tab with a view filter. /learning/improving and /learning/resolved redirect here (next.config).

## jd/page.tsx

### `export default async function JDPrepPage`

Opens the latest analysis; the form shows only when there is none. Analyzing needs practice_ai, reading does not.
