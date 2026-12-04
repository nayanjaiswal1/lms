import { PageHeaderSkeleton } from "@nayanjaiswal1/kit/ui/page-header-skeleton";
import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";

export default function PermissionsLoading() {
  return (
    <div className="page-container">
      <PageHeaderSkeleton titleWidth="w-56" descriptionWidth="w-96">
        <Skeleton className="h-6 w-28" />
      </PageHeaderSkeleton>

      <div className="mt-8 space-y-8">
        {Array.from({ length: 3 }).map((_, section) => (
          <div key={section}>
            <Skeleton className="mb-4 h-5 w-32" />
            <div className="flex flex-col gap-2">
              {Array.from({ length: 4 }).map((_, i) => (
                <Skeleton className="h-9 w-full" key={i} />
              ))}
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}
