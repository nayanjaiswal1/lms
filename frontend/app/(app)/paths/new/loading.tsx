import { PageHeaderSkeleton } from "@nayanjaiswal1/kit/ui/page-header-skeleton";
import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";

export default function NewPathLoading() {
  return (
    <main className="page-container">
      <PageHeaderSkeleton titleWidth="w-48" descriptionWidth="w-96" />

      <div className="grid-responsive-2 lg:grid-cols-3">
        {Array.from({ length: 3 }).map((_, i) => (
          <Skeleton className="h-28 w-full" key={i} />
        ))}
      </div>

      <Skeleton className="h-64 w-full mt-6" />
    </main>
  );
}
