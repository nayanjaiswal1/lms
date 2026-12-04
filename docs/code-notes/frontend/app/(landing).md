# frontend/app/(landing)

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## layout.tsx

### `export default async function LandingLayout({ children }: { children: ReactNode }) {`

Shared by "/" and "/org". Next keeps a layout mounted while you navigate between its pages,
so the header, logo and audience switch stay put and only the page content changes.
The signed-in redirect lives here, not in the pages: a layout is not behind loading.tsx, so the redirect lands
before any landing chrome streams. In a page it flashed the header, skeleton and footer first (worst on the first
visit after a long gap, when the proxy also refreshes the token). Resolve the user, not the cookie: a stale token
must fall through to the landing page instead of looping through /dashboard -> /login.

## loading.tsx

### `export { default } from "@/app/loading";`

Shown between the landing header and footer while the page's data streams in, so the footer never sits empty under the header.

## page.tsx

### `export const metadata: Metadata = pageMeta("Courses, labs and interview practice in one...`

This page now lives under the (landing) route group, a descendant of the root layout,
so the root layout's `%s | {name}` title template applies and the brand is not repeated here.

### `const ORGANIZATION_LD = { "@context": "https://schema.org", "@type": "Organization", na...`

Google reads these for the site name and logo in results; no SearchAction (the sitelinks search box is gone).

### `const [{ courses, total }, tiers, currency] = await Promise.all([`

Degrade, don't crash: the public landing must stay up when the API is
down, slow, or miswired — LandingPage already handles total=0 ("New
courses shipping weekly") and an empty tiers array (pricing section
renders with no cards).
