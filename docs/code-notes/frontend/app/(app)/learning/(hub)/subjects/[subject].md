# frontend/app/(app)/learning/(hub)/subjects/[subject]

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## page.tsx

### `export default async function SubjectPage({ params }: { params: Promise<{ subject: stri...`

The concepts of one subject.

### `const concepts = (await getConcepts()).filter((c) => c.subject === subject);`

already decoded by Next
