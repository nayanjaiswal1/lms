"use server";

import { revalidatePath } from "next/cache";
import { apiGet, apiAction } from "@/lib/server/api";
import type { ActionResult } from "@/lib/server/api";
import ROUTES from "@/lib/routes";

export type SessionStatus = "scheduled" | "completed" | "cancelled" | "no_show";
export type FeedbackAuthorRole = "student" | "mentor";
type SessionScope = "upcoming" | "past" | "all";
export type LedgerReason =
  | "purchase"
  | "admin_grant"
  | "admin_revoke"
  | "booking"
  | "cancellation_refund"
  | "purchase_reversal"
  | "offline_payment";

export interface BookingConfig {
  org_id: string;
  enabled: boolean;
  require_credits: boolean;
  cancel_cutoff_hours: number;
  min_notice_hours: number;
  booking_horizon_days: number;
  max_upcoming_per_student: number;
  default_duration_minutes: number;
  meeting_url: string;
  payment_note: string;
  updated_at: string;
}

export interface AvailabilityRule {
  id: string;
  org_id: string;
  mentor_id: string;
  weekday: number;
  start_minute: number;
  end_minute: number;
  slot_minutes: number;
  timezone: string;
  active: boolean;
}

export interface AvailabilityException {
  id: string;
  mentor_id: string;
  on_date: string;
  start_minute: number | null;
  end_minute: number | null;
  is_blocked: boolean;
  slot_minutes: number;
  timezone: string;
  note: string | null;
}

export interface Slot {
  starts_at: string;
  ends_at: string;
  taken: boolean;
}

export interface MentorSession {
  id: string;
  org_id: string;
  mentor_id: string;
  student_id: string | null;
  group_id: string | null;
  title: string;
  agenda: string | null;
  starts_at: string;
  ends_at: string;
  status: SessionStatus;
  booked_by: string;
  meeting_url: string | null;
  link_status: "pending" | "ready" | "failed" | null;
  link_error: string;
  calendar_event_id: string | null;
  cancelled_by: string | null;
  cancelled_at: string | null;
  cancel_reason: string | null;
  completed_at: string | null;
  mentor_name?: string;
  student_name?: string;
  group_name?: string;
}

export interface SessionFeedback {
  id: string;
  session_id: string;
  author_id: string;
  author_role: FeedbackAuthorRole;
  rating: number;
  comment: string | null;
  author_name?: string;
  created_at: string;
}

export interface SessionNotes {
  session_id: string;
  mentor_id: string;
  body: string;
  visible_to_student: boolean;
  updated_at: string;
}

export interface SessionDetail {
  session: MentorSession;
  feedback: SessionFeedback[];
  notes: SessionNotes | null;
  my_feedback: SessionFeedback | null;
}

export interface CreditPack {
  id: string;
  org_id: string;
  name: string;
  description: string | null;
  sessions: number;
  price_cents: number;
  currency: string;
  active: boolean;
}

export interface LedgerEntry {
  id: string;
  delta: number;
  reason: LedgerReason;
  session_id: string | null;
  note: string | null;
  created_at: string;
  amount_cents: number | null;
  currency: string | null;
}

interface CreditSummary {
  balance: number;
  entries: LedgerEntry[];
}

interface CancelResult {
  session: MentorSession;
  credit_refunded: boolean;
  within_cutoff: boolean;
  cutoff_hours: number;
  already_closed: boolean;
}

interface PackCheckout {
  purchase_id: string;
  provider: string;
  status: string;
  redirect_url?: string;
  client_params?: Record<string, string>;
  amount_cents: number;
  currency: string;
}

interface BookSessionInput {
  mentor_id: string;
  student_id?: string;
  title?: string;
  agenda?: string;
  meeting_url?: string;
  starts_at: string;
  ends_at: string;
}

interface MenteeProgress {
  student_id: string;
  student_name: string | null;
  total_sessions: number;
  completed_count: number;
  cancelled_count: number;
  no_show_count: number;
  first_session_at: string | null;
  last_session_at: string | null;
  avg_rating_given: number | null;
  upcoming_session: MentorSession | null;
  sessions: MentorSession[];
}

export async function getBookingConfig(): Promise<{ config: BookingConfig; balance: number }> {
  return apiGet<{ config: BookingConfig; balance: number }>("/api/session-booking/config");
}

export async function listSessions(scope: SessionScope = "all"): Promise<MentorSession[]> {
  const { sessions } = await apiGet<{ sessions: MentorSession[] }>(
    `/api/mentor-sessions?scope=${scope}`,
  );
  return sessions;
}

export async function getSessionDetail(id: string): Promise<SessionDetail> {
  return apiGet<SessionDetail>(`/api/mentor-sessions/${id}`);
}

export async function getMyAvailability(): Promise<{
  rules: AvailabilityRule[];
  exceptions: AvailabilityException[];
}> {
  return apiGet<{ rules: AvailabilityRule[]; exceptions: AvailabilityException[] }>(
    "/api/session-booking/availability/me",
  );
}

export async function getCredits(): Promise<CreditSummary> {
  return apiGet<CreditSummary>("/api/session-booking/credits");
}

export async function listPacks(includeArchived = false): Promise<CreditPack[]> {
  const { packs } = await apiGet<{ packs: CreditPack[] }>(
    `/api/session-booking/packs${includeArchived ? "?all=true" : ""}`,
  );
  return packs;
}

export async function getMenteeProgress(studentId: string): Promise<MenteeProgress> {
  return apiGet<MenteeProgress>(`/api/session-booking/mentees/${studentId}`);
}

export async function getMentorSlotsAction(
  mentorId: string,
  from: string,
  to: string,
): Promise<ActionResult<{ slots: Slot[] }>> {
  return apiAction<{ slots: Slot[] }>(
    "GET",
    `/api/mentors/${mentorId}/slots?from=${encodeURIComponent(from)}&to=${encodeURIComponent(to)}`,
  );
}

export async function bookSessionAction(
  payload: BookSessionInput,
): Promise<ActionResult<MentorSession>> {
  const result = await apiAction<MentorSession>("POST", "/api/mentor-sessions", payload);
  if (result.ok) {
    revalidatePath(ROUTES.CALENDAR, "layout");
    revalidatePath(ROUTES.MY_CLASSES);
  }
  return result;
}

export async function bookGroupSessionAction(
  groupId: string,
  payload: Omit<BookSessionInput, "student_id">,
): Promise<ActionResult<MentorSession>> {
  const result = await apiAction<MentorSession>("POST", `/api/groups/${groupId}/sessions`, payload);
  if (result.ok) {
    revalidatePath(ROUTES.CALENDAR, "layout");
    revalidatePath(ROUTES.MY_CLASSES);
  }
  return result;
}

export async function cancelSessionAction(
  id: string,
  reason: string,
): Promise<ActionResult<CancelResult>> {
  const result = await apiAction<CancelResult>("POST", `/api/mentor-sessions/${id}/cancel`, {
    reason,
  });
  if (result.ok) {
    revalidatePath(ROUTES.CALENDAR, "layout");
    revalidatePath(ROUTES.MY_CLASSES);
  }
  return result;
}

export async function rescheduleSessionAction(
  id: string,
  startsAt: string,
  endsAt: string,
): Promise<ActionResult<MentorSession>> {
  const result = await apiAction<MentorSession>("POST", `/api/mentor-sessions/${id}/reschedule`, {
    starts_at: startsAt,
    ends_at: endsAt,
  });
  if (result.ok) {
    revalidatePath(ROUTES.CALENDAR, "layout");
    revalidatePath(ROUTES.MY_CLASSES);
  }
  return result;
}

export async function setSessionOutcomeAction(
  id: string,
  status: Extract<SessionStatus, "completed" | "no_show">,
): Promise<ActionResult<MentorSession>> {
  const result = await apiAction<MentorSession>("POST", `/api/mentor-sessions/${id}/outcome`, {
    status,
  });
  if (result.ok) revalidatePath(ROUTES.CALENDAR);
  return result;
}

export async function retryMeetingLinkAction(id: string): Promise<ActionResult<undefined>> {
  const result = await apiAction("POST", `/api/mentor-sessions/${id}/meeting-link/retry`);
  if (result.ok) revalidatePath(ROUTES.session(id));
  return result;
}

export async function submitSessionFeedbackAction(
  id: string,
  rating: number,
  comment: string,
): Promise<ActionResult<SessionFeedback>> {
  const result = await apiAction<SessionFeedback>("POST", `/api/mentor-sessions/${id}/feedback`, {
    rating,
    comment,
  });
  if (result.ok) revalidatePath(ROUTES.CALENDAR);
  return result;
}

export async function saveSessionNotesAction(
  id: string,
  body: string,
  visibleToStudent: boolean,
): Promise<ActionResult<SessionNotes>> {
  const result = await apiAction<SessionNotes>("PUT", `/api/mentor-sessions/${id}/notes`, {
    body,
    visible_to_student: visibleToStudent,
  });
  if (result.ok) revalidatePath(ROUTES.CALENDAR);
  return result;
}

export async function saveAvailabilityAction(
  rules: Omit<AvailabilityRule, "id" | "org_id" | "mentor_id">[],
): Promise<ActionResult<{ rules: AvailabilityRule[] }>> {
  const result = await apiAction<{ rules: AvailabilityRule[] }>(
    "PUT",
    "/api/session-booking/availability/me",
    { rules },
  );
  if (result.ok) revalidatePath(ROUTES.SESSION_AVAILABILITY);
  return result;
}

export async function addAvailabilityExceptionAction(payload: {
  on_date: string;
  start_minute: number | null;
  end_minute: number | null;
  is_blocked: boolean;
  slot_minutes: number;
  timezone: string;
  note?: string;
}): Promise<ActionResult<AvailabilityException>> {
  const result = await apiAction<AvailabilityException>(
    "POST",
    "/api/session-booking/availability/me/exceptions",
    payload,
  );
  if (result.ok) revalidatePath(ROUTES.SESSION_AVAILABILITY);
  return result;
}

export async function deleteAvailabilityExceptionAction(
  id: string,
): Promise<ActionResult<null>> {
  const result = await apiAction<null>(
    "DELETE",
    `/api/session-booking/availability/me/exceptions/${id}`,
  );
  if (result.ok) revalidatePath(ROUTES.SESSION_AVAILABILITY);
  return result;
}

export async function buyCreditPackAction(
  packId: string,
): Promise<ActionResult<PackCheckout>> {
  const result = await apiAction<PackCheckout>(
    "POST",
    `/api/session-booking/packs/${packId}/checkout`,
  );
  if (result.ok) revalidatePath(ROUTES.SESSION_CREDITS);
  return result;
}

export async function updateBookingConfigAction(
  payload: Partial<BookingConfig>,
): Promise<ActionResult<BookingConfig>> {
  const result = await apiAction<BookingConfig>("PATCH", "/api/session-booking/config", payload);
  if (result.ok) {
    revalidatePath(ROUTES.SESSION_BOOKING_SETTINGS);
    revalidatePath(ROUTES.CALENDAR);
  }
  return result;
}

export async function deleteCreditPackAction(packId: string): Promise<ActionResult> {
  const result = await apiAction("DELETE", `/api/session-booking/packs/${packId}`);
  if (result.ok) {
    revalidatePath(ROUTES.SESSION_BOOKING_SETTINGS);
    revalidatePath(ROUTES.SESSION_CREDITS);
  }
  return result;
}

export async function saveCreditPackAction(payload: {
  id?: string;
  name: string;
  description?: string;
  sessions: number;
  price_cents: number;
  active: boolean;
}): Promise<ActionResult<CreditPack>> {
  const { id, ...body } = payload;
  const result = id
    ? await apiAction<CreditPack>("PATCH", `/api/session-booking/packs/${id}`, body)
    : await apiAction<CreditPack>("POST", "/api/session-booking/packs", body);
  if (result.ok) {
    revalidatePath(ROUTES.SESSION_BOOKING_SETTINGS);
    revalidatePath(ROUTES.SESSION_CREDITS);
  }
  return result;
}

export async function grantSessionCreditsAction(
  userId: string,
  delta: number,
  note: string,
): Promise<ActionResult<{ balance: number }>> {
  const result = await apiAction<{ balance: number }>(
    "POST",
    "/api/session-booking/credits/grant",
    { user_id: userId, delta, note },
  );
  if (result.ok) revalidatePath(ROUTES.SESSION_BOOKING_SETTINGS);
  return result;
}
