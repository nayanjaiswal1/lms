import type { LanguageCount } from '@/lib/profile/types'
import { getI18n } from "@/lib/server/i18n"

interface Props {
  languages: LanguageCount[]
}

export async function LanguageStatsCard({ languages }: Props) {
  const { t, plural } = await getI18n()
  if (languages.length === 0) return null

  return (
    <section aria-label={t("Languages")} className="card-base p-6 space-y-3">
      <h2 className="text-sm font-semibold text-foreground">{t("Languages")}</h2>
      <ul className="space-y-2">
        {languages.map((lang) => (
          <li className="flex-between gap-3 text-sm" key={lang.language}>
            <span className="text-foreground">{lang.language}</span>
            <span className="text-muted-foreground tabular-nums">
              {plural({ one: "{count} problem solved", other: "{count} problems solved" }, lang.solved)}
            </span>
          </li>
        ))}
      </ul>
    </section>
  )
}
