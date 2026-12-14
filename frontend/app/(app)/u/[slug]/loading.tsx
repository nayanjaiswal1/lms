import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";

export default function Loading() {
  return (
    <div className="page-container min-h-dvh">
      <div className="mx-auto flex max-w-2xl flex-col gap-6">
        <div className="card-base flex items-center gap-4 p-6">
          <Skeleton className="size-16 rounded-full" />
          <div className="flex flex-1 flex-col gap-2">
            <Skeleton className="h-6 w-48" />
            <Skeleton className="h-4 w-full max-w-sm" />
          </div>
        </div>
        <Skeleton className="h-40 w-full rounded-md" />
      </div>
    </div>
  );
}
