"use client";

import { InfiniteSentinel } from "@nayanjaiswal1/kit/ui/infinite-sentinel";
import { TicketThread } from "@/components/tickets/ticket-thread";
import type { Page } from "@nayanjaiswal1/kit/lib/pagination";
import type { DirectMessage } from "@/lib/server/mentoring";
import { useInfinitePage } from "@/lib/use-infinite-page";
import { loadOlderMessagesAction } from "../../actions";

interface MessageThreadProps {
  conversationId: string;
  page: Page<DirectMessage>;
  currentUserId?: string;
}

export function MessageThread({ conversationId, page, currentUserId }: MessageThreadProps) {
  const { items, hasMore, loading, fetchNext } = useInfinitePage(page, (cursor) =>
    loadOlderMessagesAction(conversationId, cursor),
  );
  return (
    <>
      <InfiniteSentinel hasMore={hasMore} label="Load older messages" loading={loading} onVisible={fetchNext} />
      <div className="mb-6">
        <TicketThread currentUserId={currentUserId} messages={[...items].reverse()} />
      </div>
    </>
  );
}
