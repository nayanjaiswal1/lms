export interface MeetingProvider {
  provider: string;
  label: string;
  connected: boolean;
  expired: boolean;
  is_default: boolean;
  connected_by: string | null;
  connected_at: string | null;
}
