# frontend/app/(app)/org/settings/domains

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `export async function verifyDomainAction(`

Verification stays immediate: it only checks DNS, it does not change policy.
