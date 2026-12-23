# frontend/app/(app)/admin/labs/warm-pools

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## warm-pool-table.tsx

### `function WarmupCell({ img }: { img: WarmPoolRowData }) {`

Shows the W the planner actually uses (`warmup_estimate_seconds`) and its
`warmup_source`: measured warm starts (n=), the average cold start of real
sessions, or the platform default. Never the raw EWMA column, which is 0 for
an image whose pool never warmed and read as a misleading "0s".
