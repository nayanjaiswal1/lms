"use client";

import { useState, useSyncExternalStore } from "react";
import { useRouter } from "next/navigation";
import { InfiniteSentinel } from "@nayanjaiswal1/kit/ui/infinite-sentinel";
import { TicketThread } from "@/components/tickets/ticket-thread";
import type { Page } from "@nayanjaiswal1/kit/lib/pagination";
import type { DirectMessage } from "@/lib/server/mentoring";
import { useInfinitePage } from "@/lib/use-infinite-page";
import { createThreadStore } from "@/lib/messaging/live-threads";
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
  const router = useRouter();
  const [store] = useState(() => createThreadStore(conversationId, () => router.refresh()));
  const typing = useSyncExternalStore(store.subscribe, store.getTyping, () => false);

  return (
    <>
      <InfiniteSentinel hasMore={hasMore} label="Load older messages" loading={loading} onVisible={fetchNext} />
      <div className="mb-6">
        <TicketThread currentUserId={currentUserId} messages={[...items].reverse()} />
        <p aria-live="polite" className="mt-2 min-h-5 text-xs text-muted-foreground">
          {typing ? "Typing…" : ""}
        </p>
      </div>
    </>
  );
}
