import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import { Breadcrumb } from "@/components/shared/breadcrumb";
import { SkillMonthsSwitch } from "@/components/shared/skill-months-switch";
import { SkillProgressReport } from "@/components/shared/skill-progress-report";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import { skillMonths, type SkillFilters } from "@/lib/orgs/reports";
import { getMySkills } from "@/lib/orgs/server";
import ROUTES from "@/lib/routes";
import { getMyPermissions } from "@/lib/server/permissions";

export const metadata: Metadata = {
  title: "My skill progress",
};

export default async function MySkillsPage({ searchParams }: { searchParams: Promise<Partial<SkillFilters>> }) {
  const [sp, myPerms] = await Promise.all([searchParams, getMyPermissions()]);
  if (!myPerms.includes(PERMISSIONS.PRACTICE.USE)) notFound();
  const filters: SkillFilters = { months: String(skillMonths(sp.months)), cursor: sp.cursor };
  const page = await getMySkills(filters);

  return (
    <div className="page-container space-y-6">
      <Breadcrumb items={[{ label: "Assessments", href: ROUTES.ASSESSMENTS }, { label: "My skill progress" }]} />
      <PageHeader description="How many of your answers were right for each skill, month by month. Months are in UTC." title="My skill progress">
        <SkillMonthsSwitch filters={filters} href={ROUTES.ASSESSMENTS_SKILLS} />
      </PageHeader>
      <SkillProgressReport filters={filters} href={ROUTES.ASSESSMENTS_SKILLS} page={page} />
    </div>
  );
}
