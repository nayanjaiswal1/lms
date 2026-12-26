import type { Metadata } from 'next'
import { SettingsFrame } from '@/components/settings/settings-frame'
import { getCurrentOrgBranding } from '@/lib/orgs/server'
import { getI18n } from '@/lib/server/i18n'

export async function generateMetadata(): Promise<Metadata> {
  const name = (await getCurrentOrgBranding()).name || 'MindForge'
  const { t } = await getI18n()
  return { title: { default: t("Settings"), template: `%s · ${t("Settings")} | ${name}` } }
}

export default function SettingsLayout({ children }: { children: React.ReactNode }) {
  return <SettingsFrame>{children}</SettingsFrame>
}
