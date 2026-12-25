import { notFound, redirect } from "next/navigation";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import { ContestFormLoader } from "@/components/contests/contest-form-loader";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import { getContest } from "@/lib/server/contests";
import { requireAnyPermission } from "@/lib/server/permissions";
import ROUTES from "@/lib/routes";

interface EditContestPageProps {
  params: Promise<{ id: string }>;
}

export async function generateMetadata({ params }: EditContestPageProps) {
  const { id } = await params;
  const contest = await getContest(id).catch(() => null);
  return { title: contest ? `Edit ${contest.title}` : "Contest" };
}

export default async function EditContestPage({ params }: EditContestPageProps) {
  await requireAnyPermission([PERMISSIONS.CONTESTS.MANAGE]);
  const { id } = await params;
  const contest = await getContest(id).catch(() => null);
  if (!contest) notFound();
  if (contest.phase === "running" || contest.phase === "ended") redirect(ROUTES.contest(id));
  return (
    <div className="page-container-sm space-y-6">
      <PageHeader description="Changes are allowed until the contest starts." title={`Edit ${contest.title}`} />
      <ContestFormLoader contest={contest} />
    </div>
  );
}
