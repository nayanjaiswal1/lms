# frontend/app/(app)/learning

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## layout.tsx

### `const REVISION_TAB = { label: "Revision", href: ROUTES.REVIEW };`

Both need the revision permission their pages' APIs check.

### `const showKnowledge = orgFeatures.includes(FEATURES.KNOWLEDGE_MEMORY) && entitlements.i...`

Same test as requireAccess on the page: org on and the user not opted out.

## layout.tsx

### `const duplicates = canDedupe ? await getDuplicateCount().catch(() => 0) : 0;`

A failed count only hides the number; the tab still works.
