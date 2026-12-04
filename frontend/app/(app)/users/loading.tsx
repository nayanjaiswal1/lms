import { PageHeaderSkeleton } from "@nayanjaiswal1/kit/ui/page-header-skeleton";
import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";

export default function UsersLoading() {
  return (
    <div className="page-container">
      <PageHeaderSkeleton titleWidth="w-32" descriptionWidth="w-72" />

      <div className="mt-6 flex flex-wrap items-center gap-3">
        <Skeleton className="h-11 w-full sm:max-w-sm" />
        <Skeleton className="h-9 w-40" />
        <Skeleton className="h-9 w-40" />
        <Skeleton className="h-9 w-32 sm:ml-auto" />
      </div>

      <div className="mt-6 flex flex-col gap-3">
        {Array.from({ length: 8 }).map((_, i) => (
          <Skeleton className="h-12 w-full" key={i} />
        ))}
      </div>
    </div>
  );
}
