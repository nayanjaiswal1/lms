# frontend/components/platform

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## highlights-tabs.tsx

### `export function HighlightsTabs({ active }: Props) {`

Three lenses on the same highlight-analytics data, consolidated under one
sidebar entry (Highlights) with in-page tabs instead of three separate nav rows.

## reason-action-button.tsx

### `action: (reason: string) => Promise<ActionResult>;`

Server action bound to its target; receives the reason (empty when not asked or left blank).

### `askReason?: boolean;`

Shows a reason box whose text is kept in the audit log.

### `export function ReasonActionButton({`

A platform action that confirms first, optionally records a reason, and reports the outcome in a toast.
