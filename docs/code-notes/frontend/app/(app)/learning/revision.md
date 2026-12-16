# frontend/app/(app)/learning/revision

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `export async function submitReviewAction(`

submitReviewAction records a card review with a quality rating.
quality: 0=Again, 1=Hard, 2=Good, 3=Easy. attempt is the option picked / text typed, when there was one.

## revision-content.tsx

### `getDueCards().catch(() => ({ cards: [] as SRSCard[] })),`

Render the empty state on error; the session can only show fetched cards.

## review-cap.tsx

### `export function ReviewCap({ saved }: { saved: number }) {`

The daily review limit Claude plans for: shows at once, saves as one debounced request. Lives in the Revision settings popover; it also sets the round size.

## actions.ts

### `export async function saveReviewCapAction`

The backend replaces the whole learning object, so send the current one with the cap changed.

## Layout (route group)

The notebook pages live under `learning/(hub)/` and share its header with the "Overview" and "Start revision" buttons; there is no tab row. `/learning` redirects to the notebook By day view (Mistakes for users without the questions feature, who keep a small tab row).

Overview (`/learning/overview`) and Revision (`/learning/revision`) open as modals over the notebook: the hub layout renders a `@modal` parallel slot whose `(.)overview` and `(.)revision` intercepting routes wrap the same server components (`OverviewContent`, `RevisionContent`) in `RouteModal`. Closing the modal is `router.back()`. A direct visit or refresh renders the full page instead; `@modal/[...catchAll]` returns null so the modal closes when the user navigates elsewhere in the hub. `learning/revision/` sits outside the `(hub)` group, so `(.)revision` in the slot resolves to `/learning/revision`.

## components/review/review-session.tsx

### Rounds

The due queue is split into rounds of the "Cards per round" setting (the daily review cap). A long backlog (hundreds of cards) never shows as one wall; after a round the student can take the next one or stop.

### Multiple-choice distractors

Wrong options come only from cards of the same source (mistake, quiz, highlight). Mixing sources gave options that were obviously unrelated (a Python answer for an English correction).

### Keyboard

Space shows the answer, 1-4 rate (or pick an option), Enter goes to the next card. The card takes focus when it mounts and handles its own keys, so no global listener; the oxlint a11y rule on that handler is disabled for this reason.
