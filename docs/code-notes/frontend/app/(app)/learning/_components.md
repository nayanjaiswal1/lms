# frontend/app/(app)/learning/_components

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## learning-main.tsx

### `export function LearningMain({ children }: { children: React.ReactNode }) {`

The notebook needs room for its sidebar and rail; the other tabs stay narrow.

## view-page.tsx

### `export async function ViewPage({ view, basePath, searchParams }: { view: WeakSpotView; ...`

Shared body of the three /learning tabs; each page only names its view.

## weak-spot-list.tsx

### `export async function WeakSpotList({ view, basePath, offset }: { view: WeakSpotView; ba...`

One tab of the learning page: the user's mistakes grouped by kind, one page at a time.
