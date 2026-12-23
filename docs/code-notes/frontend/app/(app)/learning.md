# frontend/app/(app)/learning

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## layout.tsx

### `export default async function LearningLayout`

One "My learning" area with three tabs: Overview, Revision, Notebook. Questions and the Notebook are one tab backed by one list (/api/learning/questions lists every knowledge point, with its question text when it has one). JD prep, a question's page and Highlights light up Notebook; Mistakes and the weekly recap are cards on Overview and light it up. Mistakes and Highlights need practice.use too, so users without it get only the Weekly recap tab (when they hold content.srs), never a tab whose page would send them to /unavailable. RouteTabs `also` lists the extra prefixes that mark a tab active. /learning/questions and /learning/knowledge redirect to /learning/subjects (next.config). Questions are learning content, not a separate interview bank: each one is a knowledge point. The weekly recap is linked from Overview and gets a tab only when Overview is hidden (no practice.use). Every tab shares one page-container width so switching tabs never shifts the layout. Revision and the recap need the revision permission their pages' APIs check.

### `learningAccess` (lib/server/questions.ts)

knowledge is the same test as requireAccess on the notebook pages: org on and the user not opted out. Questions need only practice.use; the AI buttons also need practice_ai. revise is content.srs (Start revision, Weekly recap).

### `learningHome` (lib/server/questions.ts)

Where /learning and /learning/revision land: the notebook with practice.use, else the Weekly recap with content.srs, else /unavailable. /learning/revision needs content.srs and appends `?open=revision` so ReopenModal opens the modal over that page (QA #794: it used to land on the notebook, which needs practice.use).

## page.tsx

### `export default async function LearningOverviewPage`

Readiness, counts, per-concept mastery and what to practise next, all from /api/learning/questions/overview. Redirects to learningHome().

## mistakes/page.tsx

### `const VIEWS`

Weak spots, Improving and Mastered used to be three tabs; they are one tab with a view filter. /learning/improving and /learning/resolved redirect here (next.config).

## jd/page.tsx

### `export default async function JDPrepPage`

Opens the latest analysis; the form shows only when there is none. Analyzing needs practice_ai, reading does not. Without practice_ai the empty state uses the same notice as /unavailable (names AI Interview Prep and who turns it on), not a fixed "ask your admin".
