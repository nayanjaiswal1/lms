import { Award, Trophy } from "lucide-react"
import { SettingsSection } from "@/components/profile/settings-section"
import { cn } from "@/lib/utils"
import type { Stats } from "@/lib/profile/types"
import { XPProgressBar } from "@/components/rewards/xp-progress-bar"
import { formatDate } from "@/lib/tickets/format"
import type { UserAchievement, UserRewardProfile } from "@/lib/server/rewards"
import { getI18n } from "@/lib/server/i18n"

interface Props {
  stats: Stats | null
  achievements: UserAchievement[] | null
  reward?: UserRewardProfile | null
}

const XP_REASON_LABEL: Record<string, string> = {
  module_completed: "Finished a lesson",
  course_completed: "Finished a course",
  quiz_passed: "Passed a quiz",
  quiz_perfect: "Perfect quiz score",
  problem_solved: "Solved a problem",
  streak_milestone: "Streak milestone",
}

function xpReasonLabel(reason: string): string {
  const known = XP_REASON_LABEL[reason]
  if (known) return known
  const words = reason.replace(/[_:.-]+/g, " ").trim()
  return words ? words.charAt(0).toUpperCase() + words.slice(1) : "XP earned"
}

async function XpSummary({ reward }: { reward: UserRewardProfile }) {
  const { t, text, intlLocale } = await getI18n()
  const recent = reward.recent_xp.slice(0, 5)
  return (
    <div className="mb-5 flex flex-col gap-3">
      <XPProgressBar level={reward.level} totalXP={reward.total_xp} />
      {recent.length > 0 && (
        <ul aria-label={t("Recent XP")} className="flex flex-col divide-y divide-border rounded-lg border border-border">
          {recent.map((e) => (
            <li className="flex items-center justify-between gap-3 px-3 py-2 text-sm" key={e.id}>
              <span className="min-w-0 truncate">{text(xpReasonLabel(e.reason))}</span>
              <span className="shrink-0 text-xs tabular-nums text-muted-foreground">
                +{e.xp_amount} XP · {formatDate(e.created_at, intlLocale)}
              </span>
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}

const TIER_RING: Record<UserAchievement["definition"]["badge_tier"], string> = {
  bronze:   "border-warning/40 bg-warning/10",
  silver:   "border-muted-foreground/40 bg-muted",
  gold:     "border-primary/40 bg-primary/10",
  platinum: "border-ai/40 bg-ai/10",
}

export async function AchievementsCard({ stats, achievements, reward }: Props) {
  const { t, text, plural } = await getI18n()
  const certCount = stats?.certificates_earned ?? 0
  const earned = achievements ?? []

  return (
    <SettingsSection
      action={
        <span className="inline-flex items-center gap-1.5 text-sm text-muted-foreground">
          <Award aria-hidden="true" className={cn("h-4 w-4", certCount > 0 && "text-primary")} />
          {plural({ one: "{count} certificate", other: "{count} certificates" }, certCount)}
        </span>
      }
      description={t("Your XP, level and badges. Certificates come from finishing a course and passing its final test.")}
      id="achievements"
      title={t("Achievements")}
    >
      {reward && <XpSummary reward={reward} />}
      {earned.length > 0 ? (
        <ul className="grid grid-cols-2 gap-3 sm:grid-cols-3">
          {earned.map((achievement) => (
            <li
              className={cn(
                "flex flex-col items-center gap-1.5 rounded-lg border p-4 text-center",
                TIER_RING[achievement.definition.badge_tier]
              )}
              key={achievement.id}
              title={achievement.definition.description}
            >
              <span aria-hidden="true" className="text-2xl">
                {achievement.definition.icon}
              </span>
              <p className="text-xs font-semibold leading-tight text-foreground">
                {achievement.definition.name}
              </p>
              <p className="text-xs capitalize text-muted-foreground">{text(achievement.definition.badge_tier)}</p>
            </li>
          ))}
        </ul>
      ) : (
        <div className="flex flex-col items-center gap-2 rounded-lg border border-dashed border-border px-4 py-8 text-center">
          <Trophy aria-hidden="true" className="h-6 w-6 text-muted-foreground" />
          <p className="text-sm font-medium text-foreground">{t("No badges yet")}</p>
          <p className="max-w-xs text-sm text-muted-foreground">
            {t("Solve problems, pass tests and complete courses to earn your first one.")}
          </p>
        </div>
      )}
    </SettingsSection>
  )
}
