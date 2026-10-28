import "server-only";

import { apiGet } from "@/lib/server/api";
import type { AccessRequest } from "@/lib/access-requests";

/** Mirrors the backend's SIGNUP_MODE (same ConfigMap); "closed" turns /register into a request form. */
export function isSignupClosed(): boolean {
  return process.env.SIGNUP_MODE === "closed";
}

/** Open requests for the /platform/access-requests review queue (super_admin). */
export async function getPendingAccessRequests(): Promise<AccessRequest[]> {
  const { requests } = await apiGet<{ requests: AccessRequest[] }>("/api/admin/access-requests");
  return requests;
}
