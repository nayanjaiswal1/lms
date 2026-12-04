# frontend/app/(app)/paths/[slug]

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## page.tsx

### `export default async function PathDetailPage({ params }: { params: Promise<{ slug: stri...`

One page for everyone: signed out, signed in but not tracking, and tracking all see the same layout (PathDetail).
Layout, grouping and filters live in the URL (read in the browser), so this page only decides who the viewer is.

### `async function GuestPathPage({ slug }: { slug: string }) {`

Signed out: a public path, local progress, community stats. Anything not public keeps the login wall.

### `const [userPaths, itemsResponse, saved] = await Promise.all([`

Parallel: items don't depend on the path list. A slug the user can't read makes getPathItems fail, swallowed
here so notFound() still wins.

### `if (!mine && !path.is_public) redirect(ROUTES.pathJoin(slug));`

A private list opened from a shared link: subscribe first.

### `const stats = await getPresenceStats("path", slug);`

Public but not tracked: anyone may look around without starting it.

### `const [dailyLog, buddyData, mistakes] = await Promise.all([`

the mistakes need practice access: without it the notes view just shows none
