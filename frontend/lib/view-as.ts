export const VIEW_AS_REASON_MAX = 500;

export interface ViewAsHistoryEntry {
  id: string;
  reason: string;
  started_at: string;
  ended_at: string;
  open: boolean;
}
