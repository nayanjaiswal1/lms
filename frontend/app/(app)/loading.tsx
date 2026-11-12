import { PageHeaderSkeleton } from "@/components/shared/page-header-skeleton";
import { Skeleton } from "@/components/ui/skeleton";

// Fallback for the ~60 routes without their own loading.tsx, so a click
// swaps to a skeleton instantly instead of freezing on the old page.
export default function AppLoading() {
  return (
    <div className="page-container">
      <PageHeaderSkeleton titleWidth="w-48" descriptionWidth="w-72" />
      <div className="mt-8 flex flex-col gap-4">
        {Array.from({ length: 4 }).map((_, i) => (
          <Skeleton className="h-24" key={i} />
        ))}
      </div>
    </div>
  );
}
