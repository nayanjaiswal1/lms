import type { Metadata } from "next";
import { LifeBuoy } from "lucide-react";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import { MyTicketsList } from "@/components/tickets/my-tickets-list";
import { CreateTicketDialog } from "@/components/tickets/create-ticket-dialog";
import { TicketChatPanel } from "@/components/tickets/ticket-chat-panel";
import { getMyTicketsPage, getTicket } from "@/lib/server/tickets";
import { getCurrentUser } from "@/lib/server/auth";
import { getMyPermissions } from "@/lib/server/permissions";
import ROUTES from "@/lib/routes";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";

export const metadata: Metadata = {
  title: "Help & Support",
  description: "Raise a support ticket, or track your mentor requests, and their replies.",
};

interface SupportPageProps {
  searchParams: Promise<{ ticket?: string }>;
}

export default async function SupportPage({ searchParams }: SupportPageProps) {
  const { ticket: ticketId } = await searchParams;
  const permissions = await getMyPermissions();
  const canManage = permissions.includes(PERMISSIONS.SUPPORT.MANAGE);

  const [ticketPage, currentUser, ticket] = await Promise.all([
    getMyTicketsPage(),
    getCurrentUser(),
    ticketId ? getTicket(ticketId).catch(() => null) : Promise.resolve(null),
  ]);

  return (
    <main className="page-container">
      <PageHeader
        description="Raise a ticket for anything — billing, a bug, your account, course content — or track a mentor request."
        title="Help & Support"
      >
        <CreateTicketDialog />
      </PageHeader>

      {ticketPage.items.length === 0 ? (
        <div className="empty-state">
          <LifeBuoy aria-hidden className="h-10 w-10 text-muted-foreground" />
          <p className="text-muted-foreground">No tickets yet — raise one if something&apos;s not working.</p>
        </div>
      ) : (
        <MyTicketsList page={ticketPage} />
      )}

      <TicketChatPanel basePath={ROUTES.SUPPORT} canManage={canManage} currentUserId={currentUser?.id} ticket={ticket} />
    </main>
  );
}
