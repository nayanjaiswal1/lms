# frontend/app/(app)/plan

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## page.tsx

### `function parseAnchor(date?: string): Date {`

Outside the component so the render stays pure (react-hooks/purity).
Parse ?date= as *local* midnight — bare "YYYY-MM-DD" in `new Date()` is UTC
midnight, which lands on the previous local day in negative UTC offsets.
