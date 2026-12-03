import type { Metadata, Viewport } from 'next'
import { Suspense } from 'react'
import { Plus_Jakarta_Sans, JetBrains_Mono, Gochi_Hand } from 'next/font/google'
import { ThemeProvider } from 'next-themes'
import { NuqsAdapter } from 'nuqs/adapters/next'
import { FeatureFlagProvider } from '@/lib/feature-context'
import { TerminologyProvider } from '@/lib/terminology-context'
import { CurrencyProvider } from '@/lib/currency-context'
import { BrandingProvider } from '@/lib/branding-context'
import { PermissionProvider } from '@/lib/auth/permissions'
import { LabProvisioningProvider } from '@/lib/labs/provisioning-context'
import { getFeatureConfig } from '@/lib/server/features'
import { getMyPermissions } from '@/lib/server/permissions'
import { getActiveLabSession } from '@/lib/server/labs'
import { getCurrentOrgType, getCurrentOrgBranding } from '@/lib/orgs/server'
import { getPaymentsCurrency } from '@/lib/server/payments'
import { SITE_DESCRIPTION, SITE_URL } from '@/lib/site'
import { getUiPreferences } from '@/lib/server/ui-prefs'
import { accentTriples, isCustomAccent } from '@/lib/ui-accent'
import { getCspNonce } from '@/lib/server/csp-nonce'
import { Toaster } from '@/components/ui/sonner'
import { BackGuard } from '@/components/shared/back-guard'
import { AppMotionConfig } from '@/components/shared/app-motion-config'
import { LabProvisioningWatcher } from '@/components/labs/lab-provisioning-watcher'
import { SiteBanner } from '@/components/layout/site-banner'
import { ActiveLabsBar } from '@/components/labs/active-labs-bar'
import Loading from './loading'
import './globals.css'

// ── Fonts ──────────────────────────────────────────────────────────────────
// These set the CSS variables referenced in globals.css @theme inline:
//   --font-sans: var(--font-plus-jakarta)
//   --font-mono: var(--font-jetbrains-mono)
const plusJakarta = Plus_Jakarta_Sans({
  subsets: ['latin'],
  variable: '--font-plus-jakarta',
  display: 'swap',
  // Only the weights actually used (font-normal/medium/semibold/bold) — each
  // extra weight is another font file on every first load.
  weight: ['400', '500', '600', '700'],
})

const jetbrainsMono = JetBrains_Mono({
  subsets: ['latin'],
  variable: '--font-jetbrains-mono',
  display: 'swap',
  weight: ['400', '500'],
})

// Focus Wall sticky notes only — handwritten feel for personal note text,
// referenced in globals.css as --font-handwritten / Tailwind's `font-handwritten`.
const gochiHand = Gochi_Hand({
  subsets: ['latin'],
  variable: '--font-gochi-hand',
  display: 'swap',
  weight: '400',
  // Only the Focus Wall uses it — don't preload it on every page.
  preload: false,
})

// ── Metadata ───────────────────────────────────────────────────────────────
// Async so the title template/siteName can pick up the current org's
// white-label branding — a plain `export const metadata` object can't read
// cookies, so it could never vary per org. Every page below sets a plain
// `title: "X"` string (no manual "— MindForge" suffix) and relies on the
// `%s | {name}` template here to append the brand once, in one place.
export async function generateMetadata(): Promise<Metadata> {
  const branding = await getCurrentOrgBranding()
  const name = branding.name || 'MindForge'
  return {
    title: {
      template: `%s | ${name}`,
      default: `${name} — Forge your knowledge`,
    },
    description: SITE_DESCRIPTION,
    applicationName: name,
    metadataBase: new URL(SITE_URL),
    // './' = this page's own clean URL (query string dropped), so ?next= / ?lang= variants fold into one.
    alternates: { canonical: './' },

    // Apple PWA — standalone mode with translucent status bar so our
    // app-header colour shows through (pairs with viewport-fit: cover)
    appleWebApp: {
      capable: true,
      title: name,
      statusBarStyle: 'black-translucent',
    },

    // Prevent iOS from auto-linking phone numbers / addresses in content
    formatDetection: {
      telephone: false,
      email: false,
      address: false,
    },

    // og:image comes from app/opengraph-image.tsx; og:url is each page's canonical.
    openGraph: {
      type: 'website',
      siteName: name,
      title: name,
      description: SITE_DESCRIPTION,
      url: './',
      locale: 'en_IN',
    },
    twitter: { card: 'summary_large_image' },

    robots: {
      index: process.env.NODE_ENV === 'production',
      follow: process.env.NODE_ENV === 'production',
    },
  }
}

// ── Viewport ───────────────────────────────────────────────────────────────
// viewport-fit=cover is REQUIRED for env(safe-area-inset-*) to work.
// Without it all safe area utility classes (.safe-top, .safe-bottom etc.)
// produce zero padding and content appears behind the camera notch.
//
// themeColor switches between light (amber-700) and dark (amber-400)
// matching --primary in globals.css.
export const viewport: Viewport = {
  width: 'device-width',
  initialScale: 1,
  minimumScale: 1,
  viewportFit: 'cover',
  themeColor: [
    { media: '(prefers-color-scheme: light)', color: '#B83B0A' }, // amber-700
    { media: '(prefers-color-scheme: dark)',  color: '#F59E0B' }, // amber-400
  ],
}

// Needs the request's CSP nonce: script-src has no 'unsafe-inline', so an un-nonced copy is silently
// blocked and the page paints light until hydration. Same key and class convention as <ThemeProvider> below (storageKey default "theme",
// attribute "class"); "system" or a missing/blocked value follows the OS preference.
const THEME_INIT_SCRIPT = `try{var t=localStorage.getItem('theme');var d=t==='dark'||(t!=='light'&&matchMedia('(prefers-color-scheme: dark)').matches);var e=document.documentElement;e.classList.toggle('dark',d);e.style.colorScheme=d?'dark':'light'}catch(e){}`

// ── Root layout ────────────────────────────────────────────────────────────
// The layout itself stays synchronous so <html>/<body> and a skeleton flush on
// the first byte. The per-user reads (one /api/me/bootstrap call + currency)
// live in AppProviders behind Suspense: previously they were awaited here, and
// app/loading.tsx sits *inside* this layout, so a slow or cold backend left the
// browser on a blank tab with nothing streamed at all.
// Reading cookies in getFeatureConfig opts the app into dynamic rendering — by
// design, since feature access is per-user.
export default async function RootLayout({
  children,
}: {
  children: React.ReactNode
}) {
  // headers() is instant (no backend call), so the skeleton still flushes on the first byte.
  const nonce = await getCspNonce()
  return (
    <html
      suppressHydrationWarning
      className={`${plusJakarta.variable} ${jetbrainsMono.variable} ${gochiHand.variable}`}
      data-scroll-behavior="smooth"
      lang="en"
    >
      <head>
        {/* Runs in <head>, before <body> is parsed, so the first paint already has the right
            .dark class. next-themes' own script sits inside <body>, after the skeleton starts. */}
        <script nonce={nonce} dangerouslySetInnerHTML={{ __html: THEME_INIT_SCRIPT }} />
      </head>
      <body>
        <ThemeProvider
          nonce={nonce}
          disableTransitionOnChange // prevents flash-of-wrong-theme on initial load
          enableSystem
          attribute="class"
          defaultTheme="system"
        >
          <NuqsAdapter>
            <Suspense fallback={<Loading />}>
              <AppProviders>{children}</AppProviders>
            </Suspense>
          </NuqsAdapter>
          <Toaster />
          <BackGuard />
        </ThemeProvider>
      </body>
    </html>
  )
}

// Inline-script fragment that sets the accent: the named ones by attribute, a custom colour with its two triples.
function accentScript(accent: string): string {
  if (!isCustomAccent(accent)) return `d.accent=${JSON.stringify(accent)};`
  const { light, dark } = accentTriples(accent)
  return `d.accent="custom";e.style.setProperty("--ui-accent-light",${JSON.stringify(light)});e.style.setProperty("--ui-accent-dark",${JSON.stringify(dark)});`
}

// Resolves org features + user entitlements ONCE and feeds them to the context
// providers, so the whole tree gates without any per-component fetch.
async function AppProviders({ children }: { children: React.ReactNode }) {
  const [{ orgFeatures, entitlements, lockedInfo }, permissions, activeLabSession, orgType, currency, branding, uiPrefs, nonce] = await Promise.all([
    getFeatureConfig(),
    getMyPermissions(),
    getActiveLabSession(),
    getCurrentOrgType(),
    getPaymentsCurrency(),
    getCurrentOrgBranding(),
    getUiPreferences(),
    getCspNonce(),
  ])

  return (
    <>
      {/* Account appearance (every value is checked against a fixed allow-list in getUiPreferences, so it is safe to write here). Runs as soon as it
          streams in; the customise dialog in Settings changes the same attributes live. */}
      <script nonce={nonce} dangerouslySetInnerHTML={{ __html: `var e=document.documentElement,d=e.dataset;e.style.fontSize=${JSON.stringify(`${(uiPrefs.fontSize / 16) * 100}%`)};d.font=${JSON.stringify(uiPrefs.font)};d.leading=${JSON.stringify(uiPrefs.leading)};d.radius=${JSON.stringify(uiPrefs.radius)};d.motion=${JSON.stringify(uiPrefs.motion)};${accentScript(uiPrefs.accent)}d.nav=${JSON.stringify(uiPrefs.nav)}` }} />
    <FeatureFlagProvider
      entitlements={entitlements}
      lockedInfo={lockedInfo}
      orgFeatures={orgFeatures}
    >
      <TerminologyProvider orgType={orgType}>
        <BrandingProvider logoUrl={branding.logo_url} name={branding.name}>
          <CurrencyProvider currency={currency}>
            <PermissionProvider permissions={permissions}>
              <LabProvisioningProvider initialSession={activeLabSession}>
                <AppMotionConfig>
                  <SiteBanner />
                  {children}
                  <LabProvisioningWatcher />
                  <ActiveLabsBar />
                </AppMotionConfig>
              </LabProvisioningProvider>
            </PermissionProvider>
          </CurrencyProvider>
        </BrandingProvider>
      </TerminologyProvider>
    </FeatureFlagProvider>
    </>
  )
}
