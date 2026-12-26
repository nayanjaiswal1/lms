import type { Metadata } from "next";
import Link from "next/link";
import { requirePlatformOwner } from "@/lib/server/auth";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { fetchAdminJobs, fetchPlatformStats, fetchWorkerHealth } from "@/lib/jobs/admin-server";
import { WorkersClient } from "@/app/platform/jobs/workers-client";
import { OrgStatsTable } from "@/app/platform/jobs/org-stats-table";
import { JobsTable } from "@/app/platform/jobs/jobs-table";
import { JOBS_PAGE_SIZE, jobsToPage } from "@/lib/jobs/jobs-page";
import { PLATFORM_JOBS_ORG_FILTER } from "@/lib/jobs/types";
import ROUTES from "@/lib/routes";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";

interface PageProps {
  searchParams: Promise<{
    org_id?: string;
    status?: string;
    handler?: string;
  }>;
}

export const metadata: Metadata = { title: "Jobs · Platform" };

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
      limit:   JOBS_PAGE_SIZE,
    }),
  ]);

  const activeOrgName = params.org_id === PLATFORM_JOBS_ORG_FILTER
    ? "Platform jobs"
    : statsData.per_org.find((o) => o.org_id === params.org_id)?.org_name;

  return (
    <div className="page-container">
      <PageHeader title="Platform jobs" description="Monitor and manage background jobs across all organizations." />

      <section>
        <WorkersClient initialData={workerData} />
      </section>

      <section className="mt-8">
        <h2 className="section-title mb-4">Jobs by organization</h2>
        <OrgStatsTable activeOrgId={params.org_id} orgs={statsData.per_org} platform={statsData.platform} />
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
        <JobsTable canManage currentParams={params} page={jobsToPage(jobsData)} />
      </section>
    </div>
  );
}
