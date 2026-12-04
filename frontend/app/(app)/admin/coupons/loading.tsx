import { PageHeaderSkeleton } from "@nayanjaiswal1/kit/ui/page-header-skeleton";
import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";

export default function CouponsLoading() {
  return (
    <div className="page-container">
      <PageHeaderSkeleton titleWidth="w-28" descriptionWidth="w-72">
        <Skeleton className="h-10 w-36" />
      </PageHeaderSkeleton>

      <div className="mt-6 flex flex-col gap-3">
        {Array.from({ length: 6 }).map((_, i) => (
          <Skeleton className="h-14 w-full" key={i} />
        ))}
      </div>
    </div>
  );
}
