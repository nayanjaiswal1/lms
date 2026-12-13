import Link from "next/link";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { pauseOrgJobsAction } from "@/app/platform/jobs/actions";
import ROUTES from "@/lib/routes";
import { PLATFORM_JOBS_ORG_FILTER, type JobCounts, type OrgJobStats } from "@/lib/jobs/types";
import { ResponsiveTable } from "@nayanjaiswal1/kit/ui/responsive-table";

interface Props {
  orgs: OrgJobStats[];
  platform: JobCounts;
  activeOrgId?: string;
}

function rowClass(active: boolean): string {
  return `whitespace-nowrap border-b border-border last:border-0 transition-colors ${active ? "bg-accent/40" : "hover:bg-muted/50"}`;
}

function ProblemCount({ count, orgFilter, status }: { count: number; orgFilter: string; status: "failed" | "dead" }) {
  if (count === 0) return <span className="text-muted-foreground">{count}</span>;
  return (
    <Link
      className="text-destructive font-medium hover:underline"
      href={`${ROUTES.PLATFORM_JOBS}?org_id=${encodeURIComponent(orgFilter)}&status=${status}`}
    >
      {count}
    </Link>
  );
}

function RunningCount({ count }: { count: number }) {
  return <span className={count > 0 ? "text-primary font-medium" : "text-muted-foreground"}>{count}</span>;
}

export function OrgStatsTable({ orgs, platform, activeOrgId }: Props) {
  return (
    <div className="flex flex-col gap-2">
      <p className="text-xs text-muted-foreground">
        Current totals. Each row counts exactly the jobs its links list; platform jobs belong to no organization.
      </p>
      <ResponsiveTable>
        <table className="w-full text-sm">
          <thead>
            <tr className="whitespace-nowrap border-b border-border text-left text-muted-foreground">
              <th className="pb-2 pr-6 font-medium">Organization</th>
              <th className="pb-2 pr-4 font-medium">Running</th>
              <th className="pb-2 pr-4 font-medium">Queued</th>
              <th className="pb-2 pr-4 font-medium">Failed</th>
              <th className="pb-2 pr-4 font-medium">Dead</th>
              <th className="pb-2 pr-4 font-medium">Quota (concurrent / queued)</th>
              <th className="pb-2 font-medium">Actions</th>
            </tr>
          </thead>
          <tbody>
            <tr className={rowClass(activeOrgId === PLATFORM_JOBS_ORG_FILTER)}>
              <td className="py-3 pr-6">
                <Link className="font-medium hover:underline" href={`${ROUTES.PLATFORM_JOBS}?org_id=${PLATFORM_JOBS_ORG_FILTER}`}>
                  Platform jobs
                </Link>
              </td>
              <td className="py-3 pr-4"><RunningCount count={platform.running} /></td>
              <td className="py-3 pr-4">{platform.queued}</td>
              <td className="py-3 pr-4"><ProblemCount count={platform.failed} orgFilter={PLATFORM_JOBS_ORG_FILTER} status="failed" /></td>
              <td className="py-3 pr-4"><ProblemCount count={platform.dead} orgFilter={PLATFORM_JOBS_ORG_FILTER} status="dead" /></td>
              <td className="py-3 pr-4 text-muted-foreground">No quota</td>
              <td className="py-3" />
            </tr>
            {orgs.map((org) => (
              <tr className={rowClass(activeOrgId === org.org_id)} key={org.org_id}>
                <td className="py-3 pr-6">
                  <Link
                    className="font-medium hover:underline"
                    href={`${ROUTES.PLATFORM_JOBS}?org_id=${org.org_id}`}
                  >
                    {org.org_name}
                  </Link>
                </td>
                <td className="py-3 pr-4"><RunningCount count={org.running} /></td>
                <td className="py-3 pr-4">{org.queued}</td>
                <td className="py-3 pr-4"><ProblemCount count={org.failed} orgFilter={org.org_id} status="failed" /></td>
                <td className="py-3 pr-4"><ProblemCount count={org.dead} orgFilter={org.org_id} status="dead" /></td>
                <td className="py-3 pr-4 text-muted-foreground">
                  {org.quota.max_concurrent} / {org.quota.max_queued}
                  <Link
                    className="ml-3 text-sm text-primary hover:underline"
                    href={ROUTES.platformOrgQuotas(org.org_id)}
                  >
                    Edit
                  </Link>
                </td>
                <td className="py-3">
                  {(org.queued > 0 || org.running === 0) && (
                    <form action={pauseOrgJobsAction.bind(null, org.org_id)}>
                      <Button
                        className="text-destructive hover:text-destructive h-7 px-2"
                        size="sm"
                        type="submit"
                        variant="ghost"
                      >
                        Pause All
                      </Button>
                    </form>
                  )}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </ResponsiveTable>
    </div>
  );
}
