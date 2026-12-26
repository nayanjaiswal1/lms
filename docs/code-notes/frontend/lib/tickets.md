# frontend/lib/tickets

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `export async function sendTicketMessageAction(ticketId: string, body: string): Promise<...`

Shared composer action for both surfaces: the support ticket floating
panel (renders as a ?ticket= param on either list page) and the mentor
ticket chat page. Revalidates every path a message could be read back
from rather than branching on kind, since the caller already knows which
page it's on and only that page's cache actually needs the refresh.

## format.ts

### `export function supportStatus(raw: string | undefined): TicketStatus | undefined {`

The support-queue status filter from a raw ?status= value; undefined for "all" or anything unknown.
