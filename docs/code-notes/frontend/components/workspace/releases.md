# frontend/components/workspace/releases

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## release-notes-dialog.tsx

### `export function ReleaseNotesButton({ workspaceId, releaseId }: ReleaseNotesButtonProps) {`

Fetches on click (never a useEffect-on-open) — the dialog's own open
state is derived from whether a fetch is in flight or has data.
