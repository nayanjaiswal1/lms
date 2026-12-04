# frontend/app/(app)/learn

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## page.tsx

### `async function getHubStats(): Promise<Record<string, string>> {`

One aggregator call backs every Learn hub card (see
backend/internal/learnhub) instead of 9 separate full-list fetches across
9 domains. A viewer without access to a feature still gets a whole-hub
fallback (all cards show their empty state) rather than a broken page —
same "never fail the whole hub" intent as before, just one failure surface
instead of nine independent ones.
