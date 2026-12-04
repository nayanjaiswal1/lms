# frontend/app/(app)/teach/labs/new

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## page.tsx

### `export default async function NewDebugLabPage({ searchParams }: NewDebugLabPageProps) {`

Steps 1-2 of the wizard (stack + base app) create the recipe; "Create debug
lab here" in the course editor passes ?course=&section= as the placement.
