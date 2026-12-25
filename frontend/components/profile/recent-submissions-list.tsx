'use client'

import { Button } from "@nayanjaiswal1/kit/ui/button"
import { parseAsStringLiteral, useQueryState } from 'nuqs'
import { CheckCircle2, ListChecks } from 'lucide-react'
import { Badge } from '@nayanjaiswal1/kit/ui/badge'
import type { MessageKey } from '@/lib/i18n/messages/en'
import type { Translate } from '@/lib/i18n/translate'
import { cn } from '@/lib/utils'
import type { RecentActivityItem } from '@/lib/profile/types'
import { useI18n } from "@/lib/i18n/context"

interface Props {
  items: RecentActivityItem[]
}

const ACTIVITY_TABS = ['recent', 'all'] as const
const TAB_ICON: Record<(typeof ACTIVITY_TABS)[number], typeof CheckCircle2> = {
  recent: CheckCircle2,
  all:    ListChecks,
}
const TAB_LABEL: Record<(typeof ACTIVITY_TABS)[number], MessageKey> = {
  recent: 'Passed',
  all:    'All',
}

function relativeTime(iso: string, { t, plural }: Pick<Translate, "t" | "plural">): string {
  const diffMs = Date.now() - new Date(iso).getTime()
  const mins = Math.floor(diffMs / 60_000)
  if (mins < 1) return t("just now")
  if (mins < 60) return plural({ one: "{count} min ago", other: "{count} mins ago" }, mins)
  const hours = Math.floor(mins / 60)
  if (hours < 24) return plural({ one: "{count} hour ago", other: "{count} hours ago" }, hours)
  const days = Math.floor(hours / 24)
  if (days < 30) return plural({ one: "{count} day ago", other: "{count} days ago" }, days)
  const months = Math.floor(days / 30)
  if (months < 12) return plural({ one: "{count} month ago", other: "{count} months ago" }, months)
  const years = Math.floor(months / 12)
  return plural({ one: "{count} year ago", other: "{count} years ago" }, years)
}

export function RecentSubmissionsList({ items }: Props) {
  const { t, text, plural } = useI18n()
  const [activity, setActivity] = useQueryState(
    'activity',
    parseAsStringLiteral(ACTIVITY_TABS).withDefault('recent'),
  )

  const filtered = activity === 'recent'
    ? items.filter((item) => item.passed === true)
    : items

  return (
    <section aria-label={t("Recent activity")} className="card-base p-6">
      <div
        aria-label={t("Activity filter")}
        className="flex gap-1 border-b border-border -mt-1 mb-4"
        role="tablist"
      >
        {ACTIVITY_TABS.map((tab) => {
          const isActive = tab === activity
          const Icon = TAB_ICON[tab]
          return (
            <Button aria-selected={isActive}
              className={cn(
                'flex items-center gap-1.5 px-3 py-2 text-sm font-medium border-b-2 transition-colors duration-fast',
                isActive
                  ? 'text-primary border-primary'
                  : 'text-muted-foreground border-transparent hover:text-foreground hover:border-border',
              )}
              key={tab}
              role="tab"
              type="button"
              variant="unstyled"
              onClick={() => void setActivity(tab)}
            >
              <Icon aria-hidden="true" size={14} />
              {t(TAB_LABEL[tab])}
            </Button>
          )
        })}
      </div>

      {filtered.length === 0 ? (
        <p className="text-sm text-muted-foreground py-6 text-center">
          {t("No activity yet. Attempt a question to see it show up here.")}
        </p>
      ) : (
        <ul>
          {filtered.map((item, index) => (
            <li
              className={cn(
                'flex-between gap-3 px-3 py-3 rounded-md',
                index % 2 === 1 && 'bg-muted/40',
              )}
              key={item.attempt_id}
            >
              <div className="min-w-0">
                <p className="text-sm font-medium text-foreground truncate">{item.assessment_title}</p>
                <p className="text-xs text-muted-foreground">{relativeTime(item.occurred_at, { t, plural })}</p>
              </div>
              <div className="flex items-center gap-2 shrink-0">
                {item.percentage !== null && (
                  <span className="text-xs text-muted-foreground tabular-nums">
                    {item.percentage.toFixed(0)}%
                  </span>
                )}
                {item.passed !== null && (
                  <Badge variant={item.passed ? 'default' : 'destructive'}>
                    {item.passed ? t("Passed") : t("Failed")}
                  </Badge>
                )}
                {item.passed === null && (
                  <Badge variant="secondary">{text(item.status.replace('_', ' '))}</Badge>
                )}
              </div>
            </li>
          ))}
        </ul>
      )}
    </section>
  )
}
