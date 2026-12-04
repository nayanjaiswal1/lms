import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";

export default function ReviewLoading() {
  return (
    <div className="flex flex-col items-center gap-6">
      <Skeleton className="h-8 w-40" />
      <Skeleton className="h-72 w-full max-w-lg rounded-lg" />
    </div>
  );
}
