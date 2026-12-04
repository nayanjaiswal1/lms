import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";

export default function LabSessionLoading() {
  return (
    <div className="flex h-dvh flex-col gap-2 p-4">
      <Skeleton className="h-10 w-full shrink-0" />
      <Skeleton className="flex-1" />
    </div>
  );
}
