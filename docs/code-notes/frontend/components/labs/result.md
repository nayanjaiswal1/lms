# frontend/components/labs/result

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## display-title.ts

### `export function displayLabTitle(title: string): string {`

Catalog titles carry a "Lab:" prefix that is noise on a page already about a lab.

## format-duration.ts

### `export function formatDuration(startedAt: string, completedAt: string): string {`

"1h 2m 3s" / "2m 3s" / "3s" between two ISO timestamps.

## result-activity.tsx

### `export function ResultActivity({ summary }: ResultActivityProps) {`

What was recorded about a mission attempt — the same numbers the org sees.

## result-checks.tsx

### `export function ResultChecks({ tasks, completions }: ResultChecksProps) {`

One flat list: status icon, name, points, attempts.

## result-header.tsx

### `const VERDICTS: Partial<Record<LabType, { pass: string; fail: string }>> = {`

Verdict wording per lab kind; kinds without an entry use the generic pair.

### `export function ResultHeader({`

Score ring, one-sentence verdict and the session facts.

## result-missed-points.tsx

### `export function ResultMissedPoints({ tasks, completions }: ResultMissedPointsProps) {`

Checks that did not pass (optional ones included), with what each one asks for.

## result-next.tsx

### `export function ResultNext({ labId, origin }: ResultNextProps) {`

Where to go from here: back to where the lab was opened from, or another attempt.

## score-ring.tsx

### `export function ScoreRing({ score, maxScore }: ScoreRingProps) {`

Circular score meter; the number in the middle carries the meaning, the arc is a visual echo.
