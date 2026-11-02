import { Skeleton } from "@/components/ui/skeleton";

export default function PlatformUsersLoading() {
  return (
    <div className="page-container">
      <div className="page-header">
        <div className="flex flex-col gap-2">
          <Skeleton className="h-8 w-40" />
          <Skeleton className="h-5 w-80" />
        </div>
      </div>
      <Skeleton className="mt-6 h-10 w-full sm:w-80" />
      <div className="mt-6 flex flex-col gap-3">
        {Array.from({ length: 6 }).map((_, i) => (
          <Skeleton className="h-12" key={i} />
        ))}
      </div>
    </div>
  );
}
