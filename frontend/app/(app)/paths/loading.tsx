import { PageHeaderSkeleton } from "@nayanjaiswal1/kit/ui/page-header-skeleton";
import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";

export default function PathsLoading() {
  return (
    <main className="page-container">
      <PageHeaderSkeleton titleWidth="w-48" descriptionWidth="w-72">
        <Skeleton className="h-9 w-32" />
      </PageHeaderSkeleton>

      <div className="card-grid">
        {Array.from({ length: 6 }).map((_, i) => (
          <Skeleton className="h-28 w-full" key={i} />
        ))}
      </div>
    </main>
  );
}
