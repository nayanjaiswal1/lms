import { PageHeaderSkeleton } from "@nayanjaiswal1/kit/ui/page-header-skeleton";
import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";

export default function GroupsLoading() {
  return (
    <div className="page-container">
      <PageHeaderSkeleton titleWidth="w-32" descriptionWidth="w-64">
        <Skeleton className="h-10 w-32" />
      </PageHeaderSkeleton>
      <div className="card-grid mt-8">
        {Array.from({ length: 4 }).map((_, i) => (
          <Skeleton className="h-36" key={i} />
        ))}
      </div>
    </div>
  );
}
