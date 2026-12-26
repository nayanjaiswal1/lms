import { Code2, Globe, Link2 } from "lucide-react"
import { SaveActionForm, type SaveResult } from "@/components/profile/save-action-form"
import { Input } from "@nayanjaiswal1/kit/ui/input"
import { Label } from "@nayanjaiswal1/kit/ui/label"
import { SettingsSection } from "@/components/profile/settings-section"
import { FormSaveFooter } from "@/components/profile/form-save-footer"
import type { SocialLinks } from "@/lib/profile/types"
import { getI18n } from "@/lib/server/i18n"

interface Props {
  socialLinks: SocialLinks | null
  updateAction: (formData: FormData) => Promise<SaveResult>
}

interface SocialFieldProps {
  id: string
  name: string
  label: string
  placeholder: string
  defaultValue: string | null | undefined
  icon: React.ReactNode
}

function SocialField({
  id,
  name,
  label,
  placeholder,
  defaultValue,
  icon,
}: SocialFieldProps) {
  return (
    <div className="space-y-1.5">
      <Label htmlFor={id}>{label}</Label>
      <div className="relative flex items-center">
        <span
          aria-hidden="true"
          className="pointer-events-none absolute start-3 flex items-center text-muted-foreground"
        >
          {icon}
        </span>
        <Input
          autoComplete="url"
          className="ps-9"
          defaultValue={defaultValue ?? ""}
          id={id}
          inputMode="url"
          name={name}
          placeholder={placeholder}
          type="url"
        />
      </div>
    </div>
  )
}

export async function SocialLinksForm({ socialLinks, updateAction }: Props) {
  const { t } = await getI18n()
  return (
    <SettingsSection
      description={t("Shown on your public profile. Paste full URLs, starting with https://.")}
      id="social-links"
      title={t("Social links")}
    >
      <SaveActionForm action={updateAction} className="form-stack" successMessage={t("Links saved.")}>
        <div className="form-row">
          <SocialField
            defaultValue={socialLinks?.linkedin}
            icon={<Link2 size={16} />}
            id="linkedin-url"
            label="LinkedIn"
            name="linkedin"
            placeholder="https://linkedin.com/in/username"
          />

          <SocialField
            defaultValue={socialLinks?.github}
            icon={<Code2 size={16} />}
            id="github-url"
            label="GitHub"
            name="github"
            placeholder="https://github.com/username"
          />
        </div>

        <SocialField
          defaultValue={socialLinks?.portfolio}
          icon={<Globe size={16} />}
          id="portfolio-url"
          label={t("Portfolio")}
          name="portfolio"
          placeholder="https://yourwebsite.com"
        />

        <FormSaveFooter hint={t("Clear a field to remove that link.")} label={t("Save links")} />
      </SaveActionForm>
    </SettingsSection>
  )
}
