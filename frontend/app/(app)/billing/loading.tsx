import { PageHeaderSkeleton } from "@nayanjaiswal1/kit/ui/page-header-skeleton";
import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";

export default function BillingLoading() {
  return (
    <main className="page-container">
      <PageHeaderSkeleton titleWidth="w-48" descriptionWidth="w-72" />

      <div className="grid-responsive">
        {Array.from({ length: 3 }).map((_, i) => (
          <Skeleton className="h-64 rounded-lg" key={i} />
        ))}
      </div>
    </main>
  );
}
