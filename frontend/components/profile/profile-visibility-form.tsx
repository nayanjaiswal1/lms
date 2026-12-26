import type { Profile } from '@/lib/profile/types'
import { Button } from '@nayanjaiswal1/kit/ui/button'
import { Switch } from '@nayanjaiswal1/kit/ui/switch'
import { updatePrivacyAction } from '@/app/(app)/settings/profile/actions'
import { SaveActionForm } from '@/components/profile/save-action-form'
import { getI18n } from "@/lib/server/i18n"
import { getLeaderboardNameShown } from "@/lib/server/ui-prefs"

export async function ProfileVisibilityForm({ profile }: { profile: Profile }) {
  const [{ t }, leaderboardName] = await Promise.all([getI18n(), getLeaderboardNameShown()])
  const TOGGLES: { name: string; label: string; description: string; checked: boolean }[] = [
    {
      name: 'public_enabled',
      label: t("Public profile"),
      description: t("Allow anyone to view your profile at your public URL."),
      checked: profile.public_enabled,
    },
    {
      name: 'show_skills',
      label: t("Show skills"),
      description: t("Display your skills on your public profile."),
      checked: profile.show_skills,
    },
    {
      name: 'show_achievements',
      label: t("Show achievements"),
      description: t("Display your badges and achievements publicly."),
      checked: profile.show_achievements,
    },
    {
      name: 'show_certificates',
      label: t("Show certificates"),
      description: t("Display your earned certificates publicly."),
      checked: profile.show_certificates,
    },
    {
      name: 'show_activity',
      label: t("Show activity"),
      description: t("Display your learning activity publicly."),
      checked: profile.show_activity,
    },
    {
      name: 'leaderboard_name',
      label: t("Show my name on the global leaderboard"),
      description: t("Learners outside your organization see your name, picture and XP. When off, they see “Learner”."),
      checked: leaderboardName,
    },
  ]

  return (
    <section aria-labelledby="visibility-heading" className="card-base p-6 space-y-5">
      <h2 className="text-lg font-semibold text-foreground" id="visibility-heading">
        {t("Profile visibility")}
      </h2>

      <SaveActionForm
        action={updatePrivacyAction}
        className="space-y-4"
        key={TOGGLES.map((toggle) => `${toggle.name}:${toggle.checked}`).join(',')}
        successMessage={t("Visibility saved.")}
      >
        {TOGGLES.map(({ name, label, description, checked }) => (
          <label
            className="flex items-start justify-between gap-4 cursor-pointer"
            htmlFor={name}
            key={name}
          >
            <div className="space-y-0.5">
              <p className="text-sm font-medium text-foreground">{label}</p>
              <p className="text-xs text-muted-foreground">{description}</p>
            </div>
            <Switch
              className="mt-0.5 h-5 w-9 border-border data-[state=checked]:border-primary focus-visible:ring-2 focus-visible:ring-primary focus-visible:ring-offset-2"
              defaultChecked={checked}
              id={name}
              name={name}
              thumbClassName="h-4 w-4 shadow-card data-[state=checked]:translate-x-4 data-[state=unchecked]:translate-x-0.5"
              value="on"
            />
          </label>
        ))}

        <div className="flex justify-end pt-2">
          <Button className="px-5 py-2.5" type="submit">
            {t("Save visibility")}
          </Button>
        </div>
      </SaveActionForm>
    </section>
  )
}
