import Link from 'next/link'
import { CalendarDays, Code2, Flame, Pencil } from 'lucide-react'
import { ProfileAvatar } from '@/components/shared/profile-avatar'
import { XPProgressBar } from '@/components/rewards/xp-progress-bar'
import { Badge } from '@nayanjaiswal1/kit/ui/badge'
import { Button } from '@nayanjaiswal1/kit/ui/button'
import ROUTES from '@/lib/routes'
import type { Profile, ProfileOverview } from '@/lib/profile/types'
import type { MyRankResponse, UserRewardProfile } from '@/lib/server/rewards'
import { getI18n } from "@/lib/server/i18n"

interface Props {
  profile: Profile
  overview: ProfileOverview | null
  rewardProfile: UserRewardProfile | null
  rank: MyRankResponse | null
}

const SKILL_LEVEL_ORDER = ['advanced', 'intermediate', 'beginner'] as const
const SKILL_LEVEL_DOT: Record<(typeof SKILL_LEVEL_ORDER)[number], string> = {
  advanced:     'bg-primary',
  intermediate: 'bg-warning',
  beginner:     'bg-success',
}

export async function ProfileSummaryCard({ profile, overview, rewardProfile, rank }: Props) {
  const { t, rich, intlLocale } = await getI18n()
  const orderedSkills = SKILL_LEVEL_ORDER.flatMap((level) =>
    profile.skills.filter((s) => s.skill_level === level).map((s) => ({ ...s, level })),
  )

  return (
    <section aria-label={t("Profile summary")} className="card-base p-6 space-y-5">
      <div className="flex flex-col items-center text-center gap-3">
        <ProfileAvatar avatarUrl={profile.avatar_url} name={profile.name} size="md" />

        <div className="min-w-0 w-full">
          <h1 className="text-lg font-bold text-foreground truncate">{profile.name}</h1>
          {profile.display_name && (
            <p className="text-sm text-muted-foreground truncate">@{profile.display_name}</p>
          )}
          {rank && rank.rank > 0 && (
            <p className="text-sm text-muted-foreground mt-1">
              {rich("Rank {rank}", { rank: <span className="font-semibold text-foreground" key="rank">{rank.rank.toLocaleString(intlLocale)}</span> })}
            </p>
          )}
        </div>

        <Button asChild className="gap-1.5 w-full" size="sm">
          <Link href={ROUTES.settingsProfileTab("edit")}>
            <Pencil aria-hidden="true" size={14} />
            {t("Edit Profile")}
          </Link>
        </Button>
      </div>

      {rewardProfile && (
        <div className="pt-4 border-t border-border">
          <XPProgressBar level={rewardProfile.level} totalXP={rewardProfile.total_xp} />
        </div>
      )}

      {overview && (
        <div className="space-y-2.5 pt-4 border-t border-border">
          <p className="flex items-center gap-2 text-sm text-muted-foreground">
            <Code2 aria-hidden="true" size={16} />
            {t("Test questions solved")}
            <span className="ms-auto font-semibold text-foreground tabular-nums">{overview.solved_total}</span>
          </p>
          <p className="flex items-center gap-2 text-sm text-muted-foreground">
            <CalendarDays aria-hidden="true" size={16} />
            {t("Active days")}
            <span className="ms-auto font-semibold text-foreground tabular-nums">{overview.active_days}</span>
          </p>
          <p className="flex items-center gap-2 text-sm text-muted-foreground">
            <Flame aria-hidden="true" size={16} />
            {t("Max streak")}
            <span className="ms-auto font-semibold text-foreground tabular-nums">{overview.max_streak}</span>
          </p>
        </div>
      )}

      {orderedSkills.length > 0 && (
        <div className="flex flex-wrap gap-1.5 pt-4 border-t border-border">
          {orderedSkills.map((skill) => (
            <Badge className="gap-1.5" key={skill.id} variant="secondary">
              <span aria-hidden="true" className={`h-1.5 w-1.5 rounded-full ${SKILL_LEVEL_DOT[skill.level]}`} />
              {skill.skill_name}
            </Badge>
          ))}
        </div>
      )}
    </section>
  )
}
