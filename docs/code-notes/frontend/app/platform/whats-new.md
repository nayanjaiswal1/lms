# frontend/app/platform/whats-new

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## entry-form-dialog.tsx

### `entry?: WhatsNewEntry;`

Omit for the "New entry" trigger; pass the row to edit in place.

### `export function EntryFormDialog({ entry }: EntryFormDialogProps) {`

One dialog handles both create and edit — the only difference is which
action fires and what the form starts prefilled with. Open state lives in
the URL (?entry=new or ?entry=<id>), mirroring EditPricingTierDialog.
