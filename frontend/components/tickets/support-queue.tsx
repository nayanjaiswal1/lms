import Link from "next/link";
import { Inbox } from "lucide-react";
import { cn } from "@/lib/utils";
import { SupportQueueTable } from "@/components/tickets/support-queue-table";
import { TicketChatPanel } from "@/components/tickets/ticket-chat-panel";
import { getTicket, getTicketQueuePage } from "@/lib/server/tickets";
import { getCurrentUser } from "@/lib/server/auth";
import { supportStatus } from "@/lib/tickets/format";
import { SUPPORT_STATUS_OPTIONS, TICKET_KIND } from "@/lib/constants";
import ROUTES from "@/lib/routes";

interface SupportQueueProps {
  ticketId?: string;
  status?: string;
}

const STATUS_FILTERS = [{ label: "All", value: "" }, ...SUPPORT_STATUS_OPTIONS];

export async function SupportQueue({ ticketId, status: rawStatus }: SupportQueueProps) {
  const status = supportStatus(rawStatus);
  const basePath = status ? `${ROUTES.SUPPORT_QUEUE}&status=${status}` : ROUTES.SUPPORT_QUEUE;

  const [queuePage, currentUser, ticket] = await Promise.all([
    getTicketQueuePage(TICKET_KIND.SUPPORT, { status }),
    getCurrentUser(),
    ticketId ? getTicket(ticketId).catch(() => null) : Promise.resolve(null),
  ]);

  return (
    <>
      <nav aria-label="Filter by status" className="mb-6 flex flex-wrap gap-1">
        {STATUS_FILTERS.map((f) => (
          <Link
            className={cn(
              "inline-flex min-h-11 items-center rounded-full px-3 py-1 text-xs font-medium transition-colors duration-fast lg:min-h-8",
              (status ?? "") === f.value
                ? "bg-primary text-primary-foreground"
                : "bg-muted text-muted-foreground hover:text-foreground",
            )}
            href={f.value ? `${ROUTES.SUPPORT_QUEUE}&status=${f.value}` : ROUTES.SUPPORT_QUEUE}
            key={f.value || "all"}
          >
            {f.label}
          </Link>
        ))}
      </nav>

      {queuePage.items.length === 0 ? (
        <div className="empty-state py-16">
          <Inbox aria-hidden className="h-12 w-12 text-muted-foreground" />
          <p className="mt-3 text-sm text-muted-foreground">No tickets match this filter.</p>
        </div>
      ) : (
        <SupportQueueTable basePath={basePath} page={queuePage} status={status} />
      )}

      <TicketChatPanel basePath={basePath} canManage currentUserId={currentUser?.id} ticket={ticket} />
    </>
  );
}
