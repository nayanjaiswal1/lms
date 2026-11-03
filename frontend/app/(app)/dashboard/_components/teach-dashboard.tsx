import { cookies } from "next/headers";
import Link from "next/link";
import { BookOpen, ClipboardList, HelpCircle, Percent, Users } from "lucide-react";
import { Suspense } from "react";

import { EnrollmentTrendChart } from "@/components/courses/analytics/enrollment-trend-chart";
import { BuildModeSwitch } from "@/components/shared/build-mode-switch";
import { Skeleton } from "@/components/ui/skeleton";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import { BUILD_MODE_COOKIE, BUILD_MODE_ON } from "@/lib/build-mode";
import ROUTES from "@/lib/routes";
import { getGradingQueue, getOrgAnalytics } from "@/lib/assessments/server";
import { getOrgCourseSummaries, getOrgEnrollmentTrend } from "@/lib/server/course-analytics";
import { BuildSections } from "./build-sections";
import { DashboardEmptyState } from "./empty-state";
import { DashboardHero } from "./dashboard-hero";
import { GradingQueue } from "./grading-queue";
import { DashboardSectionHeader } from "./section-header";
import { ListSkeleton, StatTiles, StatTilesSkeleton } from "./stat-tiles";

const COURSES_LIMIT = 6;
const TREND_DAYS = 30;

async function AssessmentStats() {
  const [stats, queue] = await Promise.all([
    getOrgAnalytics().catch(() => null),
    getGradingQueue(1).catch(() => null),
  ]);
  if (!stats) return null;
  return (
    <StatTiles
      tiles={[
        { label: "Awaiting review", value: queue?.total ?? 0, icon: ClipboardList, attention: (queue?.total ?? 0) > 0 },
        { label: "Attempts", value: stats.total_attempts, icon: Users, hint: `${stats.total_assessments} assessments · ${stats.total_questions} questions` },
        { label: "Avg pass rate", value: `${Math.round(stats.avg_pass_rate)}%`, icon: Percent },
        { label: "Question bank", value: stats.total_questions, icon: HelpCircle, href: ROUTES.QUESTION_BANK },
      ]}
    />
  );
}

async function CourseSummaries({ mine }: { mine: boolean }) {
  const summaries = await getOrgCourseSummaries(COURSES_LIMIT, mine).catch(() => null);
  if (!summaries || summaries.courses.length === 0) {
    return (
      <DashboardEmptyState
        action={{ href: ROUTES.COURSE_NEW, label: "Create a course" }}
        icon={BookOpen}
        message={mine ? "No courses to report on yet." : "No org courses to report on yet."}
      />
    );
  }
  return (
    <div className="grid gap-4 sm:grid-cols-2">
      {summaries.courses.map((c) => (
        <Link className="card-base card-interactive flex min-w-0 flex-col gap-2 p-6" href={ROUTES.courseEditAnalytics(c.slug)} key={c.course_id}>
          <span className="truncate font-medium">{c.title}</span>
          <span className="text-sm text-muted-foreground">
            {c.enrolled} enrolled · {c.completed} completed · {Math.round(c.avg_progress_pct)}% avg progress
          </span>
        </Link>
      ))}
    </div>
  );
}

async function TrendCard() {
  const points = await getOrgEnrollmentTrend(TREND_DAYS).catch(() => null);
  if (!points) return null;
  return (
    <section aria-labelledby="teach-trend" className="card-base p-6">
      <h2 className="section-title mb-4" id="teach-trend">Enrollments, last {TREND_DAYS} days</h2>
      <EnrollmentTrendChart points={points} />
    </section>
  );
}

interface TeachDashboardProps {
  firstName: string;
  perms: readonly string[];
}

export async function TeachDashboard({ firstName, perms }: TeachDashboardProps) {
  const build = (await cookies()).get(BUILD_MODE_COOKIE)?.value === BUILD_MODE_ON;
  const can = (code: string) => perms.includes(code);
  const canResults = can(PERMISSIONS.ASSESSMENTS.VIEW_RESULTS);
  const canAnalytics = can(PERMISSIONS.COURSES.VIEW_ANALYTICS);
  return (
    <main className="page-container">
      <DashboardHero firstName={firstName} roleLabel="Teach" subtitle={build ? "Create and edit your courses and assessments." : "Your courses, learners and assessments."}>
        <BuildModeSwitch build={build} />
      </DashboardHero>

      {build ? (
        <BuildSections perms={perms} />
      ) : (
        <div className="flex flex-col gap-8">
          {canResults && (
            <Suspense fallback={<StatTilesSkeleton />}>
              <AssessmentStats />
            </Suspense>
          )}

          <div className="grid grid-cols-1 gap-8 lg:grid-cols-3">
            <div className="flex flex-col gap-8 lg:col-span-2">
              {canAnalytics && (
                <section>
                  <DashboardSectionHeader link={{ href: ROUTES.TEACH_ANALYTICS, label: "Analytics" }} title="Courses" />
                  <Suspense fallback={<ListSkeleton />}>
                    <CourseSummaries mine />
                  </Suspense>
                </section>
              )}
              {canAnalytics && can(PERMISSIONS.ADMIN.MANAGE_ORG) && (
                <section>
                  <DashboardSectionHeader title="Org courses" />
                  <Suspense fallback={<ListSkeleton />}>
                    <CourseSummaries mine={false} />
                  </Suspense>
                </section>
              )}
            </div>
            <aside className="flex flex-col gap-8 lg:col-span-1">
              {canResults && (
                <section>
                  <DashboardSectionHeader title="Awaiting review" />
                  <Suspense fallback={<ListSkeleton />}>
                    <GradingQueue />
                  </Suspense>
                </section>
              )}
              {canAnalytics && (
                <Suspense fallback={<Skeleton className="h-64" />}>
                  <TrendCard />
                </Suspense>
              )}
            </aside>
          </div>
        </div>
      )}
    </main>
  );
}
