# frontend/app/platform/email

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `export async function loadMoreEmailLogAction(query: string, cursor: string): Promise<Ac...`

Next page of the delivery log under the same filters (infinite scroll).

### `export async function loadMoreSuppressionsAction(`

Next page of the suppression list under the same search (infinite scroll).

### `export async function resendEmailAction(id: string): Promise<ActionResult> {`

Re-queues the send of a failed email.

### `export async function addSuppressionAction(email: string): Promise<ActionResult> {`

Blocks an address for every tenant.

### `export async function removeSuppressionAction(id: string): Promise<ActionResult> {`

Lifts a block, whatever put it there.

## log-filters.tsx

### `export function LogFilters() {`

Search, status and category filters; each lives in the URL so a refresh keeps the list.

## log-table.tsx

### `query: string;`

The filter query string, so later pages match the first.

## suppression-form.tsx

### `export function SuppressionForm() {`

Search the list by address, and block a new one.
