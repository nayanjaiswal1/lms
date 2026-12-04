# frontend/app/platform/orgs/[id]

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `export async function suspendOrgAction(orgId: string, reason: string): Promise<ActionRe...`

Blocks every member of the org; nothing is deleted.

### `export async function restoreOrgAction(orgId: string): Promise<ActionResult> {`

Lifts a suspension, or cancels a pending deletion.

### `export async function deleteOrgAction(orgId: string, reason: string): Promise<ActionRes...`

Archives the org and starts the grace period; it stays restorable until then.

### `export async function transferOrgOwnershipAction(orgId: string, userId: string): Promis...`

Makes the member the org's owner; the previous owners become admins.

## page.tsx

### `export const dynamic = "force-dynamic";`

Reads the owner's live view of an org; nothing to prerender.

## transfer-ownership.tsx

### `candidates: { value: string; label: string }[];`

Active members who are not already an owner.

### `export function TransferOwnership({ orgId, orgName, candidates }: TransferOwnershipProp...`

Picks a member and makes them the org's owner; the previous owners become admins.
