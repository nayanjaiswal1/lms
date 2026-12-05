# frontend/components/review

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## dashboard-review-widget.tsx

### `export function DashboardReviewWidget({ dueCount, problems, strugglingCount }: Dashboar...`

Launcher only: the one revision player lives at /review.

## problems-due.tsx

### `export function ProblemsDue({ revisions }: { revisions: RevisionDue[] }) {`

Solved path problems whose spaced revision is due today, grouped by path.

## review-session.tsx

### `let mcqChoice: boolean | null = null;`

The multiple-choice preference, read from storage. The in-memory value keeps the switch
working when storage is blocked.

### `}`

preference just won't persist

### `async function save(rating: SrsRating, attempt?: ReviewAttempt) {`

Saves the review; returns false (after a toast) when it could not be saved.

### `interface RatingButtonProps {`

─── Sub-components ────────────────────────────────────────────────────────────

## duplicate-inbox.tsx

### `const [resolved, setResolved] = useState(0);`

Resolved pairs leave the server's pending list, so the next page starts that many rows earlier.
