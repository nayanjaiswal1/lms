import { PageHeaderSkeleton } from "@nayanjaiswal1/kit/ui/page-header-skeleton";
import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";
import { cn } from "@/lib/utils";

interface DetailSkeletonProps {
  narrow?: boolean;
  side?: "start" | "end";
}

function Blocks() {
  return (
    <div className="flex min-w-0 flex-1 flex-col gap-4">
      <Skeleton className="h-28 w-full rounded-lg" />
      <Skeleton className="h-28 w-full rounded-lg" />
      <Skeleton className="h-28 w-full rounded-lg" />
    </div>
  );
}

export function DetailSkeleton({ narrow = false, side }: DetailSkeletonProps) {
  return (
    <div className={narrow ? "page-container-sm" : "page-container"}>
      <Skeleton className="mb-4 h-4 w-48" />
      {side !== "start" && <PageHeaderSkeleton descriptionWidth="w-72" titleWidth="w-64" />}
      <div className={cn("flex flex-col gap-6", side === "start" ? "lg:flex-row" : "lg:flex-row-reverse")}>
        {side && <Skeleton className={cn("h-64 w-full shrink-0 rounded-lg lg:w-64", side === "start" && "hidden lg:block")} />}
        <Blocks />
      </div>
    </div>
  );
}

export function SectionSkeleton() {
  return (
    <div className="flex flex-col gap-6">
      <Skeleton className="h-7 w-48" />
      <Blocks />
    </div>
  );
}
