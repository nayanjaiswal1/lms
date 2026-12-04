# frontend/app/platform/payments

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `export async function loadMorePlatformPurchasesAction(`

Next page of the purchase list under the same filters (infinite scroll).

### `export async function loadMorePlatformEventsAction(`

Next page of the gateway-event list under the same filter (infinite scroll).

### `export async function refundPurchaseAction(purchaseId: string, reason: string): Promise...`

Reverses a paid purchase through the gateway and revokes what it granted. Safe to repeat.

### `export async function replayEventAction(eventId: string, purchaseId?: string): Promise<...`

Re-runs a failed or unfinished gateway event from its stored payload.

## events-table.tsx

### `query: string;`

The filter query string, so later pages match the first.

## purchase-filters.tsx

### `export function PurchaseFilters() {`

Search, status and provider filters; each lives in the URL so a refresh keeps the list.

## purchases-table.tsx

### `query: string;`

The filter query string, so later pages match the first.

## replay-button.tsx

### `purchaseId?: string;`

Purchase page to refresh alongside the lists, when replayed from one.

### `export function ReplayButton({ eventId, purchaseId }: ReplayButtonProps) {`

Re-runs a failed event from its stored payload; the result (applied or still failing) is toasted.
