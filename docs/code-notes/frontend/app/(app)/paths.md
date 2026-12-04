# frontend/app/(app)/paths

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## layout.tsx

### `export default function PathsLayout({ children }: { children: React.ReactNode }) {`

Exists only so server actions can `revalidatePath(ROUTES.PATHS, "layout")`
and refresh whichever /paths/[slug] page is currently mounted, not just the list.
Not a shared <main>/page-container wrapper: paths/new and paths/join/[slug] use
the narrower page-container-sm, so each page under here sets its own container.

## page.tsx

### `export default async function PathsPage({ searchParams }: { searchParams: SearchParams ...`

One address for everyone: signed out sees the public catalogue.

### `const peek = buddyToken ? await peekBuddyLinkAction(buddyToken) : null;`

a join link needs an account: show who invited them, then offer to log in and come back to it

### `const preview = buddyToken ? await previewBuddyLinkAction(buddyToken) : null;`

a shared join link lands here: confirm in a dialog, nothing is sent until the visitor joins
