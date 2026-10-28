import { MessageSquare } from "lucide-react";
import { getGroupMessages } from "@/lib/server/messaging";
import { MessageList } from "@/components/messaging/message-list";

interface Props {
  params: Promise<{ groupId: string }>;
}

export default async function GroupChatPage({ params }: Props) {
  const { groupId: id } = await params;

  const messages = await getGroupMessages(id, { limit: 50 }).catch(() => []);

  return (
    <section className="flex flex-col gap-6">
      <div className="flex items-center gap-2">
        <MessageSquare aria-hidden className="h-5 w-5 text-muted-foreground" />
        <h2 className="section-title">Chat</h2>
      </div>
      <MessageList isStaff groupId={id} messages={messages} />
    </section>
  );
}
