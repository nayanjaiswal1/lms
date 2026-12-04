# frontend/app/platform/pricing

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `export async function updatePricingTierAction(`

Revalidates the admin list plus both public landing pages — apiGet already
fetches with cache: "no-store" so the data itself is never stale, but the
Next.js router cache still needs a nudge to re-render a page the visitor
was already sitting on.

## plan-limit-row.tsx

### `const QUOTA_LABELS: Record<string, string> = {`

Quota keys are not FEATURES.* gates, so FEATURE_META has no entry for them.

### `const BYTES_PER_MB = 1024 * 1024;`

Keys stored in bytes are edited in MB.
