import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";

export default function HighlightsLoading() {
  return (
    <div className="flex flex-col gap-4">
      <Skeleton className="h-4 w-24" />
      {Array.from({ length: 4 }).map((_, i) => (
        <Skeleton className="h-28 w-full rounded-lg" key={i} />
      ))}
    </div>
  );
}
