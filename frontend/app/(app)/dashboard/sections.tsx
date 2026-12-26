import { Calendar, ClipboardCheck } from "lucide-react";

import { LeaderboardTable, MyRewardSummary } from "@/components/rewards/leaderboard-table";
import { ScopeSelect } from "@/components/rewards/scope-select";
import type { LeaderboardScope } from "@/components/rewards/scope-tabs";
import { NextTopicCard } from "@/components/courses/next-topic-card";
import { AIConnectorNudge } from "@/components/settings/ai-connector-nudge";
import { DashboardEmptyState } from "./_components/empty-state";
import { assessmentHref, loadUpcoming } from "./_components/learner/learner-data";
import { DashboardSectionHeader } from "./_components/section-header";
import { DashboardUpcomingRow } from "./_components/upcoming-row";
import type { Translate } from "@/lib/i18n/translate";
import ROUTES from "@/lib/routes";
import { getNextTopic } from "@/lib/server/courses";
import { getMyRewardProfile, getLeaderboard } from "@/lib/server/rewards";
import { getMyGroups } from "@/lib/server/groups";
import { apiGet } from "@/lib/server/api";
import type { AssignedAssessment } from "@/lib/assessments/types";
import type { CalendarEvent } from "@/lib/calendar/types";
import { getI18n } from "@/lib/server/i18n";

const DASHBOARD_LEADERBOARD_SIZE = 5;

async function fetchLeaderboardPreview(scope: LeaderboardScope, scopeId?: string) {
  const leaderboard = await getLeaderboard(scope, scopeId, undefined, DASHBOARD_LEADERBOARD_SIZE, 0);

  return {
    entries: leaderboard?.entries ?? [],
    myRank: leaderboard?.me && leaderboard.me.rank > 0 ? leaderboard.me.rank : undefined,
  };
}

function startOfDay(d: Date): Date {
  const copy = new Date(d);
  copy.setHours(0, 0, 0, 0);
  return copy;
}

function formatEventTime(startsAt: string, allDay: boolean, { t, intlLocale }: Translate): string {
  const date = new Date(startsAt);
  const diffDays = Math.round((startOfDay(date).getTime() - startOfDay(new Date()).getTime()) / 86_400_000);
  const dayLabel =
    diffDays === 0
      ? t("Today")
      : diffDays === 1
        ? t("Tomorrow")
        : date.toLocaleDateString(intlLocale, { weekday: "short", month: "short", day: "numeric" });

  if (allDay) return dayLabel;
  return `${dayLabel} · ${date.toLocaleTimeString(intlLocale, { hour: "numeric", minute: "2-digit" })}`;
}

function formatGroupWindow(startsAt: string | null, endsAt: string | null, { t, intlLocale }: Translate): string {
  const fmt = (iso: string) => new Date(iso).toLocaleDateString(intlLocale, { month: "short", day: "numeric" });
  if (!endsAt) return startsAt ? t("Started {date}", { date: fmt(startsAt) }) : t("No dates set");

  const diffDays = Math.ceil((new Date(endsAt).getTime() - Date.now()) / (1000 * 60 * 60 * 24));
  if (diffDays < 0) return t("Ended {date}", { date: fmt(endsAt) });
  if (diffDays === 0) return t("Ends today");
  if (diffDays === 1) return t("Ends tomorrow");
  if (diffDays <= 14) return t("Ends in {count} days", { count: diffDays });
  return t("Ends {date}", { date: fmt(endsAt) });
}

function isPast(iso: string | null): boolean {
  return iso !== null && new Date(iso).getTime() < Date.now();
}

function formatDueDate(endsAt: string | null, { t, intlLocale }: Translate): string {
  if (!endsAt) return t("No due date");
  const date = new Date(endsAt);
  const now = new Date();
  const diffMs = date.getTime() - now.getTime();
  const diffDays = Math.ceil(diffMs / (1000 * 60 * 60 * 24));

  if (diffDays < 0) return t("Overdue");
  if (diffDays === 0) return t("Due today");
  if (diffDays === 1) return t("Due tomorrow");
  if (diffDays <= 7) return t("Due in {count} days", { count: diffDays });

  return t("Due {date}", { date: date.toLocaleDateString(intlLocale, { month: "short", day: "numeric" }) });
}

export async function AIConnectorNudgeSection() {
  const hasConnection = await apiGet<{ id: string }[] | null>("/api/mcp-connections")
    .then((c) => Boolean(c?.length))
    .catch(() => false);
  return <AIConnectorNudge hasConnection={hasConnection} />;
}

export async function UpcomingSection() {
  const { t } = await getI18n();
  const upcomingItems = await loadUpcoming();

  if (upcomingItems.length === 0) {
    return (
      <DashboardEmptyState
        compact
        icon={Calendar}
        message={t("Nothing due or on your calendar this week.")}
      />
    );
  }

  return (
    <div className="flex flex-col gap-3">
      {upcomingItems.map((item) =>
        item.kind === "assessment" ? (
          <AssessmentRow assessment={item.assessment} key={`a-${item.assessment.id}`} />
        ) : (
          <UpcomingEventRow event={item.event} key={`e-${item.event.id}`} />
        ),
      )}
    </div>
  );
}

interface StandingSectionProps {
  userId: string;
  scope?: string;
  scopeId?: string;
}

export async function StandingSection({ userId, scope, scopeId }: StandingSectionProps) {
  const [rewardProfile, myGroups, i18n] = await Promise.all([getMyRewardProfile(), getMyGroups(), getI18n()]);
  const { t } = i18n;

  const activeGroup =
    scope === "group" ? myGroups.find((g) => g.id === scopeId || g.parent_id === scopeId) : undefined;
  const standingScope: LeaderboardScope = activeGroup ? "group" : "global";
  const standingScopeId = activeGroup ? scopeId : undefined;
  const leaderboardPreview =
    myGroups.length > 0 ? await fetchLeaderboardPreview(standingScope, standingScopeId) : { entries: [], myRank: undefined };

  if (!rewardProfile && leaderboardPreview.entries.length === 0) return null;

  const seenIds = new Set<string>();
  const standingTabs = [
    { scope: "global" as const, label: t("Global") },
    ...myGroups.flatMap((g) => [
      { scope: "group" as const, label: g.name, scopeId: g.id },
      ...(g.parent_id ? [{ scope: "group" as const, label: g.parent_name ?? t("Group"), scopeId: g.parent_id }] : []),
    ]),
  ].filter((tab) => {
    if (!("scopeId" in tab)) return true;
    if (seenIds.has(tab.scopeId)) return false;
    seenIds.add(tab.scopeId);
    return true;
  });
  const standingHref = activeGroup
    ? `${ROUTES.LEADERBOARD}?scope=group&scope_id=${scopeId}`
    : ROUTES.LEADERBOARD;

  return (
    <section className="card-base flex flex-col gap-4 p-4">
      <DashboardSectionHeader
        link={{ href: standingHref, label: t("View all") }}
        size="subsection"
        title={t("Your standing")}
      />

      {myGroups.length > 0 && (
        <ScopeSelect activeScope={standingScope} activeScopeId={standingScopeId} options={standingTabs} />
      )}

      {activeGroup && (
        <p className="text-xs text-muted-foreground">{formatGroupWindow(activeGroup.starts_at, activeGroup.ends_at, i18n)}</p>
      )}

      {leaderboardPreview.entries.length > 0 ? (
        <LeaderboardTable
          entries={leaderboardPreview.entries}
          myAchievements={rewardProfile?.achievements}
          myProgressPct={rewardProfile && rewardProfile.level.max_xp !== -1 ? rewardProfile.level.progress_pct : undefined}
          myRank={leaderboardPreview.myRank}
          myUserID={userId}
        />
      ) : (
        rewardProfile && (
          <MyRewardSummary
            achievements={rewardProfile.achievements}
            progressPct={rewardProfile.level.max_xp !== -1 ? rewardProfile.level.progress_pct : undefined}
          />
        )
      )}
    </section>
  );
}

interface UpcomingEventRowProps {
  event: CalendarEvent;
}

async function UpcomingEventRow({ event }: UpcomingEventRowProps) {
  const i18n = await getI18n();
  return (
    <DashboardUpcomingRow
      href={`${ROUTES.CALENDAR}?event=${event.id}`}
      icon={Calendar}
      subtitle={formatEventTime(event.starts_at, event.all_day, i18n)}
      title={event.title}
    />
  );
}

interface AssessmentRowProps {
  assessment: AssignedAssessment;
}

async function AssessmentRow({ assessment }: AssessmentRowProps) {
  const i18n = await getI18n();
  const dueDateLabel = formatDueDate(assessment.ends_at, i18n);
  const isOverdue = isPast(assessment.ends_at);
  const attemptsLeft = assessment.max_attempts - assessment.attempts_used;

  return (
    <DashboardUpcomingRow
      href={assessmentHref(assessment)}
      icon={ClipboardCheck}
      subtitle={
        <>
          {dueDateLabel}
          {attemptsLeft > 0 && attemptsLeft < assessment.max_attempts && (
            <span className="ms-2 text-muted-foreground">
              · {i18n.plural({ one: "{count} attempt left", other: "{count} attempts left" }, attemptsLeft)}
            </span>
          )}
        </>
      }
      subtitleTone={isOverdue ? "destructive" : "muted"}
      title={assessment.title}
    />
  );
}

export async function NextTopicSection() {
  const topic = await getNextTopic();
  return <NextTopicCard initialTopic={topic} />;
}
