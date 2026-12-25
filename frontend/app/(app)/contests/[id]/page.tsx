import { notFound } from "next/navigation";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import { ContestActions } from "@/components/contests/contest-actions";
import { ContestLeaderboard } from "@/components/contests/contest-leaderboard";
import { ContestPhaseBadge } from "@/components/contests/contest-phase-badge";
import { ACCESS, PERMISSIONS } from "@/lib/auth/permission-codes";
import { CONTEST_SCORING_OPTIONS, formatContestTime, problemLetter } from "@/lib/contests/types";
import { getCurrentUser } from "@/lib/server/auth";
import { getContest, getContestBoard } from "@/lib/server/contests";
import { getMyPermissions, requireAnyPermission } from "@/lib/server/permissions";

interface ContestPageProps {
  params: Promise<{ id: string }>;
}

export async function generateMetadata({ params }: ContestPageProps) {
  const { id } = await params;
  const contest = await getContest(id).catch(() => null);
  return { title: contest?.title ?? "Contest" };
}

export default async function ContestPage({ params }: ContestPageProps) {
  await requireAnyPermission(ACCESS.CONTESTS);
  const { id } = await params;
  const [contest, perms, user] = await Promise.all([getContest(id).catch(() => null), getMyPermissions(), getCurrentUser()]);
  if (!contest) notFound();
  const canManage = perms.includes(PERMISSIONS.CONTESTS.MANAGE);
  const board = contest.phase === "running" || contest.phase === "ended" ? await getContestBoard(id) : null;
  const tz = user?.timezone ?? null;
  const scoring = CONTEST_SCORING_OPTIONS.find((o) => o.value === contest.scoring);

  return (
    <div className="page-container space-y-6">
      <PageHeader
        badge={<ContestPhaseBadge phase={contest.phase} />}
        description={`${formatContestTime(contest.starts_at, tz)} – ${formatContestTime(contest.ends_at, tz)} · ${contest.participants} registered`}
        title={contest.title}
      >
        <ContestActions canManage={canManage} contest={contest} />
      </PageHeader>
      <section className="card-base space-y-3 p-5">
        {contest.description && <p className="whitespace-pre-line text-sm">{contest.description}</p>}
        <p className="text-sm text-muted-foreground">
          {scoring?.label} scoring. {scoring?.description}
          {contest.freeze_minutes > 0 && ` The scoreboard freezes ${contest.freeze_minutes} minutes before the end.`}
          {contest.late_join ? " Late registration is open." : " Registration closes at the start."}
        </p>
        {contest.registered && contest.phase === "upcoming" && <p className="text-sm">You’re registered. Problems open at the start time.</p>}
      </section>
      <section className="space-y-3">
        <h2 className="section-title">Problems</h2>
        <ol className="list-stack">
          {contest.problems.map((p) => (
            <li className="flex items-center gap-3 text-sm" key={p.id}>
              <span className="w-6 font-semibold text-muted-foreground">{problemLetter(p.position)}</span>
              <span className="min-w-0 flex-1 truncate">{p.title ?? "Revealed at the start"}</span>
              {contest.scoring === "points" && <span className="tabular-nums text-muted-foreground">{p.points} pts</span>}
            </li>
          ))}
        </ol>
      </section>
      {board && (
        <section className="space-y-3">
          <h2 className="section-title">Leaderboard</h2>
          <ContestLeaderboard board={board} meId={user?.id ?? null} scoring={contest.scoring} />
        </section>
      )}
    </div>
  );
}
