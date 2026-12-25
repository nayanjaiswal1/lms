import { PageHeaderSkeleton } from "@nayanjaiswal1/kit/ui/page-header-skeleton";
import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";

export default function RegionalPricingLoading() {
  return (
    <div className="page-container space-y-6">
      <PageHeaderSkeleton titleWidth="w-40" descriptionWidth="w-96" />
      <Skeleton className="h-64 w-full" />
      <Skeleton className="h-96 w-full" />
    </div>
  );
}
