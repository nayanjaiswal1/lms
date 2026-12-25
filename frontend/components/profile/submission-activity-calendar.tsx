import { cn } from '@/lib/utils'
import type { CalendarDay } from '@/lib/profile/types'
import { monthLabels, type Cell } from '@/lib/profile/activity-calendar'
import { getI18n } from "@/lib/server/i18n"

interface Props {
  calendar: CalendarDay[]
  totalSubmissions: number
  activeDays: number
  maxStreak: number
}

const MS_PER_DAY = 24 * 60 * 60 * 1000
const BUCKET_CLASS = ['bg-muted', 'bg-primary/25', 'bg-primary/45', 'bg-primary/70', 'bg-primary']

function bucketOf(count: number): number {
  if (count <= 0) return 0
  if (count === 1) return 1
  if (count <= 3) return 2
  if (count <= 6) return 3
  return 4
}

function buildWeeks(calendar: CalendarDay[]): (Cell | null)[][] {
  const counts = new Map(calendar.map((d) => [d.date, d.count]))

  const now = new Date()
  const end = new Date(Date.UTC(now.getUTCFullYear(), now.getUTCMonth(), now.getUTCDate()))
  const start = new Date(end.getTime() - 364 * MS_PER_DAY)
  const gridStart = new Date(start.getTime() - start.getUTCDay() * MS_PER_DAY)

  const weeks: (Cell | null)[][] = []
  let cursor = new Date(gridStart)
  for (;;) {
    const week: (Cell | null)[] = []
    for (let day = 0; day < 7; day++) {
      if (cursor > end) {
        week.push(null)
      } else {
        const iso = cursor.toISOString().slice(0, 10)
        week.push({ date: iso, count: counts.get(iso) ?? 0 })
      }
      cursor = new Date(cursor.getTime() + MS_PER_DAY)
    }
    weeks.push(week)
    if (cursor > end) break
  }
  return weeks
}

export async function SubmissionActivityCalendar({ calendar, totalSubmissions, activeDays, maxStreak }: Props) {
  const { t, text, rich, plural } = await getI18n()
  const weeks = buildWeeks(calendar)
  const labels = monthLabels(weeks)

  return (
    <section aria-label={t("Submission activity")} className="card-base p-6">
      <div className="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1 mb-4">
        <h2 className="text-sm font-medium text-foreground">
          {rich("{count} submissions in the past year", { count: <span className="font-bold" key="count">{totalSubmissions}</span> })}
        </h2>
        <div className="flex gap-4 text-xs text-muted-foreground">
          <span>{t("Total active days:")} <span className="font-semibold text-foreground">{activeDays}</span></span>
          <span>{t("Max streak:")} <span className="font-semibold text-foreground">{maxStreak}</span></span>
        </div>
      </div>

      <div aria-hidden className="flex flex-row-reverse overflow-x-auto">
        <div className="inline-flex shrink-0 flex-col gap-1">
          <div className="flex gap-1">
            {weeks.map((_, wi) => (
              <div className="relative h-3 w-2.5 shrink-0" key={wi}>
                {labels[wi] && (
                  <span className="absolute start-0 top-0 text-xs leading-none text-muted-foreground whitespace-nowrap">
                    {text(labels[wi])}
                  </span>
                )}
              </div>
            ))}
          </div>

          <div className="flex gap-1">
            {weeks.map((week, wi) => (
              <div className="flex flex-col gap-1" key={wi}>
                {week.map((cell, di) => (
                  <div
                    className={cn(
                      'h-2.5 w-2.5 rounded-sm',
                      cell ? BUCKET_CLASS[bucketOf(cell.count)] : 'bg-transparent',
                    )}
                    key={di}
                    title={cell ? `${cell.date}: ${plural({ one: "{count} submission", other: "{count} submissions" }, cell.count)}` : undefined}
                  />
                ))}
              </div>
            ))}
          </div>
        </div>
      </div>
    </section>
  )
}
