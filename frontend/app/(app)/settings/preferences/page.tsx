import type { Metadata } from 'next'
import { redirect } from 'next/navigation'
import { fetchMyProfile } from '@/lib/profile/server'
import { apiGet } from '@/lib/server/api'
import { getUiPreferences } from '@/lib/server/ui-prefs'
import ROUTES from '@/lib/routes'
import { PreferencesWorkspace } from '@/components/preferences/preferences-workspace'

export const metadata: Metadata = { title: 'Preferences' }

export default async function SettingsPreferencesPage() {
  const [profile, uiPrefs, push] = await Promise.all([
    fetchMyProfile(),
    getUiPreferences(),
    apiGet<{ enabled: boolean; public_key: string }>('/api/push/config'),
  ])
  if (!profile) redirect(ROUTES.LOGIN)

  return (
    <PreferencesWorkspace
      saved={{
        experience_level: profile.experience_level,
        learning_goal: profile.learning_goal,
        topics_interest: profile.topics_interest ?? [],
        preferred_learning_style: profile.preferred_learning_style,
        weekly_goal_hrs: profile.weekly_goal_hrs,
        default_landing_page: profile.default_landing_page,
        timezone: profile.timezone,
        language: profile.language,
        notifications: profile.notifications ?? {},
      }}
      pushPublicKey={push.enabled ? push.public_key : null}
      timezones={Intl.supportedValuesOf('timeZone')}
      ui={uiPrefs}
    />
  )
}
