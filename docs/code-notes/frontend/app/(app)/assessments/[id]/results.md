# frontend/app/(app)/assessments/[id]/results

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## candidates-table.tsx

### `export function CandidatesTable({ page, loadMore }: { page: Page<PublicCandidate>; load...`

Hiring candidates, newest first; further pages load as the reader scrolls.
