import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";
import { LearnerUpNextSkeleton } from "./_components/learner/learner-up-next";
import { ListSkeleton } from "./_components/stat-tiles";

// Mirrors LearnerDashboard (the most common persona): hero, up-next, then a 2/3 + 1/3 grid.
// Sizes reuse the page's own Suspense fallbacks so the swap does not shift the layout.
export default function DashboardLoading() {
  return (
    <main className="page-container">
      <div className="mb-6 flex flex-col gap-1">
        <Skeleton className="h-4 w-12" />
        <Skeleton className="h-8 w-72 max-w-full" />
        <Skeleton className="h-5 w-52 max-w-full" />
      </div>

      <div className="flex flex-col gap-8">
        <LearnerUpNextSkeleton />

        <div className="grid grid-cols-1 gap-8 lg:grid-cols-3">
          <div className="flex min-w-0 flex-col gap-8 lg:col-span-2">
            <div>
              <Skeleton className="mb-4 h-6 w-32" />
              <ListSkeleton />
            </div>
            <div>
              <Skeleton className="mb-4 h-6 w-40" />
              <ListSkeleton rows={4} />
            </div>
          </div>

          <div className="flex min-w-0 flex-col gap-8">
            <Skeleton className="h-40 rounded-xl" />
            <Skeleton className="h-72 rounded-xl" />
            <Skeleton className="h-32 rounded-xl" />
          </div>
        </div>
      </div>
    </main>
  );
}
