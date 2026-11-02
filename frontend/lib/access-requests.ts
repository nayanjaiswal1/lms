/** One row of the backend's access_requests queue (internal/accessrequests). */
export interface AccessRequest {
  id: string;
  email: string;
  name: string;
  reason: string;
  status: "pending" | "approved" | "declined";
  created_at: string;
  reviewed_at: string | null;
}

export type SignupMode = "open" | "closed";
