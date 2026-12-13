import type { Metadata } from "next";
import { redirect, notFound } from "next/navigation";
import Link from "next/link";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { fetchOrgJobs, fetchOrgJobStats } from "@/lib/jobs/server";
import { OrgJobsTable } from "@/app/(app)/org/settings/jobs/org-jobs-table";
import { JOBS_PAGE_SIZE, jobsToPage } from "@/lib/jobs/jobs-page";
import { getMyPermissions } from "@/lib/server/permissions";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import ROUTES from "@/lib/routes";
import { cn } from "@/lib/utils";
import { getCurrentOrgId } from "@/lib/server/claims";

export const metadata: Metadata = {
  title: "Jobs · Organization Settings",
};


const STATUS_TABS = [
  { label: "All",       value: undefined },
  { label: "Running",   value: "running" },
  { label: "Failed",    value: "failed" },
  { label: "Dead",      value: "dead" },
  { label: "Completed", value: "success" },
] as const;

export default async function JobsPage({
  searchParams,
}: {
  searchParams: Promise<{ status?: string; handler?: string }>;
}) {
  const myPerms = await getMyPermissions();
  if (!myPerms.includes(PERMISSIONS.ADMIN.MANAGE_ORG)) {
    notFound();
  }

  const orgId = await getCurrentOrgId();
  if (!orgId) redirect(ROUTES.ORG_SELECT);

  const { status, handler } = await searchParams;

  const [jobsPage, stats] = await Promise.all([
    fetchOrgJobs(orgId, { status, handler, limit: JOBS_PAGE_SIZE }),
    fetchOrgJobStats(orgId).catch(() => null),
  ]);

  const { jobs } = jobsPage;

  const handlerParam = handler ? `&handler=${encodeURIComponent(handler)}` : "";

  return (
    <div className="space-y-6">
      {stats && (
        <div className="card-base p-4 flex flex-wrap items-center gap-4 text-sm">
          <span className="text-muted-foreground">
            Running:{" "}
            <span className="font-semibold text-foreground">{stats.running}</span>
            <span className="text-muted-foreground"> / {stats.quota.max_concurrent} max</span>
          </span>
          <span className="text-muted-foreground">
            Queued:{" "}
            <span className="font-semibold text-foreground">{stats.queued}</span>
            <span className="text-muted-foreground"> / {stats.quota.max_queued} max</span>
          </span>
          <span className="text-muted-foreground">
            Failed: <span className="font-semibold text-destructive">{stats.failed}</span>
          </span>
          <span className="text-muted-foreground">
            Dead: <span className="font-semibold text-destructive">{stats.dead}</span>
          </span>
          <div className="ml-auto w-full sm:w-48">
            <div className="progress-track">
              <div
                className="progress-fill"
                style={{ "--progress": `${Math.min(100, (stats.running / stats.quota.max_concurrent) * 100)}%` } as React.CSSProperties}
              />
            </div>
          </div>
        </div>
      )}

      <div className="card-base p-6">
        <div className="page-header">
          <div>
            <h2 className="subsection-title text-foreground">Background Jobs</h2>
            <p className="text-sm text-muted-foreground">
              Monitor and manage scheduled and one-time background tasks for your organization.
            </p>
          </div>
          {handler && (
            <Badge variant="secondary">
              Handler: {handler}
            </Badge>
          )}
        </div>

        <div
          aria-label="Filter jobs by status"
          className="flex gap-2 overflow-x-auto pb-2 mb-6"
          role="tablist"
        >
          {STATUS_TABS.map((tab) => {
            const isActive = status === tab.value || (tab.value === undefined && !status);
            const href = tab.value
              ? `?status=${tab.value}${handlerParam}`
              : `?${handlerParam.slice(1)}`;
            return (
              <Link scroll={false}
                aria-selected={isActive}
                className={cn(
                  "flex-shrink-0 px-4 py-2 rounded-full text-sm font-medium transition-colors duration-[--duration-fast]",
                  isActive
                    ? "bg-primary text-primary-foreground"
                    : "bg-muted text-muted-foreground hover:text-foreground",
                )}
                href={href}
                key={tab.label}
                role="tab"
              >
                {tab.label}
              </Link>
            );
          })}
        </div>

        {jobs.length === 0 ? (
          <div className="empty-state py-12">
            <p className="text-sm text-muted-foreground">No jobs found for the selected filter.</p>
          </div>
        ) : (
          <OrgJobsTable filter={{ status, handler }} orgId={orgId} page={jobsToPage(jobsPage)} />
        )}
      </div>
    </div>
  );
}
