"use server";

import { revalidatePath } from "next/cache";
import { apiAction } from "@/lib/server/api";
import ROUTES from "@/lib/routes";
import { toGatedState, type GatedState } from "@/lib/change-requests";

export async function saveAuthConfigAction(formData: FormData): Promise<GatedState> {
  const orgId = formData.get("org_id") as string | null;
  const ssoEnabled = formData.get("sso_enabled") === "true";
  const ssoProvider = formData.get("sso_provider") as string | null;

  if (!orgId) return { outcome: "error", error: "Missing organization ID." };

  const payload: Record<string, unknown> = {
    sso_enabled: ssoEnabled,
  };
  if (ssoEnabled && ssoProvider) {
    payload.sso_provider = ssoProvider;
  } else {
    payload.sso_provider = null;
  }

  const result = await apiAction("PATCH", `/api/orgs/${orgId}/auth-config`, payload);
  revalidatePath(ROUTES.ORG_SETTINGS_AUTH);
  return toGatedState(result, "Failed to save authentication configuration.");
}
