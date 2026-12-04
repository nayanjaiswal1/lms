# frontend/app/(app)/groups/[groupId]/import

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## page.tsx

### `export default async function GroupImportRedirect({ params, searchParams }: Props) {`

Bulk import now runs inside a modal on the group page (see bulk-import-panel.tsx)
instead of its own route. This shim keeps old bookmarked/shared links — including
in-progress "?job=" links — working by forwarding them to the modal's URL state.
