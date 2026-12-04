# frontend/app/(app)/workspaces/[id]/bugs

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## page.tsx

### `const [untriaged, members] = await Promise.all([`

The backend filters to untriaged bugs and returns them oldest first.
