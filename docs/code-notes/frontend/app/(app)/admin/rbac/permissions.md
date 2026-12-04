# frontend/app/(app)/admin/rbac/permissions

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## page.tsx

### `const myPerms = await getMyPermissions()`

Server-side permission check — never pass notFound() as a JSX prop.
