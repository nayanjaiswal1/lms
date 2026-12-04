import { PageHeaderSkeleton } from "@nayanjaiswal1/kit/ui/page-header-skeleton";
import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";

export default function FeatureGroupsLoading() {
  return (
    <div className="page-container">
      <PageHeaderSkeleton titleWidth="w-48" descriptionWidth="w-96" />
      <Skeleton className="mt-6 h-28" />
      <Skeleton className="mt-10 h-56" />
    </div>
  );
}
