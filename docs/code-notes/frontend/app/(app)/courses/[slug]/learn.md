# frontend/app/(app)/courses/[slug]/learn

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## page.tsx

### `export default async function CourseLearnIndexPage({ params }: Props) {`

Pick a module an anonymous visitor can actually read to land on, falling back to
the first module of any type when a public course happens to have none.
