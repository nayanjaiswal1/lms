import { PageHeaderSkeleton } from "@nayanjaiswal1/kit/ui/page-header-skeleton";
import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";

export default function PathDetailLoading() {
  return (
    <main className="page-container">
      <Skeleton className="mb-4 h-5 w-20" />

      <PageHeaderSkeleton titleWidth="w-48" descriptionWidth="w-72" />

      <div className="flex items-center justify-end gap-3 mb-3">
        <Skeleton className="h-8 w-40" />
      </div>

      <div className="flex flex-col gap-2">
        {Array.from({ length: 8 }).map((_, i) => (
          <Skeleton className="h-12 w-full" key={i} />
        ))}
      </div>
    </main>
  );
}
