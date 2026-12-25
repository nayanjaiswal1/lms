import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import { Breadcrumb } from "@/components/shared/breadcrumb";
import { SkillMonthsSwitch } from "@/components/shared/skill-months-switch";
import { SkillProgressReport } from "@/components/shared/skill-progress-report";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import { reportQuery, skillMonths, type SkillFilters } from "@/lib/orgs/reports";
import { getOrgSkills, getReportOptions } from "@/lib/orgs/server";
import ROUTES from "@/lib/routes";
import { getMyPermissions } from "@/lib/server/permissions";

import { GroupFilter } from "./group-filter";

export const metadata: Metadata = {
  title: "Skill progress",
};

export default async function SkillReportPage({ searchParams }: { searchParams: Promise<Partial<SkillFilters>> }) {
  const [sp, myPerms] = await Promise.all([searchParams, getMyPermissions()]);
  if (!myPerms.includes(PERMISSIONS.ADMIN.VIEW_REPORTS)) notFound();
  const filters: SkillFilters = { months: String(skillMonths(sp.months)), group_id: sp.group_id, user_id: sp.user_id, cursor: sp.cursor };
  const [page, options] = await Promise.all([getOrgSkills(filters), filters.user_id ? null : getReportOptions()]);
  const title = page.learner ? `Skill progress: ${page.learner}` : "Skill progress";

  return (
    <div className="page-container space-y-6">
      <Breadcrumb items={[{ label: "Learner reports", href: ROUTES.ORG_REPORTS }, { label: "Skill progress" }]} />
      <PageHeader description="Share of correct answers for each question tag, by month. Months are in UTC." title={title}>
        <SkillMonthsSwitch filters={filters} href={ROUTES.ORG_REPORTS_SKILLS} />
        {page.items.length > 0 && (
          <Button asChild size="sm" variant="outline">
            <a download href={`/api/org-reports/export${reportQuery({ ...filters, cursor: undefined })}&kind=skills`}>Export CSV</a>
          </Button>
        )}
      </PageHeader>
      {options && <GroupFilter groups={options.groups} />}
      <SkillProgressReport filters={filters} href={ROUTES.ORG_REPORTS_SKILLS} page={page} showLearners={!filters.user_id} />
    </div>
  );
}
