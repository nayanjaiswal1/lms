import { Suspense } from "react";

import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";
import ROUTES from "@/lib/routes";
import { cn } from "@/lib/utils";
import { DashboardHero } from "./dashboard-hero";
import { LearnerAssignments } from "./learner/learner-assignments";
import { LearnerContinue } from "./learner/learner-continue";
import { LearnerReviews } from "./learner/learner-reviews";
import { LearnerAdmissions } from "./learner/learner-admissions";
import { LearnerActionItems } from "./learner/learner-action-items";
import { LearnerToday } from "./learner/learner-today";
import { LearnerUpNext, LearnerUpNextSkeleton } from "./learner/learner-up-next";
import { DashboardSectionHeader } from "./section-header";
import { ListSkeleton } from "./stat-tiles";
import { AIConnectorNudgeSection, NextTopicSection, StandingSection, UpcomingSection } from "../sections";
import { getI18n } from "@/lib/server/i18n";

interface LearnerDashboardProps {
  firstName: string;
  userId: string;
  scope?: string;
  scopeId?: string;
  coursesOnly?: boolean;
}

export async function LearnerDashboard({ firstName, userId, scope, scopeId, coursesOnly = false }: LearnerDashboardProps) {
  const { t } = await getI18n();
  return (
    <div className="page-container">
      <DashboardHero firstName={firstName} subtitle={t("Pick up where you left off.")}>
        {!coursesOnly && (
          <Suspense fallback={null}>
            <AIConnectorNudgeSection />
          </Suspense>
        )}
      </DashboardHero>
      <LearnerSections coursesOnly={coursesOnly} scope={scope} scopeId={scopeId} userId={userId} />
    </div>
  );
}

export async function LearnerSections({ userId, scope, scopeId, coursesOnly = false }: Omit<LearnerDashboardProps, "firstName">) {
  const { t } = await getI18n();
  return (
      <div className="flex flex-col gap-8">
        <Suspense fallback={<LearnerUpNextSkeleton />}>
          <LearnerUpNext coursesOnly={coursesOnly} />
        </Suspense>

        <div className={cn("grid grid-cols-1 gap-8", !coursesOnly && "lg:grid-cols-3")}>
          <div className={cn("flex min-w-0 flex-col gap-8", !coursesOnly && "lg:col-span-2")}>
            {!coursesOnly && (
              <section aria-labelledby="learner-upcoming">
                <DashboardSectionHeader id="learner-upcoming" link={{ href: ROUTES.CALENDAR, label: t("Calendar") }} title={t("Coming up")} />
                <Suspense fallback={<ListSkeleton />}>
                  <UpcomingSection />
                </Suspense>
              </section>
            )}
            <Suspense fallback={null}>
              <LearnerToday />
            </Suspense>
            <Suspense fallback={null}>
              <LearnerActionItems />
            </Suspense>
            <Suspense fallback={null}>
              <LearnerAdmissions />
            </Suspense>
            <Suspense fallback={null}>
              <LearnerAssignments />
            </Suspense>
            <Suspense fallback={<ListSkeleton rows={4} />}>
              <LearnerContinue coursesOnly={coursesOnly} />
            </Suspense>
          </div>

          {!coursesOnly && (
            <aside aria-label={t("Review and standing")} className="flex min-w-0 flex-col gap-8">
              <Suspense fallback={<Skeleton className="h-40 rounded-xl" />}>
                <LearnerReviews />
              </Suspense>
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
  );
}
