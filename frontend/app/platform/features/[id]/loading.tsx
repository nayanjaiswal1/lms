import { PageHeaderSkeleton } from "@nayanjaiswal1/kit/ui/page-header-skeleton";
import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";

export default function PlatformOrgFeaturesLoading() {
  return (
    <div className="page-container">
      <PageHeaderSkeleton titleWidth="w-56" descriptionWidth="w-96" />
      <Skeleton className="mt-8 h-24" />
      <Skeleton className="mt-6 h-72" />
    </div>
  );
}
