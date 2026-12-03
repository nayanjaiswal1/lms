/** Longest reason the backend accepts for a "view as user" session (impersonation.ReasonMax). */
export const VIEW_AS_REASON_MAX = 500;

/** One past support view of the signed-in account, newest first. */
export interface ViewAsHistoryEntry {
  id: string;
  reason: string;
  started_at: string;
  ended_at: string;
  open: boolean;
}
