# frontend/app/(app)/learning/knowledge

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `const MAX_REVIEW_CAP = 200; // knowledge.maxDailyReviewCap`

knowledge.MaxEdits

### `const editsSchema = z`

knowledge.maxDailyReviewCap

### `export async function editKnowledgePointsAction(edits: PointEdit[]): Promise<{ ok: bool...`

Applies a debounced batch of point edits in one request (one transaction on the server).

### `export async function saveReviewCapAction(cap: number): Promise<{ ok: boolean; error?: ...`

Saves the daily review cap on the account; the other learning preferences stay as they are.

### `const profile = await apiGet<{ learning: Record<string, number> }>("/api/profile/me");`

The backend replaces the whole learning object, so send the current one with the cap changed.

## page.tsx

### `const STATUSES = [`

knowledge.DefaultPrefs

### `export default async function KnowledgePage({ searchParams }: { searchParams: Params }) {`

What the learner knows: mastery per topic, then the points behind it with per-point edits.

## point-list.tsx

### `type Queue = Record<string, PointEdit>;`

Pending edits by "s:<point>" (the last status change) or "l:<point>" (the last rename), so each wins over earlier ones.

### `export function PointList({ points }: { points: KnowledgePoint[] }) {`

The points of one page. A click shows its result at once; edits made within a moment go out as one request.

## review-cap.tsx

### `export function ReviewCap({ saved }: { saved: number }) {`

How many revision questions a day: shows at once, saves as one debounced request.
