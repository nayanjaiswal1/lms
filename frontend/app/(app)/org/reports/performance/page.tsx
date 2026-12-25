import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import { ResponsiveTable } from "@nayanjaiswal1/kit/ui/responsive-table";
import { Breadcrumb } from "@/components/shared/breadcrumb";
import { TrendDaysSwitch } from "@/components/shared/trend-days-switch";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import { funnelPercent, trendDays } from "@/lib/orgs/reports";
import { getPerformance } from "@/lib/orgs/server";
import ROUTES from "@/lib/routes";
import { plainSummary } from "@/lib/seo";
import { getMyPermissions } from "@/lib/server/permissions";

export const metadata: Metadata = {
  title: "Top courses and hardest questions",
};

export default async function PerformancePage({ searchParams }: { searchParams: Promise<{ days?: string }> }) {
  const [{ days: rawDays }, myPerms] = await Promise.all([searchParams, getMyPermissions()]);
  if (!myPerms.includes(PERMISSIONS.ADMIN.VIEW_REPORTS)) notFound();
  const days = trendDays(rawDays);
  const report = await getPerformance(days);

  return (
    <div className="page-container space-y-6">
      <Breadcrumb items={[{ label: "Learner reports", href: ROUTES.ORG_REPORTS }, { label: "Top courses and hardest questions" }]} />
      <PageHeader description={`What learners joined and where they got stuck in the last ${days} days.`} title="Top courses and hardest questions">
        <TrendDaysSwitch days={days} href={ROUTES.ORG_REPORTS_PERFORMANCE} />
      </PageHeader>

      <section className="space-y-3">
        <h2 className="subsection-title">Courses with the most new learners</h2>
        {report.courses.length === 0 ? (
          <p className="text-sm text-muted-foreground">Nobody joined a course in this period.</p>
        ) : (
          <ResponsiveTable>
            <table className="w-full text-sm">
              <thead>
                <tr className="text-start text-muted-foreground">
                  <th className="py-2 pe-4 font-medium" scope="col">Course</th>
                  <th className="py-2 pe-4 font-medium" scope="col">New learners</th>
                  <th className="py-2 font-medium" scope="col">Finished so far</th>
                </tr>
              </thead>
              <tbody>
                {report.courses.map((c) => (
                  <tr className="border-t border-border tabular-nums" key={c.course_id}>
                    <td className="py-2 pe-4">
                      <Link className="font-medium hover:underline" href={ROUTES.orgReportsCourse(c.course_id)}>{c.title}</Link>
                    </td>
                    <td className="py-2 pe-4">{c.enrolled}</td>
                    <td className="py-2">{c.completed} ({funnelPercent(c.completed, c.enrolled)}%)</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </ResponsiveTable>
        )}
      </section>

      <section className="space-y-3">
        <h2 className="subsection-title">Questions the fewest learners got right</h2>
        {report.questions.length === 0 ? (
          <p className="text-sm text-muted-foreground">No question was tried by at least 5 learners in this period.</p>
        ) : (
          <ResponsiveTable>
            <table className="w-full text-sm">
              <thead>
                <tr className="text-start text-muted-foreground">
                  <th className="py-2 pe-4 font-medium" scope="col">Question</th>
                  <th className="py-2 pe-4 font-medium" scope="col">Learners who tried</th>
                  <th className="py-2 font-medium" scope="col">Got it right</th>
                </tr>
              </thead>
              <tbody>
                {report.questions.map((q) => (
                  <tr className="border-t border-border tabular-nums" key={q.question_id}>
                    <td className="py-2 pe-4 font-medium">{plainSummary(q.title) || q.title}</td>
                    <td className="py-2 pe-4">{q.tried}</td>
                    <td className="py-2">{q.solved} ({funnelPercent(q.solved, q.tried)}%)</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </ResponsiveTable>
        )}
      </section>
    </div>
  );
}
