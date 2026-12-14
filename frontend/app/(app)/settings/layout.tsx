import type { Metadata } from 'next'
import { SettingsFrame } from '@/components/settings/settings-frame'
import { getCurrentOrgBranding } from '@/lib/orgs/server'

export async function generateMetadata(): Promise<Metadata> {
  const name = (await getCurrentOrgBranding()).name || 'MindForge'
  return { title: { default: 'Settings', template: `%s · Settings | ${name}` } }
}

export default function SettingsLayout({ children }: { children: React.ReactNode }) {
  return <SettingsFrame>{children}</SettingsFrame>
}
