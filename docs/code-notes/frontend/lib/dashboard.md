# frontend/lib/dashboard

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## learner-next.ts

### `import ROUTES from "@/lib/routes";`

Pure rules behind the learner dashboard's "Up next" card and week strip, kept free of
fetching so the ordering can be tested. Dates are epoch ms; days are YYYY-MM-DD in the
learner's own timezone (what /api/activity returns).

### `const URGENT_DEADLINE_MS = 48 * HOUR_MS;`

A deadline this close outranks everything else.

### `const SOON_EVENT_MS = 3 * HOUR_MS;`

A calendar event this close is the next thing to do.

### `why: string;`

Why this is next, e.g. "Due tomorrow" or "Module 4 of 9".

### `assessments: { id: string; title: string; endsAt: number | null; href: string }[];`

Only assessments the learner can still open (href resolved by the caller).

### `courses: { slug: string; title: string; completed: number; total: number; href: string ...`

Most recently touched first.

### `export function rankNextSteps(input: NextStepInput): NextStep[] {`

Order: hard deadlines, events about to start, reviews due, then work in progress
(courses, paths), then assessments with no near deadline.

### `streak: number;`

Consecutive active days ending today, or yesterday while today is still open.

### `export function weekActivity(activeDays: ReadonlySet<string>, today: string): WeekActiv...`

The last 7 days ending `today`, plus the live streak. `activeDays` holds YYYY-MM-DD strings.
