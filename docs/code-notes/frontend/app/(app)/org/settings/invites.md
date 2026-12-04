# frontend/app/(app)/org/settings/invites

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## page.tsx

### `const myPerms = await getMyPermissions();`

The invite routes need manage_members, so that is the page's gate.
