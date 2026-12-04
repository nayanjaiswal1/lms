import { PageHeaderSkeleton } from "@nayanjaiswal1/kit/ui/page-header-skeleton";
import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";

export default function AssessmentsLoading() {
  return (
    <div className="page-container">
      <PageHeaderSkeleton titleWidth="w-48" descriptionWidth="w-72" />
      <div className="grid-stats mt-4 grid gap-4">
        {Array.from({ length: 4 }).map((_, i) => (
          <Skeleton className="h-20" key={i} />
        ))}
      </div>
      <div className="card-grid mt-8">
        {Array.from({ length: 6 }).map((_, i) => (
          <Skeleton className="h-48" key={i} />
        ))}
      </div>
    </div>
  );
}
