# frontend/app/platform/jobs

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## workers-client.tsx

### `useEffect(() => {`

justification: auto-refresh worker health every 15s for live monitoring

### `}, 15_000);`

null (network error or non-OK) — keep showing stale data

### `<ResponsiveTable>`

table-responsive belongs on the table alone (border/rounded box +
horizontal scroll) — it was wrapping the summary line below too,
so that text sat flush inside the table's own border with no
padding of its own instead of living outside it as a caption.

### `<table className="w-full text-sm">`

Auto layout: Instance ID takes all leftover width (w-full + max-w-0 on
its cells lets it truncate); other columns size to their content.
