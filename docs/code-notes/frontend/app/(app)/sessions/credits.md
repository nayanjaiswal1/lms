# frontend/app/(app)/sessions/credits

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## page.tsx

### `const REASON_LABEL: Record<LedgerReason, string> = {`

Human labels for the ledger's fixed reason enum — mirrors LedgerReason in
lib/server/sessions.ts one-to-one, so a new backend reason fails typecheck
here instead of silently rendering as a raw snake_case string.
