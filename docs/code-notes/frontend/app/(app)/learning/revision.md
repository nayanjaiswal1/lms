# frontend/app/(app)/learning/revision

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `export async function submitReviewAction(`

submitReviewAction records a card review with a quality rating.
quality: 0=Again, 1=Hard, 2=Good, 3=Easy. attempt is the option picked / text typed, when there was one.

## page.tsx

### `getDueCards().catch(() => ({ cards: [] as SRSCard[] })),`

Render the empty state on error; the session can only show fetched cards.

## review-cap.tsx

### `export function ReviewCap({ saved }: { saved: number }) {`

The daily review limit Claude plans for: shows at once, saves as one debounced request. Lives on Revision since the Knowledge page went away.

## actions.ts

### `export async function saveReviewCapAction`

The backend replaces the whole learning object, so send the current one with the cap changed.
