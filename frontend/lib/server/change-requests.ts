import "server-only";

import { apiGet } from "@/lib/server/api";
import { fetchAllPages, type Page } from "@nayanjaiswal1/kit/lib/pagination";
import type { ChangeRequest, ChangeRequestStatus } from "@/lib/change-requests";
import type { PlatformRole } from "@/lib/platform";

export interface PlatformStaffMember {
  id: string;
  name: string;
  email: string;
  platform_role: PlatformRole;
}

export async function getOrgChangeRequests(orgId: string, status?: ChangeRequestStatus): Promise<ChangeRequest[]> {
  const query = status ? `?status=${status}` : "";
  return fetchAllPages((path) => apiGet<Page<ChangeRequest>>(path), `/api/orgs/${orgId}/change-requests${query}`);
}

export async function getAdminChangeRequests(status: "pending" | "all"): Promise<ChangeRequest[]> {
  return fetchAllPages((path) => apiGet<Page<ChangeRequest>>(path), `/api/admin/change-requests?status=${status}`);
}

export async function getPlatformStaff(): Promise<PlatformStaffMember[]> {
  const { items } = await apiGet<{ items: PlatformStaffMember[] }>("/api/admin/platform/staff");
  return items;
}
