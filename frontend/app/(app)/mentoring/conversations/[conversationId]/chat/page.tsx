import { notFound } from "next/navigation";
import { Breadcrumb } from "@/components/shared/breadcrumb";
import { TicketComposer } from "@/components/tickets/ticket-composer";
import { getConversationMessages } from "@/lib/server/mentoring";
import { MessageThread } from "./message-thread";
import { sendConversationMessageAction } from "@/lib/mentoring/actions";
import { getCurrentUser } from "@/lib/server/auth";
import ROUTES from "@/lib/routes";

export const metadata = { title: "Conversation" };

interface Props {
  params: Promise<{ conversationId: string }>;
}

export default async function MentorConversationChatPage({ params }: Props) {
  const { conversationId } = await params;

  const [page, currentUser] = await Promise.all([
    getConversationMessages(conversationId).catch(() => null),
    getCurrentUser(),
  ]);

  if (page === null) notFound();

  return (
    <div className="page-container-sm">
      <Breadcrumb
        items={[
          { label: "Conversations", href: ROUTES.MENTORING_CONVERSATIONS },
          { label: "Chat" },
        ]}
      />

      <div className="mb-6">
        <h1 className="page-title">Conversation</h1>
      </div>

      <MessageThread conversationId={conversationId} currentUserId={currentUser?.id} page={page} />

      <TicketComposer action={sendConversationMessageAction} placeholder="Write a message…" sendsTyping ticketId={conversationId} />
    </div>
  );
}
