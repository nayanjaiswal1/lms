"use client";

import { InfiniteSentinel } from "@nayanjaiswal1/kit/ui/infinite-sentinel";
import type { AccessRequest } from "@/lib/access-requests";
import type { Page } from "@nayanjaiswal1/kit/lib/pagination";
import { useInfinitePage } from "@/lib/use-infinite-page";
import { loadMoreAccessRequestsAction } from "./actions";
import { RequestRow } from "./request-row";

interface RequestListProps {
  page: Page<AccessRequest>;
  canApprove: boolean;
}

export function RequestList({ page, canApprove }: RequestListProps) {
  const { items, hasMore, loading, fetchNext } = useInfinitePage(page, loadMoreAccessRequestsAction);

  return (
    <>
      <div className="space-y-4 mt-6">
        {items.map((request) => (
          <RequestRow canApprove={canApprove} key={request.id} request={request} />
        ))}
      </div>
      <InfiniteSentinel hasMore={hasMore} loading={loading} onVisible={fetchNext} />
    </>
  );
}
