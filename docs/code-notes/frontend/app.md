# frontend/app

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## global-error.tsx

### `interface GlobalErrorProps {`

global-error catches errors thrown in the ROOT layout itself — the one case
app/error.tsx cannot handle, because it lives inside that layout. It must
render its own <html>/<body> since it replaces the entire shell.

## layout.tsx

### `const plusJakarta = Plus_Jakarta_Sans({`

── Fonts ──────────────────────────────────────────────────────────────────
These set the CSS variables referenced in globals.css @theme inline:
--font-sans: var(--font-plus-jakarta)
--font-mono: var(--font-jetbrains-mono)

### `weight: ['400', '500', '600', '700'],`

Only the weights actually used (font-normal/medium/semibold/bold) — each
extra weight is another font file on every first load.

### `const gochiHand = Gochi_Hand({`

Focus Wall sticky notes only — handwritten feel for personal note text,
referenced in globals.css as --font-handwritten / Tailwind's `font-handwritten`.

### `preload: false,`

Only the Focus Wall uses it — don't preload it on every page.

### `export async function generateMetadata(): Promise<Metadata> {`

── Metadata ───────────────────────────────────────────────────────────────
Async so the title template/siteName can pick up the current org's
white-label branding — a plain `export const metadata` object can't read
cookies, so it could never vary per org. Every page below sets a plain
`title: "X"` string (no manual "— MindForge" suffix) and relies on the
`%s | {name}` template here to append the brand once, in one place.

### `alternates: { canonical: './' },`

'./' = this page's own clean URL (query string dropped), so ?next= / ?lang= variants fold into one.

### `appleWebApp: {`

Apple PWA — standalone mode with translucent status bar so our
app-header colour shows through (pairs with viewport-fit: cover)

### `formatDetection: {`

Prevent iOS from auto-linking phone numbers / addresses in content

### `openGraph: {`

og:image comes from app/opengraph-image.tsx; og:url is each page's canonical.

### `export const viewport: Viewport = {`

── Viewport ───────────────────────────────────────────────────────────────
viewport-fit=cover is REQUIRED for env(safe-area-inset-*) to work.
Without it all safe area utility classes (.safe-top, .safe-bottom etc.)
produce zero padding and content appears behind the camera notch.
themeColor switches between light (amber-700) and dark (amber-400)
matching --primary in globals.css.

### `{ media: '(prefers-color-scheme: dark)',  color: '#F59E0B' }, // amber-400`

amber-700

### `],`

amber-400

### `const THEME_INIT_SCRIPT = 'try{var t=localStorage.getItem('theme');var d=t==='dark'||(t...`

Needs the request's CSP nonce: script-src has no 'unsafe-inline', so an un-nonced copy is silently
blocked and the page paints light until hydration. Same key and class convention as <ThemeProvider> below (storageKey default "theme",
attribute "class"); "system" or a missing/blocked value follows the OS preference.

### `export default async function RootLayout({`

── Root layout ────────────────────────────────────────────────────────────
The layout itself stays synchronous so <html>/<body> and a skeleton flush on
the first byte. The per-user reads (one /api/me/bootstrap call + currency)
live in AppProviders behind Suspense: previously they were awaited here, and
app/loading.tsx sits *inside* this layout, so a slow or cold backend left the
browser on a blank tab with nothing streamed at all.
Reading cookies in getFeatureConfig opts the app into dynamic rendering — by
design, since feature access is per-user.

### `const nonce = await getCspNonce()`

headers() is instant (no backend call), so the skeleton still flushes on the first byte.

### `<script nonce={nonce} dangerouslySetInnerHTML={{ __html: THEME_INIT_SCRIPT }} />`

Runs in <head>, before <body> is parsed, so the first paint already has the right
.dark class. next-themes' own script sits inside <body>, after the skeleton starts.

### `enableSystem`

prevents flash-of-wrong-theme on initial load

### `function accentScript(accent: string): string {`

Inline-script fragment that sets the accent: the named ones by attribute, a custom colour with its two triples.

### `async function AppProviders({ children }: { children: React.ReactNode }) {`

Resolves org features + user entitlements ONCE and feeds them to the context
providers, so the whole tree gates without any per-component fetch.

### `<script nonce={nonce} dangerouslySetInnerHTML={{ __html: 'var e=document.documentElemen...`

Account appearance (every value is checked against a fixed allow-list in getUiPreferences, so it is safe to write here). Runs as soon as it
streams in; the customise dialog in Settings changes the same attributes live.

## loading.tsx

### `export default function Loading() {`

Default route-level loading UI. Streamed in by Next while a page resolves; shows after ~300 ms.

## manifest.ts

### `display: 'standalone',`

standalone = no browser chrome, feels native on mobile
window-controls-overlay = title bar becomes app space on desktop PWA installs

### `orientation: 'portrait-primary',`

portrait-primary default; content adapts to landscape — don't lock

### `background_color: '#FAFAF7', // warm off-white (--background light)`

Light mode brand colours — dark mode theme-color is set per-media in layout.tsx

### `theme_color: '#231D1A',      // ink (--primary light)`

warm off-white (--background light)

### `categories: ['education', 'productivity'],`

ink (--primary light)

### `icons: [`

── Icons ────────────────────────────────────────────────────────────
Place generated files in public/icons/. Required sizes:
192×192  → Android home screen launcher
512×512  → Android splash screen + PWA install prompt
maskable → Android adaptive icons (content in 80% safe zone)
180×180  → placed as app/apple-icon.png (Next.js handles Apple touch)
Tool to generate: https://maskable.app  or  npx pwa-asset-generator

### `shortcuts: [`

── Shortcuts — quick-launch from long-press on home screen icon ─────
Max 4. Each needs a 96×96 icon in public/icons/shortcuts/.

### `}`

── Screenshots — shown in PWA install prompt on Chrome/Edge ─────────
Optional but improves install conversion. Add when design is final.
screenshots: [
{ src: '/screenshots/mobile-dashboard.png', sizes: '390x844', type: 'image/png', form_factor: 'narrow' },
{ src: '/screenshots/desktop-dashboard.png', sizes: '1280x800', type: 'image/png', form_factor: 'wide' },
],

## opengraph-image.tsx

### `export const alt = '${SITE_NAME} — courses, labs and interview practice';`

The card shown when any page of the site is shared (WhatsApp, LinkedIn, Facebook, Slack, X). Pages inherit it;
1200x630 is the size every one of those scrapers renders without cropping.

### `const INK = "#231D1A";`

Mirrors the light-mode tokens in globals.css (--background, --primary) and public/logo-mark.svg's flask gradient.

## robots.ts

### `export default function robots(): MetadataRoute.Robots {`

Machine endpoints are blocked; token links are kept out by X-Robots-Tag noindex (next.config.ts), which a crawler can only read if robots.txt lets it fetch them. The signed-in app answers crawlers
with the login page, so it needs no rule here.

## sitemap.ts

### `export const dynamic = "force-dynamic";`

Read per request (the backend fetches are cached 60 s): a build-time sitemap would freeze whatever the API
returned during the image build, usually nothing.

### `const trees = await Promise.all(courses.map((c) => getPublicCourseTree(c.slug)));`

/courses/<slug>/learn only redirects, so list the lessons themselves; a course that is not is_public has no tree.

### `const STATIC_ROUTES = [`

Only pages an anonymous visitor can open (proxy.ts public paths plus lib/public-view.ts): /courses, /courses/browse,
each public course page and /login are listed. /labs/catalog is not, since it sends a signed-out visitor to /login.

## Page titles

Every page sets `metadata` or `generateMetadata`, otherwise the tab shows the root default
("<brand> — Forge your knowledge"). Detail pages title themselves with the entity name (lab, mentor, ticket subject,
block, path, contest, user, role) through the same cached `apiGet` the page uses, so it costs no extra request.
The top-bar breadcrumb reads the current crumb from this title (lib/use-breadcrumb-trail.ts).

## not-found.tsx

### `export default async function NotFound() {`

"Back to home" goes to the user's landing page, or the home page when signed out. A signed-out visitor also gets
a Sign in link that returns to the requested path (REQUEST_PATH_HEADER, set by the proxy), since the page may be
private rather than missing (QA #619).

### `<title>{`${TITLE} | ${branding.name || "MindForge"}`}</title>`

React hoists this title into the head, so the tab reads "Page not found" instead of the site default.
