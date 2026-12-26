import type { Metadata, Viewport } from 'next'
import { Suspense } from 'react'
import { Plus_Jakarta_Sans, JetBrains_Mono, Gochi_Hand } from 'next/font/google'
import { ThemeProvider } from 'next-themes'
import { NuqsAdapter } from 'nuqs/adapters/next'
import { FeatureFlagProvider } from '@/lib/feature-context'
import { TerminologyProvider } from '@/lib/terminology-context'
import { CurrencyProvider } from '@nayanjaiswal1/kit/ui/currency-context'
import { BrandingProvider } from '@/lib/branding-context'
import { PermissionProvider } from '@/lib/auth/permissions'
import { LabProvisioningProvider } from '@/lib/labs/provisioning-context'
import { EMPTY_CONFIG, getFeatureConfig } from '@/lib/server/features'
import { getMyPermissions } from '@/lib/server/permissions'
import { getActiveLabSession } from '@/lib/server/labs'
import { getCurrentOrgType, getCurrentOrgBranding } from '@/lib/orgs/server'
import { getPaymentsCurrency } from '@/lib/server/payments'
import { SITE_DESCRIPTION, SITE_URL } from '@/lib/site'
import { getKnowledgeChecksHidden, getUiPreferences } from '@/lib/server/ui-prefs'
import { KnowledgeChecksProvider } from '@/lib/courses/knowledge-check-settings'
import { accentTriples, isCustomAccent } from '@/lib/ui-accent'
import { getCspNonce } from '@/lib/server/csp-nonce'
import { getLocale, localeMessages, staleLocaleCookie } from '@/lib/server/i18n'
import { I18nProvider } from '@/lib/i18n/context'
import { LOCALE_COOKIE, LOCALE_COOKIE_MAX_AGE, localeDirection } from '@/lib/i18n/translate'
import { Toaster } from '@nayanjaiswal1/kit/ui/sonner'
import { BackGuard } from '@/components/shared/back-guard'
import { AppMotionConfig } from '@/components/shared/app-motion-config'
import { LabProvisioningWatcher } from '@/components/labs/lab-provisioning-watcher'
import { SiteBanner } from '@/components/layout/site-banner'
import { ActiveLabsBar } from '@/components/labs/active-labs-bar'
import { PageSkeleton } from '@/components/shared/page-skeleton'
import './globals.css'

const plusJakarta = Plus_Jakarta_Sans({
  subsets: ['latin'],
  variable: '--font-plus-jakarta',
  display: 'swap',
  weight: ['400', '500', '600', '700'],
})

const jetbrainsMono = JetBrains_Mono({
  subsets: ['latin'],
  variable: '--font-jetbrains-mono',
  display: 'swap',
  weight: ['400', '500'],
})

const gochiHand = Gochi_Hand({
  subsets: ['latin'],
  variable: '--font-gochi-hand',
  display: 'swap',
  weight: '400',
  preload: false,
})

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
    alternates: { canonical: './' },

    appleWebApp: {
      capable: true,
      title: name,
      statusBarStyle: 'black-translucent',
    },

    formatDetection: {
      telephone: false,
      email: false,
      address: false,
    },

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

export const viewport: Viewport = {
  width: 'device-width',
  initialScale: 1,
  minimumScale: 1,
  viewportFit: 'cover',
  themeColor: [
    { media: '(prefers-color-scheme: light)', color: '#F8FAFC' },
    { media: '(prefers-color-scheme: dark)',  color: '#0B111E' },
  ],
}

const THEME_INIT_SCRIPT = `try{var t=localStorage.getItem('theme');var d=t==='dark'||(t!=='light'&&matchMedia('(prefers-color-scheme: dark)').matches);var e=document.documentElement;e.classList.toggle('dark',d);e.style.colorScheme=d?'dark':'light'}catch(e){}`

export default async function RootLayout({
  children,
}: {
  children: React.ReactNode
}) {
  const [nonce, locale] = await Promise.all([getCspNonce(), getLocale()])
  return (
    <html
      suppressHydrationWarning
      className={`${plusJakarta.variable} ${jetbrainsMono.variable} ${gochiHand.variable}`}
      data-scroll-behavior="smooth"
      dir={localeDirection(locale)}
      lang={locale}
    >
      <head>
        <script nonce={nonce} dangerouslySetInnerHTML={{ __html: THEME_INIT_SCRIPT }} />
      </head>
      <body>
        <ThemeProvider
          nonce={nonce}
          disableTransitionOnChange
          enableSystem
          attribute="class"
          defaultTheme="system"
        >
          <I18nProvider locale={locale} messages={localeMessages(locale)}>
            <NuqsAdapter>
              <Suspense fallback={<PageSkeleton />}>
                <AppProviders>{children}</AppProviders>
              </Suspense>
            </NuqsAdapter>
            <Toaster dir={localeDirection(locale)} />
            <BackGuard />
          </I18nProvider>
        </ThemeProvider>
      </body>
    </html>
  )
}

function accentScript(accent: string): string {
  if (!isCustomAccent(accent)) return `d.accent=${JSON.stringify(accent)};`
  const { light, dark } = accentTriples(accent)
  return `d.accent="custom";e.style.setProperty("--ui-accent-light",${JSON.stringify(light)});e.style.setProperty("--ui-accent-dark",${JSON.stringify(dark)});`
}

async function AppProviders({ children }: { children: React.ReactNode }) {
  const [{ orgFeatures, entitlements, lockedInfo }, permissions, activeLabSession, orgType, currency, branding, uiPrefs, nonce, knowledgeChecksHidden, staleLocale] = await Promise.all([
    getFeatureConfig().catch(() => EMPTY_CONFIG),
    getMyPermissions().catch(() => []),
    getActiveLabSession(),
    getCurrentOrgType(),
    getPaymentsCurrency(),
    getCurrentOrgBranding(),
    getUiPreferences(),
    getCspNonce(),
    getKnowledgeChecksHidden(),
    staleLocaleCookie(),
  ])

  return (
    <>
      <script nonce={nonce} dangerouslySetInnerHTML={{ __html: `var e=document.documentElement,d=e.dataset;e.style.fontSize=${JSON.stringify(`${(uiPrefs.fontSize / 16) * 100}%`)};d.font=${JSON.stringify(uiPrefs.font)};d.leading=${JSON.stringify(uiPrefs.leading)};d.radius=${JSON.stringify(uiPrefs.radius)};d.motion=${JSON.stringify(uiPrefs.motion)};${accentScript(uiPrefs.accent)}d.nav=${JSON.stringify(uiPrefs.nav)};${staleLocale ? `document.cookie=${JSON.stringify(`${LOCALE_COOKIE}=${staleLocale};path=/;max-age=${LOCALE_COOKIE_MAX_AGE};samesite=lax`)}` : ''}` }} />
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
                <KnowledgeChecksProvider hidden={knowledgeChecksHidden}>
                  <AppMotionConfig>
                    <SiteBanner />
                    {children}
                    <LabProvisioningWatcher />
                    <ActiveLabsBar />
                  </AppMotionConfig>
                </KnowledgeChecksProvider>
              </LabProvisioningProvider>
            </PermissionProvider>
          </CurrencyProvider>
        </BrandingProvider>
      </TerminologyProvider>
    </FeatureFlagProvider>
    </>
  )
}
