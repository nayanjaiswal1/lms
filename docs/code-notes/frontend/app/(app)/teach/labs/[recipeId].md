# frontend/app/(app)/teach/labs/[recipeId]

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## page.tsx

### `export default async function RecipeBuilderPage({ params, searchParams }: RecipePagePro...`

The builder wizard (docs/debug-labs.md B4): step in the URL, the recipe saved
on every change, and the server's composition validator re-run on each render.
