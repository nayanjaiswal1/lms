# frontend/app/(app)/teach/labs/blocks

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## page.tsx

### `export default async function BlockLibraryPage({ searchParams }: BlockLibraryPageProps) {`

Block library (docs/debug-labs.md B4). Code blocks ship from the repo
(content/lab-blocks/, `coursegen blocks sync`); org text blocks (ticket,
hints, rubric, preset) are written here by anyone with labauthor.manage_blocks.
