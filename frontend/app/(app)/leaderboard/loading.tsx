import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";

export default function LeaderboardLoading() {
  return (
    <div className="page-container">
      <div className="mb-8 flex flex-col gap-2">
        <div className="flex items-center gap-3">
          <Skeleton className="h-10 w-10 rounded-xl" />
          <Skeleton className="h-8 w-48" />
        </div>
        <Skeleton className="h-4 w-72" />
      </div>

      <Skeleton className="mb-6 h-10 w-full max-w-lg rounded-xl" />
      <Skeleton className="mb-6 h-8 w-64 max-w-full" />

      <div className="flex flex-col gap-1">
        {Array.from({ length: 10 }).map((_, i) => (
          <div className="flex items-center gap-3 px-3 py-2.5" key={i}>
            <Skeleton className="h-7 w-7 rounded-full" />
            <Skeleton className="h-8 w-8 rounded-full" />
            <div className="flex-1">
              <Skeleton className="mb-1 h-4 w-32" />
              <Skeleton className="h-3 w-20" />
            </div>
            <Skeleton className="h-5 w-16" />
          </div>
        ))}
      </div>
    </div>
  );
}
