import { PageHeaderSkeleton } from "@nayanjaiswal1/kit/ui/page-header-skeleton";
import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";

export default function QuestionBankLoading() {
  return (
    <div className="page-container">
      <PageHeaderSkeleton titleWidth="w-48" descriptionWidth="w-64">
        <Skeleton className="h-10 w-36" />
      </PageHeaderSkeleton>
      <div className="table-responsive mt-8 flex flex-col gap-3">
        {Array.from({ length: 8 }).map((_, i) => (
          <Skeleton className="h-12" key={i} />
        ))}
      </div>
    </div>
  );
}
