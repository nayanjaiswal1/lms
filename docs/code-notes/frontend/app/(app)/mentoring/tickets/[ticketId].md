# frontend/app/(app)/mentoring/tickets/[ticketId]

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## page.tsx

### `interface LifecycleEvent {`

One event, one ordering rule — the single timeline the lifecycle view
renders, merged from change-requests/reports instead of two separately-
sorted lists on the page. There's no durable assignment-history record in
the schema (assigned_to is overwritten in place, no timestamp kept), so
"currently assigned to" is shown as a standalone fact near the status
badge instead of a fabricated timeline entry.
