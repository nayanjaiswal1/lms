import { PageHeaderSkeleton } from "@nayanjaiswal1/kit/ui/page-header-skeleton";
import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";

export default function AssessmentsLoading() {
  return (
    <div className="page-container">
      <PageHeaderSkeleton descriptionWidth="w-72" titleWidth="w-48" />
      <Skeleton className="h-5 w-36" />
      <Skeleton className="mt-4 h-20 w-full rounded-xl" />
      <div className="mt-4 flex flex-col gap-5">
        {Array.from({ length: 3 }).map((_, i) => (
          <Skeleton className="h-48 w-full rounded-xl" key={i} />
        ))}
      </div>
    </div>
  );
}
