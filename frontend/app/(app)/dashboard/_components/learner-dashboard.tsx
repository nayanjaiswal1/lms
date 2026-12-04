import { Suspense } from "react";

import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";
import ROUTES from "@/lib/routes";
import { cn } from "@/lib/utils";
import { DashboardHero } from "./dashboard-hero";
import { LearnerAssignments } from "./learner/learner-assignments";
import { LearnerContinue } from "./learner/learner-continue";
import { LearnerReviews } from "./learner/learner-reviews";
import { LearnerUpNext, LearnerUpNextSkeleton } from "./learner/learner-up-next";
import { DashboardSectionHeader } from "./section-header";
import { ListSkeleton } from "./stat-tiles";
import { AIConnectorNudgeSection, NextTopicSection, StandingSection, UpcomingSection } from "../sections";

interface LearnerDashboardProps {
  firstName: string;
  userId: string;
  scope?: string;
  scopeId?: string;
  /** Viewer persona: courses only, no practice/standing/review widgets. */
  coursesOnly?: boolean;
}

// Action-first learner home: one "Up next" step (deadlines first) with the week so far, then
// what's due and everything in progress on the left; reviews, standing and discovery on the right.
export function LearnerDashboard({ firstName, userId, scope, scopeId, coursesOnly = false }: LearnerDashboardProps) {
  return (
    <main className="page-container">
      <DashboardHero firstName={firstName} roleLabel="Learn" subtitle="Pick up where you left off.">
        {!coursesOnly && (
          <Suspense fallback={null}>
            <AIConnectorNudgeSection />
          </Suspense>
        )}
      </DashboardHero>

      <div className="flex flex-col gap-8">
        <Suspense fallback={<LearnerUpNextSkeleton />}>
          <LearnerUpNext coursesOnly={coursesOnly} />
        </Suspense>

        {/* Courses-only viewers have no aside, so the main column takes the full width. */}
        <div className={cn("grid grid-cols-1 gap-8", !coursesOnly && "lg:grid-cols-3")}>
          <div className={cn("flex min-w-0 flex-col gap-8", !coursesOnly && "lg:col-span-2")}>
            {!coursesOnly && (
              <section aria-labelledby="learner-upcoming">
                <DashboardSectionHeader id="learner-upcoming" link={{ href: ROUTES.CALENDAR, label: "Calendar" }} title="Coming up" />
                <Suspense fallback={<ListSkeleton />}>
                  <UpcomingSection />
                </Suspense>
              </section>
            )}
            <Suspense fallback={null}>
              <LearnerAssignments />
            </Suspense>
            <Suspense fallback={<ListSkeleton rows={4} />}>
              <LearnerContinue coursesOnly={coursesOnly} />
            </Suspense>
          </div>

          {!coursesOnly && (
            <aside aria-label="Review and standing" className="flex min-w-0 flex-col gap-8">
              <Suspense fallback={<Skeleton className="h-40 rounded-xl" />}>
                <LearnerReviews />
              </Suspense>
              {/* Your standing: XP, level and leaderboard rank, scoped by group or group. */}
              <Suspense fallback={<Skeleton className="h-72 rounded-xl" />}>
                <StandingSection scope={scope} scopeId={scopeId} userId={userId} />
              </Suspense>
              <Suspense fallback={<Skeleton className="h-32 rounded-xl" />}>
                <NextTopicSection />
              </Suspense>
            </aside>
          )}
        </div>
      </div>
    </main>
  );
}
