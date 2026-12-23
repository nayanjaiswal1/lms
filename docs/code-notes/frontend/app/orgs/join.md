# frontend/app/orgs/join

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `export async function joinOrgAction(token: string): Promise<ActionResult> {`

Accepts an org invite (the emailed token), then lets the user pick the org.

## page.tsx

### `export default async function JoinOrgPage({ searchParams }: JoinOrgPageProps) {`

Landing page for org and workspace invite emails (/orgs/join?token=…).
 Not public: the proxy sends signed-out visitors to /login?next=…, so they
 come straight back here after signing in.

### `<InviteNextSteps returnTo=...`

Every state (missing token, join error such as a different invited email) keeps a way forward: sign in with another account and return here, or go to the dashboard (components/shared/invite-next-steps.tsx).
