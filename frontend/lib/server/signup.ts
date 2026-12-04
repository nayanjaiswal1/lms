import "server-only";

import { apiGet, apiGetPage, apiGetPublic } from "@/lib/server/api";
import { type Page } from "@nayanjaiswal1/kit/lib/pagination";
import type { AccessRequest, SignupMode } from "@/lib/access-requests";

export async function getSignupMode(): Promise<SignupMode> {
  const { mode } = await apiGetPublic<{ mode: SignupMode }>("/api/public/signup-mode", { revalidate: 0 });
  return mode;
}

export async function getPendingAccessRequests(cursor?: string): Promise<Page<AccessRequest>> {
  return apiGetPage<AccessRequest>("/api/admin/access-requests", cursor);
}

export async function getAccessRequestNotify(): Promise<boolean> {
  const { enabled } = await apiGet<{ enabled: boolean }>("/api/admin/access-requests/notifications");
  return enabled;
}
