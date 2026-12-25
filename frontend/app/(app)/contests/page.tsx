import Link from "next/link";
import { Plus, Trophy } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import { ContestPhaseBadge } from "@/components/contests/contest-phase-badge";
import { ACCESS, PERMISSIONS } from "@/lib/auth/permission-codes";
import { formatContestTime } from "@/lib/contests/types";
import { getCurrentUser } from "@/lib/server/auth";
import { getContests } from "@/lib/server/contests";
import { getMyPermissions, requireAnyPermission } from "@/lib/server/permissions";
import ROUTES from "@/lib/routes";

interface ContestsPageProps {
  searchParams: Promise<{ cursor?: string }>;
}

export const metadata = { title: "Contests" };

export default async function ContestsPage({ searchParams }: ContestsPageProps) {
  await requireAnyPermission(ACCESS.CONTESTS);
  const { cursor } = await searchParams;
  const [page, perms, user] = await Promise.all([getContests(cursor), getMyPermissions(), getCurrentUser()]);
  const canManage = perms.includes(PERMISSIONS.CONTESTS.MANAGE);
  const tz = user?.timezone ?? null;

  return (
    <div className="page-container space-y-6">
      <PageHeader
        description="Solve a set of problems against the clock and climb the leaderboard. The winner earns the Contest Winner badge."
        title="Contests"
      >
        {canManage && (
          <Button asChild>
            <Link href={ROUTES.CONTEST_NEW}>
              <Plus aria-hidden className="size-4" />
              New contest
            </Link>
          </Button>
        )}
      </PageHeader>
      {page.items.length === 0 ? (
        <div className="empty-state">
          <Trophy aria-hidden className="empty-state-icon" />
          <p className="text-sm">{canManage ? "No contests yet. Create one from your course problems." : "No contests yet. Check back soon."}</p>
        </div>
      ) : (
        <ul className="list-stack">
          {page.items.map((c) => (
            <li key={c.id}>
              <Link className="card-interactive flex flex-wrap items-center gap-3 p-4" href={ROUTES.contest(c.id)}>
                <div className="min-w-0 flex-1">
                  <p className="truncate font-medium">{c.title}</p>
                  <p className="text-xs text-muted-foreground">
                    {formatContestTime(c.starts_at, tz)} – {formatContestTime(c.ends_at, tz)} · {c.problems.length} problems · {c.participants} registered
                  </p>
                </div>
                {c.registered && <span className="text-xs text-muted-foreground">Registered</span>}
                <ContestPhaseBadge phase={c.phase} />
              </Link>
            </li>
          ))}
        </ul>
      )}
      {page.next_cursor && (
        <Button asChild className="self-start" variant="outline">
          <Link href={`${ROUTES.CONTESTS}?cursor=${encodeURIComponent(page.next_cursor)}`}>Older contests</Link>
        </Button>
      )}
    </div>
  );
}
