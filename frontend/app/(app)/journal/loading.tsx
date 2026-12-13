import { PageHeaderSkeleton } from "@nayanjaiswal1/kit/ui/page-header-skeleton";
import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";

export default function JournalLoading() {
  return (
    <main className="page-container">
      <PageHeaderSkeleton titleWidth="w-48" descriptionWidth="w-72" />

      <div className="mb-4 flex flex-col gap-3">
        <Skeleton className="h-11 w-full sm:w-64" />
        <div className="flex gap-1.5">
          <Skeleton className="h-8 w-16" />
          <Skeleton className="h-8 w-20" />
          <Skeleton className="h-8 w-20" />
        </div>
      </div>

      <div className="flex flex-col gap-6">
        <div className="flex flex-col gap-2">
          <Skeleton className="h-5 w-40" />
          <Skeleton className="h-16 w-full rounded-lg" />
          <Skeleton className="h-16 w-full rounded-lg" />
        </div>
        <div className="flex flex-col gap-2">
          <Skeleton className="h-5 w-40" />
          <Skeleton className="h-16 w-full rounded-lg" />
        </div>
      </div>
    </main>
  );
}
