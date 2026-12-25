import {
  ClipboardCheck,
  CheckCircle,
  BookOpen,
  GraduationCap,
  Code,
  Award,
  Flame,
  Map,
} from "lucide-react"
import { SettingsSection } from "@/components/profile/settings-section"
import type { MessageKey } from "@/lib/i18n/messages/en"
import type { Translate } from "@/lib/i18n/translate"
import { cn } from "@/lib/utils"
import type { Stats } from "@/lib/profile/types"
import { getI18n } from "@/lib/server/i18n"

interface Props {
  stats: Stats | null
}

interface StatConfig {
  label: MessageKey
  value: (s: Stats, plural: Translate["plural"]) => string
  icon: React.ComponentType<{ size?: number; className?: string }>
  isEmpty: (s: Stats) => boolean
}

function fmtStreak(days: number, plural: Translate["plural"]): string {
  return plural({ one: "{count} day", other: "{count} days" }, days)
}

const STAT_CONFIGS: StatConfig[] = [
  {
    label:      "Tests Attempted",
    icon:       ClipboardCheck,
    value:      (s) => String(s.tests_attempted),
    isEmpty: () => false,
  },
  {
    label:      "Tests Passed",
    icon:       CheckCircle,
    value:      (s) => String(s.tests_passed),
    isEmpty: () => false,
  },
  {
    label:      "Courses Enrolled",
    icon:       BookOpen,
    value:      (s) => String(s.courses_enrolled),
    isEmpty: (s) => s.courses_enrolled === 0,
  },
  {
    label:      "Courses Completed",
    icon:       GraduationCap,
    value:      (s) => String(s.courses_completed),
    isEmpty: (s) => s.courses_completed === 0,
  },
  {
    label:      "Path Items Done",
    icon:       Code,
    value:      (s) => String(s.problems_solved),
    isEmpty: (s) => s.problems_solved === 0,
  },
  {
    label:      "Certificates",
    icon:       Award,
    value:      (s) => String(s.certificates_earned),
    isEmpty: () => false,
  },
  {
    label:      "Current Streak",
    icon:       Flame,
    value:      (s, plural) => fmtStreak(s.current_streak_days, plural),
    isEmpty: () => false,
  },
  {
    label:      "Roadmaps",
    icon:       Map,
    value:      (s) => String(s.roadmaps_completed),
    isEmpty: (s) => s.roadmaps_completed === 0,
  },
]

async function StatCell({
  config,
  stats,
}: {
  config: StatConfig
  stats: Stats
}) {
  const { t, plural } = await getI18n()
  const Icon      = config.icon
  const muted     = config.isEmpty(stats)
  const isStreak  = config.label === "Current Streak"

  return (
    <div className="flex flex-col gap-1 bg-card p-4">
      <dt className="flex items-center gap-2 text-xs text-muted-foreground">
        <Icon
          aria-hidden="true"
          className={cn("shrink-0", isStreak && "text-primary")}
          size={14}
        />
        <span className="min-w-0 truncate">{t(config.label)}</span>
      </dt>
      <dd
        className={cn(
          "flex flex-wrap items-center gap-x-2 gap-y-1 text-2xl font-bold tabular-nums",
          isStreak ? "text-primary" : muted ? "text-muted-foreground" : "text-foreground"
        )}
      >
        {config.value(stats, plural)}
      </dd>
    </div>
  )
}

export async function ProfileStats({ stats }: Props) {
  const { t } = await getI18n()
  return (
    <SettingsSection
      description={t("Lifetime totals across courses, tests and practice.")}
      id="profile-stats"
      title={t("Stats")}
    >
      {stats ? (
        <dl className="grid grid-cols-2 gap-px overflow-hidden rounded-lg border border-border bg-border sm:grid-cols-4">
          {STAT_CONFIGS.map((cfg) => (
            <StatCell config={cfg} key={cfg.label} stats={stats} />
          ))}
        </dl>
      ) : (
        <p className="text-sm text-muted-foreground">{t("No stats yet — they appear after your first lesson or test.")}</p>
      )}
    </SettingsSection>
  )
}
