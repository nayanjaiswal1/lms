import type { ReactNode } from "react";
import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";

interface PageHeaderSkeletonProps {
  titleWidth?: string;
  /** Pass null when the real page has no description. */
  descriptionWidth?: string | null;
  /** Right-hand action placeholders. */
  children?: ReactNode;
}

// Loading twin of PageHeader: same .page-header row and gap-1 title block, so heights match.
export function PageHeaderSkeleton({ titleWidth = "w-48", descriptionWidth = "w-72", children }: PageHeaderSkeletonProps) {
  return (
    <div className="page-header">
      <div className="flex min-w-0 flex-col gap-1">
        <Skeleton className={`h-8 max-w-full ${titleWidth}`} />
        {descriptionWidth && <Skeleton className={`h-5 max-w-full ${descriptionWidth}`} />}
      </div>
      {children}
    </div>
  );
}
