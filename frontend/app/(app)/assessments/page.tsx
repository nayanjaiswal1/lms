import type { Metadata } from "next";
import { OFFSET_PAGE_SIZE, offsetPage } from "@nayanjaiswal1/kit/lib/pagination";
import { loadMoreAssessmentsAction } from "./actions";
import type { ReactNode } from "react";
import Link from "next/link";
import { ClipboardCheck, Clock, Loader2, Plus, Target, Trophy } from "lucide-react";

import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { getMyAssessments, getMyAnalytics, getAssessments, getOrgAnalytics } from "@/lib/assessments/server";
import { getGroups } from "@/lib/server/groups";
import { getMyPermissions } from "@/lib/server/permissions";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import { AssessmentList } from "@/app/(app)/assessments/assessment-list";
import ROUTES from "@/lib/routes";
import type { AssignedAssessment } from "@/lib/assessments/types";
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

function cta(a: AssignedAssessment) {
  if (a.active_attempt_id) {
    return { label: "Resume", href: ROUTES.assessmentTake(a.id), variant: "default" as const };
  }
  if (a.evaluating_attempt_id) {
    return { label: "View progress", href: ROUTES.assessmentResult(a.evaluating_attempt_id), variant: "outline" as const };
  }
  if (a.attempts_used < a.max_attempts) {
    const label = a.attempts_used === 0 ? "Start" : "Retake";
    return { label, href: ROUTES.assessmentTake(a.id), variant: "default" as const };
  }
  return null;
}

async function StudentAssessmentsView() {
  const [assessments, analytics] = await Promise.all([getMyAssessments(), getMyAnalytics()]);

  return (
    <div className="page-container">
      <PageHeader title="Assessments" description="Tests assigned to you across your courses and groups." />

      <section className="grid-stats mt-4 grid gap-4">
        <Stat icon={<ClipboardCheck className="h-5 w-5 text-primary" />} label="Completed" value={String(analytics.completed)} />
        <Stat icon={<Trophy className="h-5 w-5 text-primary" />} label="Passed" value={String(analytics.passed)} />
        <Stat icon={<Target className="h-5 w-5 text-primary" />} label="Avg score" value={`${Math.round(analytics.avg_percentage)}%`} />
        <Stat icon={<Clock className="h-5 w-5 text-primary" />} label="Time spent" value={`${Math.round(analytics.total_time_sec / 60)}m`} />
      </section>

      {(analytics.recent ?? []).length > 0 && (
        <section className="mt-8">
          <h2 className="section-title">Recent results</h2>
          <p className="mt-1 text-sm text-muted-foreground">Includes quizzes you took inside your courses.</p>
          <ul className="stack-sm mt-3">
            {(analytics.recent ?? []).map((r) => (
              <li key={r.attempt_id}>
                <Link className="card-base card-interactive flex items-center justify-between gap-3 p-4 no-underline hover:no-underline" href={ROUTES.assessmentResult(r.attempt_id)}>
                  <span className="min-w-0 truncate font-medium text-foreground">{r.title}</span>
                  <span className="flex shrink-0 items-center gap-2 text-sm text-muted-foreground">
                    {Math.round(r.percentage)}%
                    <Badge variant={r.passed ? "secondary" : "outline"}>{r.passed ? "Passed" : "Not passed"}</Badge>
                  </span>
                </Link>
              </li>
            ))}
          </ul>
        </section>
      )}

      {assessments.length === 0 ? (
        <div className="empty-state mt-10">
          <ClipboardCheck aria-hidden className="h-10 w-10 text-muted-foreground" />
          <p className="mt-3 font-medium">No assessments assigned yet</p>
          <p className="text-sm text-muted-foreground">Assigned tests will appear here when your mentor schedules them. The figures above also count quizzes inside your courses.</p>
        </div>
      ) : (
        <section className="card-grid mt-8">
          {assessments.map((a) => {
            const action = cta(a);
            return (
              <article className="card-base flex flex-col gap-4 p-6" key={a.id}>
                <div className="flex items-start justify-between gap-2">
                  <h3 className="text-base font-semibold">{a.title}</h3>
                  <Badge variant="secondary">{a.type}</Badge>
                </div>
                {a.description && <p className="line-clamp-2 text-sm text-muted-foreground">{a.description}</p>}

                <div className="flex flex-wrap gap-x-4 gap-y-1 text-xs text-muted-foreground">
                  <span>{a.duration_minutes} min</span>
                  <span>{a.question_count} questions</span>
                  <span>Pass {a.pass_percentage}%</span>
                  <span>
                    Attempt {a.attempts_used}/
                    {a.max_attempts >= 100 ? "∞" : a.max_attempts}
                  </span>
                </div>

                {a.evaluating_attempt_id && (
                  <div className="ai-surface flex items-center gap-2 rounded-md px-3 py-2">
                    <Loader2 aria-hidden className="h-3.5 w-3.5 animate-spin text-ai" />
                    <span className="text-sm font-medium text-ai">AI is reviewing your answers…</span>
                  </div>
                )}

                {a.best_percentage !== null && !a.evaluating_attempt_id && (
                  <p className="text-sm">
                    Best:{" "}
                    <span className={a.best_passed ? "font-semibold text-ai" : "font-semibold text-destructive"}>
                      {Math.round(a.best_percentage)}% {a.best_passed ? "· Passed" : "· Not passed"}
                    </span>
                  </p>
                )}

                <div className="mt-auto">
                  {action ? (
                    <Button asChild className="w-full" variant={action.variant}>
                      <Link href={action.href}>{action.label}</Link>
                    </Button>
                  ) : (
                    <Button disabled className="w-full" variant="outline">
                      No attempts left
                    </Button>
                  )}
                </div>
              </article>
            );
          })}
        </section>
      )}
    </div>
  );
}

function Stat({ icon, label, value }: { icon: ReactNode; label: string; value: string }) {
  return (
    <div className="card-base flex items-center gap-3 p-4">
      <span className="flex h-10 w-10 items-center justify-center rounded-md bg-muted">{icon}</span>
      <div>
        <p className="text-xs text-muted-foreground">{label}</p>
        <p className="text-lg font-semibold tabular-nums">{value}</p>
      </div>
    </div>
  );
}
