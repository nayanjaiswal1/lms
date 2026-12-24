import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";

export default function LessonLoading() {
  return (
    <output aria-label="Loading lesson" className="flex flex-col gap-6 lg:flex-row">
      <div className="hidden w-72 shrink-0 flex-col gap-2 lg:flex">
        {Array.from({ length: 8 }, (_, i) => (
          <Skeleton className="h-9" key={i} />
        ))}
      </div>
      <div className="mx-auto flex w-full max-w-3xl flex-col gap-4 px-4 py-6">
        <Skeleton className="h-8 w-2/3" />
        <Skeleton className="h-4 w-1/3" />
        <Skeleton className="h-4" />
        <Skeleton className="h-4" />
        <Skeleton className="h-4 w-5/6" />
        <Skeleton className="h-40" />
        <Skeleton className="h-4" />
        <Skeleton className="h-4 w-4/6" />
      </div>
    </output>
  );
}
