# frontend/app/platform/features/[id]

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `export async function setOrgTierAction(orgId: string, tierId: string, reason?: string):...`

Moves orgId onto a different pricing tier — see backend/internal/entitlements.

## org-feature-flag-row.tsx

### `default: boolean;`

State with no override (code default or the org's tier): what Reset returns to.

### `inPreview?: boolean;`

Held by a feature group, so only that group's members get it even when on here.
