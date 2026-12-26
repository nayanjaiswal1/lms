"use server";

import { revalidatePath } from "next/cache";
import { apiAction, apiActionPage, type ActionResult } from "@/lib/server/api";
import { TICKET_KIND, type TicketCategory, type TicketPriority, type TicketStatus } from "@/lib/constants";
import type { Page } from "@nayanjaiswal1/kit/lib/pagination";
import { queuePath, type Ticket, type TicketMessage } from "@/lib/server/tickets";
import { supportStatus } from "@/lib/tickets/format";
import ROUTES from "@/lib/routes";

export async function loadMoreMyTicketsAction(cursor: string): Promise<ActionResult<Page<Ticket>>> {
  return apiActionPage<Ticket>("/api/tickets/me", cursor);
}

export async function loadMoreSupportQueueAction(cursor: string, status?: string): Promise<ActionResult<Page<Ticket>>> {
  return apiActionPage<Ticket>(queuePath(TICKET_KIND.SUPPORT, { status: supportStatus(status) }), cursor);
}

export async function createSupportTicketAction(subject: string, message: string): Promise<ActionResult<Ticket>> {
  const result = await apiAction<Ticket>("POST", "/api/tickets", { subject, message });
  if (result.ok) {
    revalidatePath(ROUTES.SUPPORT);
    revalidatePath(ROUTES.TICKETS);
  }
  return result;
}

export async function updateSupportTicketPropertiesAction(
  ticketId: string,
  category: TicketCategory,
  priority: TicketPriority,
): Promise<ActionResult<Ticket>> {
  const result = await apiAction<Ticket>("PATCH", `/api/tickets/${ticketId}/properties`, { category, priority });
  if (result.ok) {
    revalidatePath(ROUTES.SUPPORT);
    revalidatePath(ROUTES.TICKETS);
  }
  return result;
}

export async function updateSupportTicketStatusAction(ticketId: string, status: TicketStatus): Promise<ActionResult<Ticket>> {
  const result = await apiAction<Ticket>("PATCH", `/api/tickets/${ticketId}/status`, { status });
  if (result.ok) {
    revalidatePath(ROUTES.SUPPORT);
    revalidatePath(ROUTES.TICKETS);
  }
  return result;
}

export async function deleteSupportTicketAction(ticketId: string): Promise<ActionResult> {
  const result = await apiAction("DELETE", `/api/tickets/${ticketId}`);
  if (result.ok) {
    revalidatePath(ROUTES.SUPPORT);
    revalidatePath(ROUTES.TICKETS);
  }
  return result;
}

export async function sendTicketMessageAction(ticketId: string, body: string): Promise<ActionResult<TicketMessage>> {
  const result = await apiAction<TicketMessage>("POST", `/api/tickets/${ticketId}/messages`, { body });
  if (result.ok) {
    revalidatePath(ROUTES.SUPPORT);
    revalidatePath(ROUTES.mentoringTicketChat(ticketId));
  }
  return result;
}
