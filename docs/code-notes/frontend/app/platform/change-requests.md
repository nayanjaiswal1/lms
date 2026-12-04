# frontend/app/platform/change-requests

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## change-request-row.tsx

### `const [decided, setDecided] = useState(false);`

Optimistic: the card leaves the queue the moment a decision is made and comes back if the server refuses it.

## change-request-tabs.tsx

### `const TAB_WIDTH = { width: "6.5rem" } as const;`

Equal-width tabs so the sliding pill (translateX(i * 100%)) lines up with the active one.

### `export function ChangeRequestTabs() {`

Pending / History switcher; lives in the layout so the pill slides between the two routes.

## page.tsx

### `export const dynamic = "force-dynamic";`

Reads the live review queue; the image build has no backend to prerender against.

## reject-change-request-dialog.tsx

### `onRejected: () => void;`

Called once the server accepted the rejection, so the row can leave the queue.
