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
