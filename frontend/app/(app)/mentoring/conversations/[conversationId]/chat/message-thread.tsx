"use client";

import { InfiniteSentinel } from "@/components/shared/infinite-sentinel";
import { TicketThread } from "@/components/tickets/ticket-thread";
import type { Page } from "@/lib/pagination";
import type { DirectMessage } from "@/lib/server/mentoring";
import { useInfinitePage } from "@/lib/use-infinite-page";
import { loadOlderMessagesAction } from "../../actions";

interface MessageThreadProps {
  conversationId: string;
  /** Newest page first, as the API returns it. */
  page: Page<DirectMessage>;
  currentUserId?: string;
}

/** The chat reads oldest-to-newest, so the sentinel sits above the bubbles and
 *  each scroll-up fetch appends an older page to the (newest-first) items. */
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
