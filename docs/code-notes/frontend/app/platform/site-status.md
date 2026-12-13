# frontend/app/platform/site-status

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `function refresh() {`

The banner and the maintenance notice sit in the root layout of every page, so refresh them all.

## banner-form.tsx

### `function isoToLocalInput(iso: string | null): string {`

datetime-local inputs hold local time with no zone; the API exchanges UTC ISO strings.

### `export function BannerForm({ banner }: BannerFormProps) {`

Edits the one site banner: text, severity, optional window, and whether visitors can dismiss it. Severity is a
segmented control: a select inside a form also renders a hidden native select, which showed up as a second
unlabelled combobox (QA #639).

## maintenance-card.tsx

### `export function MaintenanceCard({ maintenance }: MaintenanceCardProps) {`

The read-only switch: while on, everyone but platform staff gets a 503 with this message on any write.

## page.tsx

### `export const dynamic = "force-dynamic";`

Reads the live switches; the image build has no backend to prerender against.
