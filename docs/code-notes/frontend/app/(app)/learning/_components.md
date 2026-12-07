# frontend/app/(app)/learning/_components

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## learning-main.tsx

### `export function LearningMain({ children }: { children: React.ReactNode }) {`

Overview, Questions, JD prep and the notebook need room for sidebars and rails; the other tabs stay narrow.

## weak-spot-list.tsx

### `export async function WeakSpotList({ view, basePath, offset }: { view: WeakSpotView; ba...`

The Mistakes tab body: the user's mistakes grouped by kind, one page at a time. basePath may already carry ?view=.
