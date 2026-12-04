import { PageHeaderSkeleton } from "@nayanjaiswal1/kit/ui/page-header-skeleton";
import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";

export default function PlatformOrgLoading() {
  return (
    <div className="page-container">
      <PageHeaderSkeleton titleWidth="w-56" descriptionWidth="w-64" />
      <Skeleton className="mt-6 h-32 w-full" />
      <Skeleton className="mt-6 h-64 w-full" />
    </div>
  );
}
