import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";

export default function BillingLoading() {
  return (
    <div>
      <div className="mb-6 flex flex-col gap-1">
        <Skeleton className="h-7 w-40" />
        <Skeleton className="h-5 w-72 max-w-full" />
      </div>

      <div className="grid-responsive">
        {Array.from({ length: 3 }).map((_, i) => (
          <Skeleton className="h-64 rounded-lg" key={i} />
        ))}
      </div>
    </div>
  );
}
