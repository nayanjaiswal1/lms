import type { Metadata } from 'next'
import { redirect } from 'next/navigation'
import { fetchMyProfile } from '@/lib/profile/server'
import { getUiPreferences } from '@/lib/server/ui-prefs'
import ROUTES from '@/lib/routes'
import { LearningPreferences } from '@/components/profile/learning-preferences'
import { PreferencesForm } from '@/components/profile/preferences-form'
import { AppearanceSection } from '@/components/profile/appearance-section'
import { KnowledgeCheckToggle } from '@/components/courses/knowledge-check-toggle'
import { updateLearningAction, updatePreferencesAction } from '../profile/actions'

export const metadata: Metadata = { title: 'Preferences' }

export default async function SettingsPreferencesPage() {
  const [profile, uiPrefs] = await Promise.all([fetchMyProfile(), getUiPreferences()])
  if (!profile) redirect(ROUTES.LOGIN)

  return (
    <div className="space-y-6">
      <LearningPreferences profile={profile} updateAction={updateLearningAction} />
      <PreferencesForm profile={profile} updateAction={updatePreferencesAction} />
      <AppearanceSection saved={uiPrefs} />
      <KnowledgeCheckToggle />
    </div>
  )
}
