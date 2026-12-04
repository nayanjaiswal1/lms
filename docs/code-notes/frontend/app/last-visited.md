# frontend/app/last-visited

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## route.ts

### `function resumable(path: string | null | undefined): string | null {`

A remembered "/" (saved before the proxy stopped tracking entry pages) would loop back here via the landing layout.

### `export async function GET(): Promise<never> {`

Landing target for users whose default_landing_page is "last visited".
Cookie first (this browser); the synced DB value covers a fresh device.
