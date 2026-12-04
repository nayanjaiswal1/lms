# frontend/app/(landing)/org

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## page.tsx

### `export const metadata: Metadata = pageMeta("Run your training program on your own tenan...`

Like app/(landing)/page.tsx, this is a descendant of the root layout, so the
root layout's `%s | {name}` title template applies normally here.

### `const tiers = await getPublicPricingTiers("org").catch(() => []);`

Degrade, don't crash — same as app/(landing)/page.tsx: an empty tiers array renders
the pricing section with no cards. Branding already swallows its own errors.
