"use server";

import { revalidatePath } from "next/cache";
import { apiGet, apiAction } from "@/lib/server/api";
import type { ActionResult } from "@/lib/server/api";
import ROUTES from "@/lib/routes";

type CalendarEventType = "mentor_session" | "live_class" | "deadline" | "custom" | "task" | "assessment";
export type CalendarEventPriority = "low" | "medium" | "high" | "urgent";
type CalendarVisibility = "private" | "shared" | "public";
export type AttendeeRole = "owner" | "editor" | "viewer";
export type RsvpStatus = "pending" | "accepted" | "declined";
type CalendarEventStatus = "scheduled" | "cancelled";
export type CalendarEventScope = "single" | "series";

export interface Attendee {
  event_id: string;
  user_id: string;
  role: AttendeeRole;
  rsvp_status: RsvpStatus;
  name?: string;
  email?: string;
}

export interface EventInvite {
  id: string;
  event_id: string;
  email: string;
  role: AttendeeRole;
  expires_at: string;
  accepted_at: string | null;
  created_at: string;
}

export interface CalendarEvent {
  id: string;
  org_id: string;
  created_by: string;
  event_type: CalendarEventType;
  title: string;
  notes: string | null;
  meeting_url: string | null;
  starts_at: string;
  ends_at: string | null;
  all_day: boolean;
  visibility: CalendarVisibility;
  group_id: string | null;
  course_id: string | null;
  recurrence_rule: string | null;
  status: CalendarEventStatus;
  completed_at: string | null;
  priority: CalendarEventPriority | null;
  is_virtual: boolean;
}

export interface CalendarEventDetail extends CalendarEvent {
  attendees: Attendee[];
  pending_invites: EventInvite[];
}

export interface CreateCalendarEventInput {
  event_type: CalendarEventType;
  title: string;
  notes?: string;
  meeting_url?: string;
  starts_at: string;
  ends_at?: string;
  all_day?: boolean;
  visibility: CalendarVisibility;
  group_id?: string;
  course_id?: string;
  recurrence_rule?: string;
  priority?: CalendarEventPriority;
  attendee_user_ids?: string[];
}

export type UpdateCalendarEventInput = Partial<CreateCalendarEventInput>;

export async function listEventsAction(from: string, to: string): Promise<ActionResult<CalendarEvent[]>> {
  try {
    const params = new URLSearchParams({ from, to });
    const events = await apiGet<CalendarEvent[]>(`/api/calendar/events?${params.toString()}`);
    return { ok: true, data: events };
  } catch (err) {
    return { error: err instanceof Error ? err.message : "Could not load events." };
  }
}

export async function getEventAction(id: string): Promise<ActionResult<CalendarEventDetail>> {
  try {
    const event = await apiGet<CalendarEventDetail>(`/api/calendar/events/${id}`);
    return { ok: true, data: event };
  } catch (err) {
    return { error: err instanceof Error ? err.message : "Could not load event." };
  }
}

export async function getIcsFeedUrlAction(): Promise<ActionResult<string>> {
  const result = await apiAction<{ url: string }>("POST", "/api/calendar/events.ics/token");
  if (!result.ok || !result.data) return { error: result.error ?? "Could not create a feed link." };
  return { ok: true, data: result.data.url };
}

export async function createEventAction(
  payload: CreateCalendarEventInput,
): Promise<ActionResult<CalendarEvent>> {
  const result = await apiAction<CalendarEvent>("POST", "/api/calendar/events", payload);
  if (result.ok) revalidatePath(ROUTES.CALENDAR);
  return result;
}

export async function updateEventAction(
  id: string,
  payload: UpdateCalendarEventInput,
  scope: CalendarEventScope = "single",
): Promise<ActionResult<CalendarEvent>> {
  const result = await apiAction<CalendarEvent>(
    "PATCH",
    `/api/calendar/events/${id}?scope=${scope}`,
    payload,
  );
  if (result.ok) revalidatePath(ROUTES.CALENDAR);
  return result;
}

export async function cancelEventAction(
  id: string,
  scope: CalendarEventScope = "single",
): Promise<ActionResult> {
  const result = await apiAction("DELETE", `/api/calendar/events/${id}?scope=${scope}`);
  if (result.ok) revalidatePath(ROUTES.CALENDAR);
  return result;
}

export async function updateNotesAction(id: string, notes: string): Promise<ActionResult<CalendarEvent>> {
  return apiAction<CalendarEvent>("PATCH", `/api/calendar/events/${id}/notes`, { notes });
}

export async function setEventCompletedAction(id: string, completed: boolean): Promise<ActionResult<CalendarEvent>> {
  return apiAction<CalendarEvent>("PATCH", `/api/calendar/events/${id}/complete`, { completed });
}

export async function rsvpAction(id: string, status: RsvpStatus): Promise<ActionResult<Attendee>> {
  const result = await apiAction<Attendee>("POST", `/api/calendar/events/${id}/rsvp`, {
    rsvp_status: status,
  });
  if (result.ok) revalidatePath(ROUTES.CALENDAR);
  return result;
}

interface InviteResult {
  invite: EventInvite;
}

export async function inviteAction(
  id: string,
  email: string,
  role: AttendeeRole,
): Promise<ActionResult<InviteResult>> {
  const result = await apiAction<InviteResult>("POST", `/api/calendar/events/${id}/invite`, {
    email,
    role,
  });
  if (result.ok) revalidatePath(ROUTES.CALENDAR);
  return result;
}

export async function acceptCalendarInviteAction(
  token: string,
): Promise<ActionResult<CalendarEvent>> {
  const result = await apiAction<CalendarEvent>("POST", `/api/calendar/invites/${encodeURIComponent(token)}/accept`);
  if (!result.ok && result.status === 401) {
    return { error: "Sign in with the email address this invite was sent to, then open the link again.", status: 401 };
  }
  if (!result.ok && result.status === 403) {
    return { error: "This invite was sent to a different email address. Sign in with that account to accept it.", status: 403 };
  }
  if (result.ok) revalidatePath(ROUTES.CALENDAR);
  return result;
}
