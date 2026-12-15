import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";

export default function ContestsLoading() {
  return (
    <div className="page-container stack-lg">
      <Skeleton className="h-10 w-64" />
      <Skeleton className="h-20 w-full" />
      <Skeleton className="h-20 w-full" />
      <Skeleton className="h-20 w-full" />
    </div>
  );
}
