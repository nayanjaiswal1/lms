import { requireAnyPermission } from "@/lib/server/permissions";
import { ACCESS } from "@/lib/auth/permission-codes";
import type { Metadata } from "next";
import { redirect } from "next/navigation";
import { Trophy } from "lucide-react";

import { LeaderboardTable } from "@/components/rewards/leaderboard-table";
import { ScopeTabs } from "@/components/rewards/scope-tabs";
import type { LeaderboardScope } from "@/components/rewards/scope-tabs";
import { PeriodTabs } from "@/components/rewards/period-tabs";
import { LeaderboardGroupPicker } from "@/components/groups/leaderboard-group-picker";
import { getCurrentUser } from "@/lib/server/auth";
import { getLeaderboard, getMyRank } from "@/lib/server/rewards";
import { getGroups, buildGroupTree } from "@/lib/server/groups";
import ROUTES from "@/lib/routes";

export const metadata: Metadata = {
  title: "Leaderboard",
  description: "See how you rank against your peers on MindForge.",
};

interface LeaderboardPageProps {
  searchParams: Promise<{
    scope?: string;
    scope_id?: string;
    feature_type?: string;
    period?: string;
  }>;
}

const VALID_SCOPES = new Set<LeaderboardScope>(["global", "org", "group", "course", "feature"]);

function sanitizeScope(raw?: string): LeaderboardScope {
  if (raw && VALID_SCOPES.has(raw as LeaderboardScope)) return raw as LeaderboardScope;
  return "global";
}

export default async function LeaderboardPage({ searchParams }: LeaderboardPageProps) {
  await requireAnyPermission([...ACCESS.PRACTICE]);
  const user = await getCurrentUser();
  if (!user) redirect(ROUTES.LOGIN);

  const params = await searchParams;
  const scope = sanitizeScope(params.scope);
  const scopeId = params.scope_id;
  const featureType = params.feature_type;
  const periodScoped = scope === "global" || scope === "org";
  const period = periodScoped && (params.period === "week" || params.period === "month") ? params.period : undefined;

  const [leaderboardData, myRankResult, groups] = await Promise.all([
    getLeaderboard(scope, scopeId, featureType, 50, 0, period),
    period ? Promise.resolve(null) : getMyRank(scope, scopeId, featureType),
    getGroups().catch(() => []),
  ]);

  const entries = leaderboardData?.entries ?? [];
  const myRankData = period
    ? leaderboardData?.me && { ...leaderboardData.me, scope }
    : myRankResult;
  const groupTree = buildGroupTree(groups);
  const activeGroup = scope === "group" ? groups.find((g) => g.id === scopeId) : undefined;

  const tabs = [
    { scope: "global" as LeaderboardScope, label: "Global" },
    { scope: "org" as LeaderboardScope, label: "My Org" },
    ...(activeGroup
      ? [{ scope: "group" as LeaderboardScope, label: activeGroup.name, scopeId: activeGroup.id }]
      : []),
    ...(scopeId && scope === "course"
      ? [{ scope: "course" as LeaderboardScope, label: "This Course", scopeId }]
      : []),
    ...(scopeId && scope === "feature" && featureType === "problems"
      ? [{ scope: "feature" as LeaderboardScope, label: "Problems", scopeId, featureType: "problems" }]
      : []),
    ...(scopeId && scope === "feature" && featureType === "quizzes"
      ? [{ scope: "feature" as LeaderboardScope, label: "Quizzes", scopeId, featureType: "quizzes" }]
      : []),
  ];

  return (
    <div className="page-container">
      <div className="mb-8 flex flex-col gap-2">
        <div className="flex items-center gap-3">
          <span className="flex h-10 w-10 items-center justify-center rounded-xl bg-primary/10">
            <Trophy aria-hidden className="h-5 w-5 text-primary" />
          </span>
          <h1>Leaderboard</h1>
        </div>
        <p className="text-muted-foreground">
          Rankings update in real time as learners earn XP.
        </p>
      </div>

      {myRankData && myRankData.rank > 0 && (
        <div className="mb-6 flex items-center gap-4 rounded-xl border border-border bg-primary/10 px-5 py-4">
          <div className="flex flex-col">
            <p className="text-xs text-muted-foreground">Your rank</p>
            <p className="text-2xl font-bold tabular-nums text-primary">#{myRankData.rank}</p>
          </div>
          <div className="h-8 w-px bg-border" />
          <div className="flex flex-col">
            <p className="text-xs text-muted-foreground">Your XP</p>
            <p className="text-2xl font-bold tabular-nums">{myRankData.xp.toLocaleString()}</p>
          </div>
        </div>
      )}

      <div className="mb-6">
        <ScopeTabs
          activeFeatureType={featureType}
          activeScope={scope}
          activeScopeId={scopeId}
          tabs={tabs}
        />
      </div>

      {periodScoped && (
        <div className="mb-6">
          <PeriodTabs active={period ?? "all"} />
        </div>
      )}

      {groupTree.length > 0 && (
        <div className="card-base mb-6 p-4">
          <h2 className="subsection-title mb-3">Browse by group</h2>
          <LeaderboardGroupPicker allGroups={groups} roots={groupTree} selectedId={activeGroup?.id} />
        </div>
      )}

      <LeaderboardTable
        entries={entries}
        myRank={myRankData && myRankData.rank > 0 ? myRankData.rank : undefined}
        myUserID={user.id}
      />
    </div>
  );
}
