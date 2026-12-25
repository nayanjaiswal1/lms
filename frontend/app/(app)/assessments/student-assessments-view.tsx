import type { ReactNode } from "react";
import Link from "next/link";
import { ClipboardCheck } from "lucide-react";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { EmptyState } from "@nayanjaiswal1/kit/ui/empty-state";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import { AssignedCard } from "@/app/(app)/assessments/assigned-card";
import { ResultsBySource } from "@/app/(app)/assessments/results-by-source";
import { getMyAnalytics, getMyAssessments, getMyResults } from "@/lib/assessments/server";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import { sortAssigned } from "@/lib/assessments/student-view";
import ROUTES from "@/lib/routes";
import { getMyPermissions } from "@/lib/server/permissions";

function formatMinutes(seconds: number): string {
  const minutes = Math.round(seconds / 60);
  return minutes < 60 ? `${minutes}m` : `${Math.floor(minutes / 60)}h ${minutes % 60}m`;
}

export async function StudentAssessmentsView({ children }: { children?: ReactNode }) {
  const [assessments, analytics, results, permissions] = await Promise.all([getMyAssessments(), getMyAnalytics(), getMyResults(), getMyPermissions()]);
  const assigned = sortAssigned(assessments, new Date().getTime());
  const hasResults = results.items.length > 0;

  return (
    <div className="page-container">
      <PageHeader title="Assessments" description="Tests assigned to you, and your results from every course, path and group.">
        {children}
      </PageHeader>

      {assigned.length === 0 && !hasResults ? (
        <EmptyState
          action={
            <Button asChild>
              <Link href={ROUTES.COURSES}>Browse courses</Link>
            </Button>
          }
          icon={<ClipboardCheck />}
          title="No tests yet"
        >
          Tests your mentor assigns show up here, along with results from quizzes inside your courses.
        </EmptyState>
      ) : (
        <div className="flex flex-col gap-10">
          <section aria-labelledby="assigned-heading">
            <h2 className="section-title" id="assigned-heading">Assigned to you</h2>
            {assigned.length === 0 ? (
              <p className="mt-1 text-sm text-muted-foreground">Nothing waiting. Tests your mentor assigns will show up here.</p>
            ) : (
              <div className="card-grid mt-4">
                {assigned.map(({ assessment, state }) => (
                  <AssignedCard assessment={assessment} key={assessment.id} state={state} />
                ))}
              </div>
            )}
          </section>

          {hasResults && (
            <section aria-labelledby="results-heading">
              <div className="flex-between gap-4">
                <h2 className="section-title" id="results-heading">Your results</h2>
                {permissions.includes(PERMISSIONS.PRACTICE.USE) && (
                  <Button asChild size="sm" variant="outline">
                    <Link href={ROUTES.ASSESSMENTS_SKILLS}>Skill progress</Link>
                  </Button>
                )}
              </div>
              <dl className="mt-4 grid grid-cols-2 gap-y-4 rounded-xl border border-border bg-card p-5 sm:grid-cols-4">
                <Figure label="Attempts marked" value={String(analytics.completed)} />
                <Figure label="Attempts passed" value={String(analytics.passed)} />
                <Figure label="Average score" value={`${Math.round(analytics.avg_percentage)}%`} />
                <Figure label="Time spent" value={formatMinutes(analytics.total_time_sec)} />
              </dl>
              <ResultsBySource page={results} />
            </section>
          )}
        </div>
      )}
    </div>
  );
}

function Figure({ label, value }: { label: string; value: string }) {
  return (
    <div className="flex flex-col gap-0.5">
      <dt className="text-xs text-muted-foreground">{label}</dt>
      <dd className="text-xl font-semibold tabular-nums">{value}</dd>
    </div>
  );
}
