# frontend/app/(app)/admin/labs/usage

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## lab-usage-view.tsx

### `function formatMinutes(totalMinutes: number): string {`

Compute cost is billed in seconds (lab_usage_events.quantity), but nobody
reading this page thinks in seconds — h/m matches how the rest of the app
already shows lab duration (e.g. the in-session timer).

### `const labMinutes = minutesMatchingTotal(`

The "By lab" rows are rounded with largest remainder (`lib/labs/usage-format.ts`) so they add up to the
rounded "Total compute" tile; rounding each row on its own made 51 min total vs 49 in rows (QA #794).
The backend `by_lab` query left-joins sessions, so usage whose session was purged
(`lab_usage_events.session_id` is `ON DELETE SET NULL`) shows as a "Deleted sessions" row per image
instead of silently dropping out of the rows while staying in the total.
