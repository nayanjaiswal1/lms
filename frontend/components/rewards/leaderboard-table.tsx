"use client";

import { cn, getInitials } from "@/lib/utils";
import type { LeaderboardEntry, UserAchievement } from "@/lib/server/rewards";
import { useI18n } from "@/lib/i18n/context";
import Link from "next/link";
import ROUTES from "@/lib/routes";

interface LeaderboardTableProps {
  entries: LeaderboardEntry[];
  myUserID?: string;
  myRank?: number;
  myProgressPct?: number;
  myAchievements?: UserAchievement[];
}

function RankCell({ rank }: { rank: number }) {
  const { t } = useI18n();
  if (rank >= 1 && rank <= 3) {
    return (
      <span
        aria-label={t("Rank {rank}", { rank })}
        className="inline-flex h-7 w-7 items-center justify-center rounded-full bg-primary/10 text-sm font-semibold tabular-nums text-primary"
      >
        {rank}
      </span>
    );
  }
  return (
    <span className="w-7 text-center text-sm font-semibold tabular-nums text-muted-foreground">
      {rank}
    </span>
  );
}

function Avatar({ name, avatarUrl, isMe }: { name: string; avatarUrl?: string; isMe: boolean }) {
  const initials = getInitials(name);

  return (
    <span
      className={cn(
        "flex h-8 w-8 shrink-0 items-center justify-center overflow-hidden rounded-full text-xs font-semibold ",
        isMe && "ring-2 ring-primary/40",
      )}
    >
      {avatarUrl ? (
        // oxlint-disable-next-line @next/next/no-img-element
        <img alt={name} className="h-full w-full object-cover" loading="lazy" src={avatarUrl} />
      ) : (
        <span
          className={cn(
            "flex h-full w-full items-center justify-center",
            isMe ? "bg-primary/10 text-primary" : "bg-muted text-muted-foreground",
          )}
        >
          {initials || "?"}
        </span>
      )}
    </span>
  );
}

export function MyRewardSummary({
  progressPct,
  achievements,
}: {
  progressPct?: number;
  achievements?: UserAchievement[];
}) {
  const { t } = useI18n();
  if (progressPct === undefined && !achievements?.length) return null;

  return (
    <div className="flex flex-col gap-2 pt-1">
      {progressPct !== undefined && (
        <div className="progress-track h-1.5">
          <div className="progress-fill h-full transition-all duration-slow ease-smooth" style={
              { "--progress": `${Math.min(100, Math.max(0, progressPct))}%` } as React.CSSProperties
            }>
              <span className="sr-only">{t("{pct}% progress to next level", { pct: Math.round(progressPct) })}</span>
            </div>
        </div>
      )}
      {achievements && achievements.length > 0 && (
        <div className="flex flex-wrap gap-1.5">
          {achievements.slice(0, 5).map((a) => (
            <span
              className="rounded-full bg-muted px-2.5 py-0.5 text-xs"
              key={a.id}
              title={a.definition.description}
            >
              {a.definition.icon} {a.definition.name}
            </span>
          ))}
          {achievements.length > 5 && (
            <span className="rounded-full bg-muted px-2.5 py-0.5 text-xs text-muted-foreground">
              {t("+{count} more", { count: achievements.length - 5 })}
            </span>
          )}
        </div>
      )}
    </div>
  );
}

export function LeaderboardTable({
  entries,
  myUserID,
  myRank,
  myProgressPct,
  myAchievements,
}: LeaderboardTableProps) {
  const { t, intlLocale } = useI18n();
  if (entries.length === 0) {
    return (
      <div className="empty-state py-12">
        <p className="text-sm text-muted-foreground">{t("No entries yet. Be the first!")}</p>
      </div>
    );
  }

  const meInEntries = entries.some((e) => e.user_id === myUserID);

  return (
    <div className="flex flex-col gap-1">
      {entries.map((entry) => {
        const isMe = entry.user_id === myUserID;
        return (
          <div
            className={cn(
              "flex flex-col gap-2 rounded-lg px-3 py-2.5 transition-colors duration-fast",
              isMe ? "bg-primary/10" : "hover:bg-muted/50",
            )}
            key={entry.user_id}
          >
            <div className="flex items-center gap-3">
              <div className="flex w-8 shrink-0 items-center justify-center">
                <RankCell rank={entry.rank} />
              </div>

              <Avatar avatarUrl={entry.avatar_url} isMe={isMe} name={entry.name} />

              <div className="min-w-0 flex-1">
                <p className={cn("truncate text-sm font-medium", isMe && "text-primary")}>
                  {entry.profile_slug ? (
                    <Link className="hover:underline" href={ROUTES.publicProfile(entry.profile_slug)}>
                      {entry.name}
                    </Link>
                  ) : (
                    entry.name
                  )}
                  {isMe && (
                    <span className="ms-1.5 text-xs font-normal text-muted-foreground">{t("(you)")}</span>
                  )}
                </p>
                <p className="text-xs text-muted-foreground">
                  {entry.level_name} · {t("Lv.{level}", { level: entry.level })}
                </p>
              </div>

              <p className="text-sm font-semibold tabular-nums">
                {entry.total_xp.toLocaleString(intlLocale)}
                <span className="ms-1 text-xs font-normal text-muted-foreground">XP</span>
              </p>
            </div>

            {isMe && <MyRewardSummary achievements={myAchievements} progressPct={myProgressPct} />}
          </div>
        );
      })}

      {myRank !== undefined && myUserID && !meInEntries && (
        <div className="mt-1 flex flex-col gap-2 rounded-lg bg-primary/10 px-3 py-2.5">
          <div className="flex items-center gap-3">
            <div className="flex w-8 shrink-0 items-center justify-center">
              <span className="w-7 text-center text-sm font-semibold tabular-nums text-muted-foreground">
                {myRank}
              </span>
            </div>
            <span className="text-xs text-muted-foreground italic">{t("Your position")}</span>
          </div>
          <MyRewardSummary achievements={myAchievements} progressPct={myProgressPct} />
        </div>
      )}
    </div>
  );
}
