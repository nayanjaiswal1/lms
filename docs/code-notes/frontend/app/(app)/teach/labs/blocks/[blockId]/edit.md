# frontend/app/(app)/teach/labs/blocks/[blockId]/edit

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## page.tsx

### `export default async function EditBlockPage({ params }: EditBlockPageProps) {`

Saving appends a new immutable version; recipes keep their pinned one until the author takes the update.
