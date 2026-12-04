# frontend/app/invitations/accept

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `export async function acceptGroupInvitationAction(token: string): Promise<ActionResult> {`

Accepts a group invitation, then lets the user pick the (possibly new) org.

## page.tsx

### `export default async function GroupInvitationPage({ searchParams }: GroupInvitationPage...`

Landing page for group-import invite emails (/invitations/accept?token=…).
 Not public: signed-out visitors go through /login?next=… and return here.
