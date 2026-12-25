"use client";

import { TicketComposer } from "@/components/tickets/ticket-composer";
import { replyAction } from "@/lib/discussions/actions";

export function ReplyForm({ slug, threadId }: { slug: string; threadId: string }) {
  return <TicketComposer action={(id, body) => replyAction(slug, id, body)} ticketId={threadId} />;
}
