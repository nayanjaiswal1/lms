# frontend/lib/sessions

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## format.ts

### `export function formatSessionRange(`

Session date/time formatting shared by the session list card and detail page.

### `export function formatSessionDateTile(startsAt: string): { month: string; day: string; ...`

Month/day/weekday pieces for the date tile on session cards.

### `export function formatSessionTimeSpan(startsAt: string, endsAt: string): string {`

"10:00 AM – 10:45 AM · 45 min"
