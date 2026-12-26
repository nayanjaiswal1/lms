import type { Stats } from '@/lib/profile/types'
import { getI18n } from "@/lib/server/i18n"

interface Props {
  stats: Stats | null
}

export async function CoursesSummaryCard({ stats }: Props) {
  const { t } = await getI18n()
  return (
    <section aria-label={t("Courses completed")} className="card-base p-6 flex-1">
      <h2 className="text-sm font-semibold text-foreground mb-2">{t("Courses")}</h2>
      <p className="text-2xl font-bold text-foreground tabular-nums">
        {stats?.courses_completed ?? 0}
      </p>
      <p className="text-xs text-muted-foreground">
        {t("of {count} enrolled completed", { count: stats?.courses_enrolled ?? 0 })}
      </p>
    </section>
  )
}
