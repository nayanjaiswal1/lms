import "server-only";

import { apiGet } from "@/lib/server/api";
import type { ChangeRequest, ChangeRequestStatus } from "@/lib/change-requests";
import type { PlatformRole } from "@/lib/platform";

export interface PlatformStaffMember {
  id: string;
  name: string;
  email: string;
  platform_role: PlatformRole;
}

/** An org's own requests, newest first. */
export async function getOrgChangeRequests(orgId: string, status?: ChangeRequestStatus): Promise<ChangeRequest[]> {
  const query = status ? `?status=${status}` : "";
  return apiGet<ChangeRequest[]>(`/api/orgs/${orgId}/change-requests${query}`);
}

/** The platform inbox: `pending` for the queue, `all` for history. */
export async function getAdminChangeRequests(status: "pending" | "all"): Promise<ChangeRequest[]> {
  return apiGet<ChangeRequest[]>(`/api/admin/change-requests?status=${status}`);
}

export async function getPlatformStaff(): Promise<PlatformStaffMember[]> {
  return apiGet<PlatformStaffMember[]>("/api/admin/platform/staff");
}
