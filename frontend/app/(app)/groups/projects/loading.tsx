import { PageHeaderSkeleton } from "@nayanjaiswal1/kit/ui/page-header-skeleton";
import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";

export default function ProjectsLoading() {
  return (
    <div className="page-container">
      <PageHeaderSkeleton titleWidth="w-48" descriptionWidth="w-56">
        <Skeleton className="h-10 w-40" />
      </PageHeaderSkeleton>
      <div className="card-grid mt-8">
        {Array.from({ length: 6 }).map((_, i) => (
          <Skeleton className="h-40" key={i} />
        ))}
      </div>
    </div>
  );
}
