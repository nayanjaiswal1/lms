# frontend/app/(app)/dashboard/_components/learner

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## focus-note.tsx

### `nearest: LoadItem;`

The in-progress item nearest to done.

### `export function FocusNote({ count, nearest }: FocusNoteProps) {`

Gentle "you're juggling a lot" note above Continue learning; "Don't remind me" is saved on the account.

## learner-assignments.tsx

### `export async function LearnerAssignments() {`

What the org has assigned and the learner has not finished, soonest due first. Renders nothing when empty.

## learner-continue.tsx

### `export async function LearnerContinue({ coursesOnly }: { coursesOnly: boolean }) {`

Everything in progress in one list: courses (most recent first), then roadmaps and practice lists.

## learner-data.ts

### `const TRACK_ROWS_PER_KIND = 3;`

Request-scoped loaders shared by every learner-dashboard section, so "Up next" and the
sections below it read one fetch per resource.

### `const REVISION_SCAN_LIMIT = 8;`

ponytail: revisions are counted over at most this many tracked paths (one items fetch each);
add a backend due-revisions count when learners routinely track more.

### `next: string | null;`

What to do next, so the learner can jump straight in.

### `href: string;`

Page for the whole track.

### `continueHref: string;`

The next step itself; falls back to the track page.

### `function lastActivity(e: Enrollment): number {`

progress.last_activity_at is the last time the student touched the course; enrolled_at is the
fallback for a course with no progress rows yet.

### `export const loadEnrollments = cache(async (): Promise<Enrollment[]> => {`

Most recently touched first.

### `export const loadLearningLoad = cache(async (): Promise<LearningLoad> => {`

In-progress load for the too-many-at-once note; same rules as the enroll-time check.

### `export const loadToday = cache(async (): Promise<string> => {`

Today as YYYY-MM-DD in the learner's saved timezone (the zone /api/activity buckets days in).

### `export const loadDueCards = cache(async () => getDueCards().catch(() => null));`

null when the review feature isn't available to this learner (getDueCards throws).

### `export const loadTracks = cache(async () => {`

null when paths are off for this learner.

### `async function upcomingEvents(): Promise<CalendarEvent[]> {`

Real calendar events only; listEventsAction also returns assessment windows as virtual
entries, which upcomingAssessments already covers.

### `export const loadUpcoming = cache(async (): Promise<UpcomingItem[]> => {`

Assessments and calendar events merged into one date-sorted timeline.

## learner-reviews.tsx

### `export async function LearnerReviews() {`

One launcher into /review: flashcards due plus solved problems whose spaced revision is due today.

## learner-up-next.tsx

### `export async function LearnerUpNext({ coursesOnly }: { coursesOnly: boolean }) {`

The page's one loud element: the single next thing to do (deadlines first), two queued after
it, and the week so far.
