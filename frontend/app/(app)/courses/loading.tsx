import { PageHeaderSkeleton } from "@/components/shared/page-header-skeleton";
import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";

// Mirrors My Courses: page header with actions, filter row, then the card grid.
export default function CoursesLoading() {
  return (
    <main className="page-container">
      <PageHeaderSkeleton titleWidth="w-40" descriptionWidth="w-56">
        <Skeleton className="h-9 w-48" />
      </PageHeaderSkeleton>

      <div className="mb-6 flex gap-3">
        <Skeleton className="h-9 w-36" />
        <Skeleton className="h-9 w-36" />
      </div>

      <div className="grid auto-rows-fr gap-4 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
        {Array.from({ length: 8 }).map((_, i) => (
          <Skeleton className="h-60 rounded-lg" key={i} />
        ))}
      </div>
    </main>
  );
}
