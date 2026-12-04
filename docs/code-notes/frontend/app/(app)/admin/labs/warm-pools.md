# frontend/app/(app)/admin/labs/warm-pools

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## warm-pool-table.tsx

### `function WarmupCell({ seconds, samples }: { seconds: number; samples: number }) {`

An image with no measured warm start yet is sized off the platform default,
so the number is shown as an estimate rather than a fact until the reconciler
has actually timed a boot.
