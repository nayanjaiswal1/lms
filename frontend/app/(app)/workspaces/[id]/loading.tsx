import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";

export default function WorkspaceLoading() {
  return (
    <div className="flex flex-col gap-6">
      <div className="page-header items-start">
        <div className="flex flex-col gap-2">
          <Skeleton className="h-8 w-64" />
          <Skeleton className="h-5 w-56" />
        </div>
        <Skeleton className="h-9 w-32" />
      </div>
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        {Array.from({ length: 4 }).map((_, i) => (
          <Skeleton className="h-20 w-full" key={i} />
        ))}
      </div>
      <Skeleton className="h-32 w-full" />
    </div>
  );
}
