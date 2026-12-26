import { Input } from '@nayanjaiswal1/kit/ui/input'
import { SaveActionForm, type SaveResult } from '@/components/profile/save-action-form'
import { Label } from '@nayanjaiswal1/kit/ui/label'
import { Textarea } from '@nayanjaiswal1/kit/ui/textarea'
import { SettingsSection } from '@/components/profile/settings-section'
import { FormSaveFooter } from '@/components/profile/form-save-footer'
import type { Profile } from '@/lib/profile/types'
import { getI18n } from "@/lib/server/i18n"

interface Props {
  profile: Profile
  updateAction: (formData: FormData) => Promise<SaveResult>
}

export async function BasicInfoForm({ profile, updateAction }: Props) {
  const { t } = await getI18n()
  return (
    <SettingsSection
      description={t("How you appear to other learners, mentors and instructors.")}
      id="basic-info"
      title={t("Basic information")}
    >
      <SaveActionForm action={updateAction} className="form-stack" successMessage={t("Profile saved.")}>
        <div className="form-row">
          <div className="space-y-1.5">
            <Label htmlFor="name">{t("Full name")}</Label>
            <Input
              required
              autoComplete="name"
              defaultValue={profile.name}
              id="name"
              maxLength={100}
              name="name"
              placeholder={t("Your full name")}
            />
          </div>

          <div className="space-y-1.5">
            <Label htmlFor="display_name">{t("Display name")}</Label>
            <Input
              aria-describedby="display_name-hint"
              autoComplete="nickname"
              defaultValue={profile.display_name ?? ''}
              id="display_name"
              maxLength={30}
              name="display_name"
              pattern="[A-Za-z0-9._\-]{3,30}"
              placeholder={t("handle")}
              title={t("3 to 30 letters, numbers, dots, dashes or underscores, with no spaces.")}
            />
            <p className="text-xs text-muted-foreground" id="display_name-hint">
              {t("Your @handle on your public profile: 3 to 30 letters, numbers, dots, dashes or underscores.")}
            </p>
          </div>
        </div>

        <div className="space-y-1.5">
          <Label htmlFor="bio">{t("Bio")}</Label>
          <Textarea
            aria-describedby="bio-hint"
            defaultValue={profile.bio ?? ''}
            id="bio"
            name="bio"
            placeholder={t("Tell learners a bit about yourself…")}
            rows={4}
          />
          <p className="text-xs text-muted-foreground" id="bio-hint">
            {t("A sentence or two about what you do and what you're learning.")}
          </p>
        </div>

        <div className="form-row">
          <div className="space-y-1.5">
            <Label htmlFor="current_role">{t("Current role")}</Label>
            <Input
              autoComplete="organization-title"
              defaultValue={profile.current_role ?? ''}
              id="current_role"
              name="current_role"
              placeholder={t("e.g. Software Engineer")}
            />
          </div>

          <div className="space-y-1.5">
            <Label htmlFor="years_of_experience">{t("Years of experience")}</Label>
            <Input
              defaultValue={profile.years_of_experience ?? ''}
              id="years_of_experience"
              inputMode="numeric"
              max={60}
              min={0}
              name="years_of_experience"
              placeholder="0"
              type="number"
            />
          </div>
        </div>

        <FormSaveFooter label={t("Save changes")} />
      </SaveActionForm>
    </SettingsSection>
  )
}
