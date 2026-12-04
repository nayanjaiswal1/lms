# frontend/app/platform/highlights/by-source

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## page.tsx

### `function groupBySource(entries: Awaited<ReturnType<typeof getHighlightAnalytics>>): Sou...`

entries arrive pre-sorted by serve_count DESC (backend `ORDER BY serve_count DESC`),
so the first entry seen per group during this scan is that group's most-served one.
