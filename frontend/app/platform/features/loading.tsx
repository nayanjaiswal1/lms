import { PageHeaderSkeleton } from "@nayanjaiswal1/kit/ui/page-header-skeleton";
import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";

export default function PlatformFeaturesLoading() {
  return (
    <div className="page-container">
      <PageHeaderSkeleton titleWidth="w-40" descriptionWidth="w-96" />
      <Skeleton className="mt-6 h-10 w-full sm:w-80" />
      <div className="mt-6 flex flex-col gap-3">
        {Array.from({ length: 6 }).map((_, i) => (
          <Skeleton className="h-12" key={i} />
        ))}
      </div>
    </div>
  );
}
