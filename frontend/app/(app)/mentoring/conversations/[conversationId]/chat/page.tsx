import { notFound } from "next/navigation";
import { NextPageLink } from "@/components/shared/next-page-link";
import { Breadcrumb } from "@/components/shared/breadcrumb";
import { TicketThread } from "@/components/tickets/ticket-thread";
import { TicketComposer } from "@/components/tickets/ticket-composer";
import { getConversationMessages } from "@/lib/server/mentoring";
import { sendConversationMessageAction } from "@/lib/mentoring/actions";
import { getCurrentUser } from "@/lib/server/auth";
import ROUTES from "@/lib/routes";

export const metadata = { title: "Conversation" };

interface Props {
  params: Promise<{ conversationId: string }>;
  searchParams: Promise<{ cursor?: string }>;
}

export default async function MentorConversationChatPage({ params, searchParams }: Props) {
  const { conversationId } = await params;
  const { cursor } = await searchParams;

  const [page, currentUser] = await Promise.all([
    getConversationMessages(conversationId, cursor).catch(() => null),
    getCurrentUser(),
  ]);

  if (page === null) notFound();

  return (
    <main className="page-container-sm">
      <Breadcrumb
        items={[
          { label: "Conversations", href: ROUTES.MENTORING_CONVERSATIONS },
          { label: "Chat" },
        ]}
      />

      <div className="mb-6">
        <h1 className="page-title">Conversation</h1>
      </div>

      <NextPageLink nextCursor={page.next_cursor} />
      <div className="mb-6">
        <TicketThread currentUserId={currentUser?.id} messages={[...page.items].reverse()} />
      </div>

      <TicketComposer action={sendConversationMessageAction} placeholder="Write a message…" ticketId={conversationId} />
    </main>
  );
}
