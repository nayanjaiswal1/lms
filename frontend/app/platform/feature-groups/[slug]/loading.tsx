import { PageHeaderSkeleton } from "@nayanjaiswal1/kit/ui/page-header-skeleton";
import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";

export default function FeatureGroupLoading() {
  return (
    <div className="page-container">
      <PageHeaderSkeleton titleWidth="w-40" descriptionWidth="w-64" />
      <div className="mt-6 flex flex-col gap-3">
        {Array.from({ length: 4 }).map((_, i) => (
          <Skeleton className="h-20" key={i} />
        ))}
      </div>
    </div>
  );
}
