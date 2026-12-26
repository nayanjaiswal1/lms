"use client";

import { useRouter } from "next/navigation";
import { LifeBuoy } from "lucide-react";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { ActionButton } from "@/components/cohort/action-button";
import { LessonFloatingPanel } from "@/components/shared/lesson-floating-panel";
import { TicketComposer } from "@/components/tickets/ticket-composer";
import { TicketThread } from "@/components/tickets/ticket-thread";
import { TicketStatusSelect } from "@/components/tickets/ticket-status-select";
import { TicketPropertiesSelect } from "@/components/tickets/ticket-properties-select";
import { StatusBadge } from "@/components/shared/status-badge";
import { TICKET_PRIORITY_VARIANT, categoryLabel } from "@/lib/tickets/format";
import { deleteSupportTicketAction } from "@/lib/tickets/actions";
import type { TicketDetail } from "@/lib/server/tickets";
import { humanizeKey } from "@/lib/humanize";

interface TicketChatPanelProps {
  ticket: TicketDetail | null;
  currentUserId?: string;
  canManage: boolean;
  basePath: string;
}

export function TicketChatPanel({ ticket, currentUserId, canManage, basePath }: TicketChatPanelProps) {
  const router = useRouter();
  if (!ticket) return null;

  const category = ticket.category ?? "other";
  const priority = ticket.priority ?? "normal";

  return (
    <LessonFloatingPanel
      ariaLabel={`Ticket: ${ticket.subject ?? "Untitled"}`}
      footer={
        <div className="w-full">
          {ticket.status === "closed" ? (
            <p className="text-xs text-muted-foreground">
              This ticket is closed.{canManage ? " Reopen it above to keep the conversation going." : ""}
            </p>
          ) : (
            <TicketComposer ticketId={ticket.id} />
          )}
        </div>
      }
      headerExtra={
        !canManage && (
          <StatusBadge status={ticket.status} />
        )
      }
      icon={<LifeBuoy aria-hidden className="size-4 text-muted-foreground" />}
      title={ticket.subject ?? "Untitled"}
      onClose={() => router.push(basePath)}
    >
      {canManage ? (
        <div className="shrink-0 flex flex-col gap-2 px-4 pt-3">
          <TicketStatusSelect status={ticket.status} ticketId={ticket.id} />
          <TicketPropertiesSelect category={category} priority={priority} ticketId={ticket.id} />
          {ticket.status === "closed" && (
            <ActionButton
              className="self-start text-destructive hover:text-destructive"
              confirm={{ title: "Delete this ticket?", description: "The ticket and all its messages are removed for everyone. This can't be undone.", label: "Delete ticket" }}
              run={() => deleteSupportTicketAction(ticket.id)}
              size="sm"
              success="Ticket deleted."
              successHref={basePath}
              variant="ghost"
            >
              Delete ticket
            </ActionButton>
          )}
        </div>
      ) : (
        <div className="shrink-0 flex flex-wrap items-center gap-1.5 px-4 pt-3">
          <Badge variant={TICKET_PRIORITY_VARIANT[priority]}>{humanizeKey(priority)} priority</Badge>
          <span className="text-xs text-muted-foreground">{categoryLabel(category)}</span>
        </div>
      )}

      <div className="min-h-0 flex-1 overflow-y-auto px-4 py-3">
        <TicketThread currentUserId={currentUserId} messages={ticket.messages} />
      </div>
    </LessonFloatingPanel>
  );
}
