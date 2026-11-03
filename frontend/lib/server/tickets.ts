import "server-only";

import { apiGet } from "@/lib/server/api";
import { fetchAllPages, withCursor, type Page } from "@/lib/pagination";
import type { TicketKind, TicketCategory, TicketPriority, TicketStatus } from "@/lib/constants";

// Ticket mirrors tickets.Ticket (backend/internal/tickets/models.go). Fields
// meaningful to only one kind are nullable: subject/category/priority are
// support-only, course_id/purchase_id/escalation_level are mentorship-only.
export interface Ticket {
  id: string;
  org_id: string;
  kind: TicketKind;
  requester_id: string;
  course_id: string | null;
  purchase_id: string | null;
  subject: string | null;
  category: TicketCategory | null;
  priority: TicketPriority | null;
  status: TicketStatus;
  assigned_to: string | null;
  escalation_level: number;
  resolved_at: string | null;
  closed_at: string | null;
  created_at: string;
}

// TicketMessage mirrors tickets.Message.
export interface TicketMessage {
  id: string;
  org_id: string;
  ticket_id: string;
  sender_id: string;
  body: string;
  created_at: string;
}

// TicketDetail mirrors tickets.TicketDetail — the ticket plus its full reply
// thread, returned by Get in one round trip.
export interface TicketDetail extends Ticket {
  messages: TicketMessage[];
}

// getMyTicketsPage returns one page of the caller's own tickets, newest first.
// kind omitted returns support and mentorship tickets together — the merged
// "my tickets" view.
export function getMyTicketsPage(kind?: TicketKind, cursor?: string): Promise<Page<Ticket>> {
  return apiGet<Page<Ticket>>(withCursor(`/api/tickets/me${kind ? `?kind=${kind}` : ""}`, cursor));
}

// getMyTickets reads every page — for callers that derive state from the whole set.
export function getMyTickets(kind?: TicketKind): Promise<Ticket[]> {
  return fetchAllPages<Ticket>(apiGet, `/api/tickets/me${kind ? `?kind=${kind}` : ""}`);
}

// getTicketQueuePage returns one page of the org's tickets of kind — the
// staff/mentor queue. Requires kind's QueuePermission (support.manage or
// mentoring.view_tickets); callers gate access before calling this.
export function getTicketQueuePage(
  kind: TicketKind,
  opts?: { status?: TicketStatus; mine?: boolean },
  cursor?: string,
): Promise<Page<Ticket>> {
  return apiGet<Page<Ticket>>(withCursor(queuePath(kind, opts), cursor));
}

// getTicketQueue reads every page — for the mentor queue and dashboard, which
// filter and order the whole set.
export function getTicketQueue(kind: TicketKind, opts?: { status?: TicketStatus; mine?: boolean }): Promise<Ticket[]> {
  return fetchAllPages<Ticket>(apiGet, queuePath(kind, opts));
}

function queuePath(kind: TicketKind, opts?: { status?: TicketStatus; mine?: boolean }): string {
  const params = new URLSearchParams({ kind });
  if (opts?.status) params.set("status", opts.status);
  if (opts?.mine) params.set("mine", "true");
  return `/api/tickets?${params.toString()}`;
}

// getTicket returns a single ticket's detail plus its full reply thread —
// allowed for its own requester, its current assignee, or a caller holding
// its kind's manage permission. The backend enforces this, so a caller
// lacking access simply gets a 403, which apiGet turns into a 404
// (notFound) for the page.
export async function getTicket(ticketId: string): Promise<TicketDetail> {
  return apiGet<TicketDetail>(`/api/tickets/${ticketId}`);
}
