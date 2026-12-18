"use server";

import { apiAction, type ActionResult } from "@/lib/server/api";

export interface MyRole {
  id: string;
  name: string;
  active: boolean;
}

export async function listMyRolesAction(): Promise<ActionResult<{ roles: MyRole[] }>> {
  return apiAction<{ roles: MyRole[] }>("GET", "/api/me/roles");
}

export async function setActiveRoleAction(roleId: string | null): Promise<ActionResult> {
  return apiAction("PUT", "/api/me/active-role", { role_id: roleId });
}
