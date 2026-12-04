# frontend/app/(app)/org/settings/members

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## page.tsx

### `export default function MembersPageRedirect() {`

Members management merged into /users (org role, invites, and RBAC roles
now live on one page) — this route only exists to keep old links working.
