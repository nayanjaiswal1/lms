import { PageHeaderSkeleton } from "@nayanjaiswal1/kit/ui/page-header-skeleton";
import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";

export default function WorkspacesLoading() {
  return (
    <div className="page-container">
      <PageHeaderSkeleton titleWidth="w-40" descriptionWidth="w-72">
        <Skeleton className="h-10 w-40" />
      </PageHeaderSkeleton>
      <Skeleton className="mt-6 h-64 w-full" />
    </div>
  );
}
