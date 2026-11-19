import Link from "next/link";
import { requirePlatformOwner } from "@/lib/server/auth";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { fetchAdminJobs, fetchPlatformStats, fetchWorkerHealth } from "@/lib/jobs/admin-server";
import { WorkersClient } from "@/app/platform/jobs/workers-client";
import { OrgStatsTable } from "@/app/platform/jobs/org-stats-table";
import { JobsTable } from "@/app/platform/jobs/jobs-table";
import ROUTES from "@/lib/routes";
import { PageHeader } from "@/components/shared/page-header";

interface PageProps {
  searchParams: Promise<{
    org_id?: string;
    status?: string;
    handler?: string;
    after?: string;
  }>;
}

export default async function PlatformJobsPage({ searchParams }: PageProps) {
  await requirePlatformOwner();
  const params = await searchParams;

  const [statsData, workerData, jobsData] = await Promise.all([
    fetchPlatformStats(),
    fetchWorkerHealth(),
    fetchAdminJobs({
      org_id:  params.org_id,
      status:  params.status,
      handler: params.handler,
      after:   params.after,
      limit:   50,
    }),
  ]);

  const activeOrgName = statsData.per_org.find(
    (o) => o.org_id === params.org_id,
  )?.org_name;

  return (
    <div className="page-container">
      <PageHeader title="Platform Jobs" description="Monitor and manage background jobs across all organisations." />

      <section className="mt-8">
        <h2 className="section-title mb-1">Worker Health</h2>
        <p className="mb-4 text-sm text-muted-foreground">Live view of all job worker instances. Updates every 15 seconds.</p>
        <WorkersClient initialData={workerData} />
      </section>

      <section className="mt-8">
        <h2 className="section-title mb-4">Organisation Stats</h2>
        <OrgStatsTable activeOrgId={params.org_id} orgs={statsData.per_org} />
      </section>

      <section className="mt-8">
        <div className="flex flex-wrap items-center gap-3 mb-4">
          <h2 className="section-title">Jobs</h2>
          {activeOrgName && (
            <Badge variant="secondary">Org: {activeOrgName}</Badge>
          )}
          {params.handler && (
            <Badge variant="secondary">Handler: {params.handler}</Badge>
          )}
          {(params.org_id ?? params.status ?? params.handler) && (
            <Button asChild size="sm" variant="ghost">
              <Link href={ROUTES.PLATFORM_JOBS}>Clear filters</Link>
            </Button>
          )}
        </div>
        <JobsTable
          canManage
          currentParams={params}
          jobs={jobsData.jobs}
          nextCursor={jobsData.next_cursor}
        />
      </section>
    </div>
  );
}
