import "server-only";

import { apiGet, apiGetPage } from "@/lib/server/api";
import { fetchAllPages, type Page } from "@nayanjaiswal1/kit/lib/pagination";
import type { TicketKind, TicketCategory, TicketPriority, TicketStatus } from "@/lib/constants";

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
  assigned_at: string | null;
  escalation_level: number;
  resolved_at: string | null;
  closed_at: string | null;
  created_at: string;
  requester_name: string | null;
  assignee_name: string | null;
  course_title: string | null;
}

export interface TicketMessage {
  id: string;
  org_id: string;
  ticket_id: string;
  sender_id: string;
  body: string;
  created_at: string;
}

export interface TicketDetail extends Ticket {
  messages: TicketMessage[];
}

export function getMyTicketsPage(kind?: TicketKind, cursor?: string): Promise<Page<Ticket>> {
  return apiGetPage<Ticket>(`/api/tickets/me${kind ? `?kind=${kind}` : ""}`, cursor);
}

export function getMyTickets(kind?: TicketKind): Promise<Ticket[]> {
  return fetchAllPages<Ticket>(apiGet, `/api/tickets/me${kind ? `?kind=${kind}` : ""}`);
}

export function getTicketQueuePage(
  kind: TicketKind,
  opts?: { status?: TicketStatus; mine?: boolean },
  cursor?: string,
): Promise<Page<Ticket>> {
  return apiGetPage<Ticket>(queuePath(kind, opts), cursor);
}

export function getTicketQueue(kind: TicketKind, opts?: { status?: TicketStatus; mine?: boolean }): Promise<Ticket[]> {
  return fetchAllPages<Ticket>(apiGet, queuePath(kind, opts));
}

export function queuePath(kind: TicketKind, opts?: { status?: TicketStatus; mine?: boolean }): string {
  const params = new URLSearchParams({ kind });
  if (opts?.status) params.set("status", opts.status);
  if (opts?.mine) params.set("mine", "true");
  return `/api/tickets?${params.toString()}`;
}

export async function getTicket(ticketId: string): Promise<TicketDetail> {
  return apiGet<TicketDetail>(`/api/tickets/${ticketId}`);
}
