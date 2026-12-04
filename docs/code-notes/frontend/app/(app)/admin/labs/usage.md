# frontend/app/(app)/admin/labs/usage

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## lab-usage-view.tsx

### `function formatHoursMinutes(totalSeconds: number): string {`

Compute cost is billed in seconds (lab_usage_events.quantity), but nobody
reading this page thinks in seconds — h/m matches how the rest of the app
already shows lab duration (e.g. the in-session timer).
