# frontend/app/(app)/org/settings/authentication

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## scim-actions.ts

### `export async function issueScimTokenAction(): Promise<ActionResult<ScimConfig>> {`

Creates the org's SCIM token, replacing (revoking) any existing one. The secret is in the result once.

## scim-card.tsx

### `const [secret, setSecret] = useState<string | null>(null);`

The secret exists only in the response that created it, so it lives in state, never in props.

## security-policy-form.tsx

### `const optionalMinutes = (min: number, max: number, label: string) =>`

Blank means "no limit"; limits mirror the backend (orgpolicy package).

### `const [lockout, setLockout] = useState<FormData | null>(null);`

The submitted values held while the admin confirms an allowlist that excludes their own IP.
