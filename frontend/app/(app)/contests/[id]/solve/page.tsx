import Link from "next/link";
import { notFound } from "next/navigation";
import { ArrowLeft, Code2 } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { PracticeWorkspace } from "@/components/courses/practice-workspace";
import { TopUserMenu } from "@/components/layout/top-user-menu";
import { ACCESS } from "@/lib/auth/permission-codes";
import { getCurrentUser } from "@/lib/server/auth";
import { getPracticeAccount } from "@/lib/server/coding-practice";
import { getContest, getContestProblems } from "@/lib/server/contests";
import { requireAnyPermission } from "@/lib/server/permissions";
import ROUTES from "@/lib/routes";

interface ContestSolvePageProps {
  params: Promise<{ id: string }>;
}

export async function generateMetadata({ params }: ContestSolvePageProps) {
  const { id } = await params;
  const contest = await getContest(id).catch(() => null);
  return { title: contest?.title ?? "Contest" };
}

export default async function ContestSolvePage({ params }: ContestSolvePageProps) {
  await requireAnyPermission(ACCESS.CONTESTS);
  const { id } = await params;
  const [contest, user, saved] = await Promise.all([getContest(id).catch(() => null), getCurrentUser(), getPracticeAccount()]);
  if (!contest || !user) notFound();
  const problems = await getContestProblems(id).catch(() => null);
  const back = (
    <Button asChild size="sm" variant="ghost">
      <Link href={ROUTES.contest(id)}>
        <ArrowLeft aria-hidden className="size-4" />
        {contest.title}
      </Link>
    </Button>
  );
  if (!problems?.length) {
    return (
      <div className="empty-state">
        <Code2 aria-hidden className="empty-state-icon" />
        <p className="text-sm">
          {contest.phase === "upcoming" ? "Problems open when the contest starts." : "Register for the contest to see its problems."}
        </p>
        {back}
      </div>
    );
  }
  return (
    <PracticeWorkspace
      account={<TopUserMenu user={user} />}
      contestId={id}
      lesson={null}
      menu={back}
      problems={problems}
      savedSettings={saved.settings}
      streak={saved.streak}
      userId={user.id}
    />
  );
}
