import "server-only";

import { apiGet, apiGetPublic } from "@/lib/server/api";
import { withCursor, type Page } from "@/lib/pagination";
import type { AccessRequest, SignupMode } from "@/lib/access-requests";

/** The saved sign-up mode (platform setting; SIGNUP_MODE only seeds it). "closed" turns /register into a request form. */
export async function getSignupMode(): Promise<SignupMode> {
  const { mode } = await apiGetPublic<{ mode: SignupMode }>("/api/public/signup-mode", { revalidate: 0 });
  return mode;
}

/** Open requests for the /platform/access-requests review queue (super_admin). */
export async function getPendingAccessRequests(cursor?: string): Promise<Page<AccessRequest>> {
  return apiGet<Page<AccessRequest>>(withCursor("/api/admin/access-requests", cursor));
}

/** Whether the signed-in super_admin is emailed when someone asks for access. */
export async function getAccessRequestNotify(): Promise<boolean> {
  const { enabled } = await apiGet<{ enabled: boolean }>("/api/admin/access-requests/notifications");
  return enabled;
}
