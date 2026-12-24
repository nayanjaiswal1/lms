import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";

export default function CourseLoading() {
  return (
    <output aria-label="Loading course" className="page-container flex flex-col gap-6">
      <Skeleton className="h-48 rounded-xl" />
      <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_20rem]">
        <div className="flex flex-col gap-3">
          <Skeleton className="h-6 w-48" />
          <Skeleton className="h-14" />
          <Skeleton className="h-14" />
          <Skeleton className="h-14" />
        </div>
        <Skeleton className="h-64" />
      </div>
    </output>
  );
}
