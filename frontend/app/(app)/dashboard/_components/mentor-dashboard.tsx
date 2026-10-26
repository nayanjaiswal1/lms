import Link from "next/link";
import { Suspense } from "react";

import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import ROUTES from "@/lib/routes";
import { DashboardHero } from "./dashboard-hero";
import { GradingQueue } from "./grading-queue";
import { MentorBriefing, MentorBriefingSkeleton } from "./mentor/mentor-briefing";
import type { MentorScope } from "./mentor/mentor-data";
import { MentorInbox } from "./mentor/mentor-inbox";
import { MentorPulse } from "./mentor/mentor-pulse";
import { MentorSessions } from "./mentor/mentor-sessions";
import { MentorStudents } from "./mentor/mentor-students";
import { DashboardSectionHeader } from "./section-header";
import { ListSkeleton } from "./stat-tiles";

interface MentorDashboardProps {
  firstName: string;
  userId: string;
  perms: readonly string[];
}

// Action-first mentor home: today's briefing, then the queues in urgency order on the left
// (reply, sessions, students, grading) and batch health on the right. Totals live on /cohort-groups.
export function MentorDashboard({ firstName, userId, perms }: MentorDashboardProps) {
  const can = (code: string) => perms.includes(code);
  const canResults = can(PERMISSIONS.ASSESSMENTS.VIEW_RESULTS);
  const scope: MentorScope = {
    userId,
    canTickets: can(PERMISSIONS.MENTORING.VIEW_TICKETS),
    canGrade: canResults,
    canResults,
    canListBatches: canResults || can(PERMISSIONS.MENTORING.MANAGE_BATCHES),
  };

  return (
    <main className="page-container">
      <DashboardHero firstName={firstName} roleLabel="Mentor" subtitle="Who needs you today, and how your batches are doing.">
        <Button asChild size="sm"><Link href={ROUTES.COHORT_GROUPS}>Your batches</Link></Button>
        <Button asChild size="sm" variant="outline"><Link href={ROUTES.MENTORING_CONVERSATIONS}>Messages</Link></Button>
      </DashboardHero>

      <div className="flex flex-col gap-8">
        <Suspense fallback={<MentorBriefingSkeleton />}>
          <MentorBriefing scope={scope} />
        </Suspense>

        <div className="grid grid-cols-1 gap-8 lg:grid-cols-3">
          <div className="flex min-w-0 flex-col gap-8 lg:col-span-2">
            <Suspense fallback={<ListSkeleton />}>
              <MentorInbox scope={scope} />
            </Suspense>
            <Suspense fallback={<ListSkeleton />}>
              <MentorSessions userId={userId} />
            </Suspense>
            {canResults && (
              <Suspense fallback={<ListSkeleton rows={4} />}>
                <MentorStudents canList={scope.canListBatches} />
              </Suspense>
            )}
            {scope.canGrade && (
              <section aria-labelledby="mentor-grading" className="scroll-mt-24" id="grading">
                <DashboardSectionHeader id="mentor-grading" title="Awaiting your review" />
                <Suspense fallback={<ListSkeleton />}>
                  <GradingQueue />
                </Suspense>
              </section>
            )}
          </div>
          <aside aria-label="Batch health" className="flex min-w-0 flex-col gap-8">
            <Suspense fallback={<Skeleton className="h-64 rounded-xl" />}>
              <MentorPulse canList={scope.canListBatches} canResults={canResults} />
            </Suspense>
          </aside>
        </div>
      </div>
    </main>
  );
}
