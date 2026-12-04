import { PageHeaderSkeleton } from "@nayanjaiswal1/kit/ui/page-header-skeleton";
import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";

export default function ContentReportsLoading() {
  return (
    <div className="page-container">
      <PageHeaderSkeleton titleWidth="w-44" descriptionWidth="w-80" />

      <div className="mt-8 flex flex-col gap-3">
        {Array.from({ length: 6 }).map((_, i) => (
          <Skeleton className="h-16 w-full" key={i} />
        ))}
      </div>
    </div>
  );
}
