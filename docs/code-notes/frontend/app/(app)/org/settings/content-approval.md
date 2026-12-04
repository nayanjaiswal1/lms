# frontend/app/(app)/org/settings/content-approval

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## reject-release-dialog.tsx

### `summary: string;`

Short description of the release, shown in the dialog.

### `onRejected: () => void;`

Called once the server accepted the rejection, so the row can leave the list.
