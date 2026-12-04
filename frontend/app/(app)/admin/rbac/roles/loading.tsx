import { PageHeaderSkeleton } from "@nayanjaiswal1/kit/ui/page-header-skeleton";
import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";

export default function RolesLoading() {
  return (
    <div className="page-container">
      <PageHeaderSkeleton titleWidth="w-24" descriptionWidth="w-96">
        <Skeleton className="h-10 w-32" />
      </PageHeaderSkeleton>

      <div className="mt-6 flex flex-wrap items-center gap-3">
        <Skeleton className="h-9 w-40" />
        <Skeleton className="h-9 w-40" />
      </div>

      <div className="mt-6 flex flex-col gap-3">
        {Array.from({ length: 6 }).map((_, i) => (
          <Skeleton className="h-14 w-full" key={i} />
        ))}
      </div>
    </div>
  );
}
