import { PageHeaderSkeleton } from "@nayanjaiswal1/kit/ui/page-header-skeleton";
import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";

export default function CapturesLoading() {
  return (
    <main className="page-container">
      <PageHeaderSkeleton titleWidth="w-40" descriptionWidth="w-96" />

      <Skeleton className="h-28 w-full rounded-lg" />

      <div className="grid-responsive-2 mt-6 gap-3">
        <Skeleton className="h-32 w-full rounded-lg" />
        <Skeleton className="h-32 w-full rounded-lg" />
        <Skeleton className="h-32 w-full rounded-lg" />
        <Skeleton className="h-32 w-full rounded-lg" />
      </div>
    </main>
  );
}
