import { MessageSquare } from "lucide-react";
import { MessageItem } from "@/components/messaging/message-item";
import { MessageCompose } from "@/components/messaging/message-compose";
import type { GroupMessage } from "@/lib/server/messaging";

interface MessageListProps {
  messages: GroupMessage[];
  groupId: string;
  isStaff?: boolean;
  courseId?: string;
}

export function MessageList({ messages, groupId, isStaff, courseId }: MessageListProps) {
  return (
    <div className="flex flex-col gap-4">
      <MessageCompose groupId={groupId} />

      {messages.length === 0 ? (
        <div className="empty-state py-12">
          <MessageSquare aria-hidden className="h-10 w-10 text-muted-foreground" />
          <p className="mt-3 text-sm text-muted-foreground">No messages yet. Be the first to ask a question.</p>
        </div>
      ) : (
        <ol aria-label="Group messages" className="flex flex-col gap-3">
          {messages.map((msg) => (
            <li key={msg.id}>
              <MessageItem
                groupId={groupId}
                courseId={courseId}
                isStaff={isStaff}
                message={msg}
              />
            </li>
          ))}
        </ol>
      )}
    </div>
  );
}
