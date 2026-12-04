# frontend/components/activity

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## activity-timeline.tsx

### `function groupByDay(entries: ActivityEntry[]): { day: string; entries: ActivityEntry[] ...`

Entries arrive newest-first from the API and grouping-by-day preserves
that order — no re-sort needed here.
