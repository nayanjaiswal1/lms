# frontend/components/activity

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## activity-row.tsx

### `const UNKNOWN_KIND = { icon: History, label: "Activity" };`

The backend can add activity kinds before the frontend knows them (the `annotation:*` kinds did). An unknown kind
renders as a plain "Activity" row instead of crashing the timeline.

## activity-timeline.tsx

### `function groupByDay(entries: ActivityEntry[]): { day: string; entries: ActivityEntry[] ...`

Entries arrive newest-first from the API and grouping-by-day preserves
that order — no re-sort needed here.

### `function knownZone(timeZone: string | null): string | undefined {`

Times and day headings use the profile's time zone (QA #592); an empty or unknown zone falls back to the browser's.
