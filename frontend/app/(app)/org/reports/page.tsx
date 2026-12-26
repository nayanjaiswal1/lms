import { formatDate } from "@/lib/tickets/format";
import type { Metadata } from "next";
import Link from "next/link";

import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { ResponsiveTable } from "@nayanjaiswal1/kit/ui/responsive-table";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import { formatMinutes, reportQuery, type ReportFilters } from "@/lib/orgs/reports";
import { getLearnerReport, getReportOptions } from "@/lib/orgs/server";
import ROUTES from "@/lib/routes";
import { getMyPermissions, permissionDenied } from "@/lib/server/permissions";

import { ReportsFilters } from "./reports-filters";

export const dynamic = "force-dynamic";

export const metadata: Metadata = {
  title: "Learner reports",
};

type SearchParams = Promise<Record<string, string | string[] | undefined>>;

const one = (v: string | string[] | undefined) => (typeof v === "string" && v ? v : undefined);

export default async function LearnerReportsPage({ searchParams }: { searchParams: SearchParams }) {
  const myPerms = await getMyPermissions();
  if (!myPerms.includes(PERMISSIONS.ADMIN.VIEW_REPORTS)) permissionDenied();

  const sp = await searchParams;
  const filters: ReportFilters = {
    group_id: one(sp.group_id),
    course_id: one(sp.course_id),
    from: one(sp.from),
    to: one(sp.to),
    cursor: one(sp.cursor),
  };
  const badRange = !!filters.from && !!filters.to && filters.from > filters.to;
  const [options, page] = await Promise.all([
    getReportOptions(),
    badRange ? { items: [], next_cursor: null } : getLearnerReport(filters),
  ]);
  const nextHref = page.next_cursor
    ? `${ROUTES.ORG_REPORTS}${reportQuery({ ...filters, cursor: page.next_cursor })}`
    : null;

  return (
    <div className="page-container space-y-6">
      <PageHeader
        description="Progress, scores and activity for every learner in your organization."
        title="Learner reports"
      >
        <Button asChild variant="outline">
          <Link href={ROUTES.ORG_REPORTS_ENGAGEMENT}>Activity and revenue</Link>
        </Button>
        <Button asChild variant="outline">
          <Link href={`${ROUTES.ORG_REPORTS_SKILLS}${reportQuery({ group_id: filters.group_id })}`}>Skill progress</Link>
        </Button>
        <Button asChild variant="outline">
          <Link href={ROUTES.ORG_REPORTS_PERFORMANCE}>Course performance</Link>
        </Button>
        {filters.course_id && (
          <Button asChild variant="outline">
            <Link href={ROUTES.orgReportsCourse(filters.course_id)}>Course funnel</Link>
          </Button>
        )}
      </PageHeader>

      <ReportsFilters options={options} />

      {page.items.length === 0 ? (
        <div className="empty-state py-12">
          <p className="text-sm text-muted-foreground">{badRange ? "“Active from” is after “Active to”. Change one of the dates." : "No learners match these filters."}</p>
        </div>
      ) : (
        <ResponsiveTable>
          <table className="w-full text-sm">
            <thead>
              <tr className="text-start text-muted-foreground">
                <th className="py-2 pe-4 font-medium">Learner</th>
                <th className="py-2 pe-4 font-medium">Groups</th>
                <th className="py-2 pe-4 font-medium">Courses</th>
                <th className="py-2 pe-4 font-medium">Complete</th>
                <th className="py-2 pe-4 font-medium">Last active</th>
                <th className="py-2 pe-4 font-medium">Best score</th>
                <th className="py-2 font-medium">Assessment time</th>
              </tr>
            </thead>
            <tbody>
              {page.items.map((r) => (
                <tr className="border-t border-border" key={r.user_id}>
                  <td className="py-2 pe-4">
                    <Link className="font-medium text-foreground hover:underline" href={`${ROUTES.ORG_REPORTS_SKILLS}${reportQuery({ user_id: r.user_id })}`}>
                      {r.name}
                    </Link>
                    <div className="text-xs text-muted-foreground">{r.email}</div>
                  </td>
                  <td className="py-2 pe-4">{r.groups.length ? r.groups.join(", ") : "—"}</td>
                  <td className="py-2 pe-4 tabular-nums">{r.enrolled_courses}</td>
                  <td className="py-2 pe-4 tabular-nums">{r.percent_complete}%</td>
                  <td className="py-2 pe-4">
                    {r.last_active_at ? formatDate(r.last_active_at) : "Never"}
                  </td>
                  <td className="py-2 pe-4 tabular-nums">
                    {r.best_score_percent === null ? "—" : `${Math.round(r.best_score_percent)}%`}
                  </td>
                  <td className="py-2 tabular-nums">{formatMinutes(r.assessment_seconds)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </ResponsiveTable>
      )}

      {nextHref && (
        <Button asChild className="self-start" variant="outline">
          <Link href={nextHref}>Next page</Link>
        </Button>
      )}
    </div>
  );
}
