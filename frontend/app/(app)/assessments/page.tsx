import type { Metadata } from "next";
import { OFFSET_PAGE_SIZE, offsetPage } from "@nayanjaiswal1/kit/lib/pagination";
import { loadMoreAssessmentsAction } from "./actions";
import Link from "next/link";
import { ClipboardCheck, Plus } from "lucide-react";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { getAssessments, getOrgAnalytics } from "@/lib/assessments/server";
import { getGroups } from "@/lib/server/groups";
import { getMyPermissions } from "@/lib/server/permissions";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import { AssessmentList } from "@/app/(app)/assessments/assessment-list";
import ROUTES from "@/lib/routes";
import { StudentAssessmentsView } from "@/app/(app)/assessments/student-assessments-view";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";

export async function generateMetadata(): Promise<Metadata> {
  const canManage = await canManageAssessments();
  return {
    title: "Assessments",
    description: canManage ? "Author, publish, and assign assessments." : "Your assigned tests and results.",
  };
}

async function canManageAssessments(): Promise<boolean> {
  const permissions = await getMyPermissions();
  return permissions.includes(PERMISSIONS.ASSESSMENTS.CREATE);
}

interface AssessmentsPageProps {
  searchParams: Promise<{ search?: string }>;
}

export default async function AssessmentsPage({ searchParams }: AssessmentsPageProps) {
  const canManage = await canManageAssessments();
  return canManage ? <StaffAssessmentsView searchParams={searchParams} /> : <StudentAssessmentsView />;
}

async function StaffAssessmentsView({ searchParams }: AssessmentsPageProps) {
  const { search } = await searchParams;
  const query = search?.trim() ?? "";
  const qs = query ? `&search=${encodeURIComponent(query)}` : "";

  const permissions = await getMyPermissions();
  const has = (...codes: string[]) => codes.some((c) => permissions.includes(c));
  const [assessments, org, groups] = await Promise.all([
    getAssessments(`?limit=${OFFSET_PAGE_SIZE}${qs}`),
    has(PERMISSIONS.ASSESSMENTS.VIEW_RESULTS) ? getOrgAnalytics() : null,
    has(PERMISSIONS.ASSESSMENTS.VIEW_RESULTS, PERMISSIONS.ASSESSMENTS.MANAGE_BATCHES) ? getGroups() : [],
  ]);

  return (
    <div className="page-container">
      <PageHeader
        title="Assessments"
        description={<p className="page-description">
            {org
              ? `${org.total_assessments} assessments · ${org.total_attempts} attempts · ${Math.round(org.avg_pass_rate)}% avg pass rate`
              : `${assessments.length}${assessments.length === OFFSET_PAGE_SIZE ? "+" : ""} assessments`}
          </p>}>
        <Button asChild variant="outline">
          <Link href={ROUTES.ASSESSMENTS_MINE}>My tests</Link>
        </Button>
        <Button asChild>
          <Link href={ROUTES.ASSESSMENT_NEW}>
            <Plus /> New assessment
          </Link>
        </Button>
      </PageHeader>

      {assessments.length === 0 && !query ? (
        <div className="empty-state mt-10">
          <ClipboardCheck aria-hidden className="h-10 w-10 text-muted-foreground" />
          <p className="mt-3 font-medium">No assessments yet</p>
          <p className="text-sm text-muted-foreground">Create one, add questions from your bank, then assign it.</p>
        </div>
      ) : (
        <div className="mt-8">
          <AssessmentList loadMore={loadMoreAssessmentsAction.bind(null, query)} page={offsetPage(assessments)} targetGroups={groups} />
        </div>
      )}
    </div>
  );
}
