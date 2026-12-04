# frontend/app/(app)/workspaces/[id]/settings

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## page.tsx

### `const [members, installations] = await Promise.all([`

Installations are best-effort: the picker is omitted if the list is unavailable.
