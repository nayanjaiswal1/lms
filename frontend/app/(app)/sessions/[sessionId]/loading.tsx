import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";

export default function SessionDetailLoading() {
  return (
    <main className="page-container">
      <Skeleton className="mb-4 h-5 w-32" />

      <div className="mb-6 flex items-start gap-4">
        <Skeleton className="h-20 w-16 rounded-xl" />
        <div className="flex flex-1 flex-col gap-2">
          <Skeleton className="h-8 w-56" />
          <Skeleton className="h-4 w-64" />
        </div>
      </div>

      <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_20rem]">
        <div className="flex flex-col gap-6">
          <Skeleton className="h-28 w-full rounded-xl" />
          <Skeleton className="h-40 w-full rounded-xl" />
          <Skeleton className="h-32 w-full rounded-xl" />
        </div>
        <Skeleton className="h-56 w-full rounded-xl" />
      </div>
    </main>
  );
}
