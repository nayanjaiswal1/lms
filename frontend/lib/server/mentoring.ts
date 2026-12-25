import "server-only";

import { apiAction, apiGet, apiGetPage } from "@/lib/server/api";
import { fetchAllPages, type Page } from "@nayanjaiswal1/kit/lib/pagination";
import type { MentorChangeRequestStatus, MentorReportReason, MentorReportStatus } from "@/lib/constants";
import type { Ticket } from "@/lib/server/tickets";

export interface MentorDirectoryEntry {
  user_id: string;
  name: string;
  email: string;
  avatar_url: string | null;
  mentee_count: number;
  avg_rating: number | null;
  rating_count: number;
  bio: string | null;
  current_role: string | null;
  years_of_experience: number | null;
  skills: string[];
  joined_at: string;
}

export interface CheckoutSession {
  purchase_id: string;
  provider: string;
  status: "pending" | "completed";
  redirect_url?: string;
  client_params?: Record<string, string>;
  amount_cents: number;
  discount_cents: number;
  currency: string;
}

export interface PurchaseStatusResult {
  purchase_id: string;
  status: string;
  enrolled: boolean;
  ticket_id?: string;
}

export interface Receipt {
  purchase_id: string;
  receipt_number: string | null;
  course_id: string;
  amount_cents: number;
  discount_cents: number;
  currency: string;
  provider: string;
  status: string;
  purchased_at: string;
}

export async function getReceipt(courseId: string, purchaseId: string): Promise<Receipt> {
  return apiGet<Receipt>(`/api/courses/${courseId}/purchases/${purchaseId}/receipt`);
}

export interface CouponPreview {
  code: string;
  discount_cents: number;
  final_amount_cents: number;
  original_amount_cents: number;
  regional_price_wins?: boolean;
}

interface MentorChangeRequest {
  id: string;
  org_id: string;
  ticket_id: string;
  student_id: string;
  student_name: string | null;
  reason: string;
  status: MentorChangeRequestStatus;
  reviewed_by: string | null;
  review_note: string | null;
  reviewed_at: string | null;
  created_at: string;
}

export async function getMentors(): Promise<MentorDirectoryEntry[]> {
  const body = await apiGet<{ mentors: MentorDirectoryEntry[] }>("/api/mentors");
  return body.mentors ?? [];
}

export interface MentorProfile {
  user_id: string;
  name: string;
  email: string;
  avatar_url: string | null;
  mentee_count: number;
  avg_rating: number | null;
  rating_count: number;
  bio: string | null;
  current_role: string | null;
  years_of_experience: number | null;
  skills: string[];
  joined_at: string;
  verified: boolean;
  verified_at: string | null;
  avg_response_minutes: number | null;
  total_mentorship_hours: number | null;
  percentile_rank: number | null;
  last_active_at: string | null;
  linkedin: string | null;
  github: string | null;
  portfolio: string | null;
}

export async function getMentorProfile(mentorId: string): Promise<MentorProfile | null> {
  try {
    return await apiGet<MentorProfile>(`/api/mentors/${mentorId}/profile`);
  } catch {
    return null;
  }
}

export interface MentorConversation {
  id: string;
  org_id: string;
  student_id: string;
  mentor_id: string;
  created_at: string;
  updated_at: string;
}

export interface DirectMessage {
  id: string;
  org_id: string;
  conversation_id: string;
  sender_id: string;
  body: string;
  created_at: string;
  read_at: string | null;
}

export function getMyConversations(cursor?: string): Promise<Page<MentorConversation>> {
  return apiGetPage<MentorConversation>("/api/mentor-conversations", cursor);
}

export function getConversationMessages(conversationId: string, cursor?: string): Promise<Page<DirectMessage>> {
  return apiGetPage<DirectMessage>(`/api/mentor-conversations/${conversationId}/messages`, cursor);
}

export async function getMentorChangeRequests(status?: MentorChangeRequestStatus): Promise<MentorChangeRequest[]> {
  const query = status ? `?status=${status}` : "";
  return fetchAllPages<MentorChangeRequest>(apiGet, `/api/mentor-change-requests${query}`);
}

interface MentorReport {
  id: string;
  org_id: string;
  mentor_id: string;
  reporter_id: string;
  ticket_id: string | null;
  reason: MentorReportReason;
  description: string;
  status: MentorReportStatus;
  resolved_by: string | null;
  resolution_note: string | null;
  resolved_at: string | null;
  created_at: string;
}

interface TicketLifecycle {
  ticket: Ticket;
  change_requests: MentorChangeRequest[];
  reports?: MentorReport[];
}

export async function getMentorTicketDetail(ticketId: string): Promise<TicketLifecycle> {
  const [ticket, changeRequests, reports] = await Promise.all([
    apiGet<Ticket>(`/api/tickets/${ticketId}`),
    apiGet<Page<MentorChangeRequest>>(`/api/mentor-tickets/${ticketId}/change-requests`),
    apiAction<Page<MentorReport>>("GET", `/api/mentor-tickets/${ticketId}/reports`),
  ]);
  if (reports.error && reports.status !== 403) throw new Error(reports.error);
  return { ticket, change_requests: changeRequests.items, reports: reports.data?.items };
}
