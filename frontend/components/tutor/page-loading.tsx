import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";

export default function TutorPageLoading() {
  return (
    <div className="page-container space-y-6">
      <Skeleton className="h-8 w-48" />
      <Skeleton className="h-4 w-full max-w-md" />
      {["a", "b", "c", "d"].map((k) => <Skeleton className="h-16 w-full rounded-lg" key={k} />)}
    </div>
  );
}
