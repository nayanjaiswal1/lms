# frontend/app/(app)/leaderboard

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## page.tsx

### `getGroups().catch(() => []),`

Managers get every group, others their own, so the picker simply stays
empty when the list cannot be loaded.

### `const tabs = [`

Build the tab list — always show Global + Org; conditionally show Course/Feature
when scope_id is present in the URL (the user navigated here from a context page)
