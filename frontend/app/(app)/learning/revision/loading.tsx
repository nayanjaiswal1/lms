import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";

export default function ReviewLoading() {
  return (
    <div className="page-container-sm flex flex-col gap-6">
      <Skeleton className="h-8 w-32" />
      <div className="flex items-center justify-between gap-4">
        <Skeleton className="h-12 w-56" />
        <Skeleton className="h-10 w-28" />
      </div>
      <Skeleton className="h-2 w-full" />
      <Skeleton className="h-80 w-full rounded-lg" />
    </div>
  );
}
