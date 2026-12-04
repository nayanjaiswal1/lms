# frontend/components/learning/timeline

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## event-status.tsx

### `at: string;`

Start of this occurrence (RFC 3339); picks the occurrence of a recurring series.

### `export function EventStatus({ id, at, kind, status: initial }: EventStatusProps) {`

Picks the outcome of one event: shown at once, sent in one debounced request, rolled back on failure.

### `const held = { id, status: initial };`

The server's id (a detached occurrence gets a new one) and the last status it confirmed.

## timeline-strip.tsx

### `function dateFormat(timeZone: string | null | undefined) {`

Formats in the learner's saved timezone, so server and browser agree; a bad zone falls back to the default.

### `export async function TimelineStrip() {`

Interviews, deadlines and study blocks from the last week and the next two, with the outcome of each.
