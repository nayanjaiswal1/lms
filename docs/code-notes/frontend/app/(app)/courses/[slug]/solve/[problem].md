# frontend/app/(app)/courses/[slug]/solve/[problem]

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## page.tsx

### `export default async function ProblemSolvePage({ params, searchParams }: Props) {`

LeetCode-style solve page for a problem linked from lesson content:
problem panel on the left, editor + run on the right. The statement
itself lives on LeetCode — this page hosts the coding, not the prose.
