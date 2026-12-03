"use server";

import { revalidatePath } from "next/cache";
import { apiAction, type ActionResult } from "@/lib/server/api";
import ROUTES from "@/lib/routes";
import type { OrgSecurityPolicy } from "@/lib/orgs/types";

export interface SecurityPolicyInput {
  require_mfa: boolean;
  mfa_grace_days: number;
  session_max_minutes: number | null;
  session_idle_minutes: number | null;
  ip_allowlist: string[];
  confirm_lockout: boolean;
}

export async function saveSecurityPolicyAction(
  orgId: string,
  input: SecurityPolicyInput,
): Promise<ActionResult<OrgSecurityPolicy>> {
  const result = await apiAction<OrgSecurityPolicy>("PUT", `/api/orgs/${orgId}/auth-policy`, input);
  if (result.ok) revalidatePath(ROUTES.ORG_SETTINGS_AUTH);
  return result;
}
