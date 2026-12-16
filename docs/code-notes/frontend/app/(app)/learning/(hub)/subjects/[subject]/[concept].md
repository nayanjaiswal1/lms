# frontend/app/(app)/learning/(hub)/subjects/[subject]/[concept]

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## page.tsx

### `export default async function ConceptPage({ params }: { params: Promise<{ subject: stri...`

One concept: its notes as editable blocks, with revision, mistakes and attempts beside (below on a phone).

### `const { concept } = await params;`

Next already decoded the segment; decoding again would corrupt a key holding "%".
