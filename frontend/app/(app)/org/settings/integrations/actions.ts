"use server";

import { revalidatePath } from "next/cache";
import { apiAction, type ActionResult } from "@/lib/server/api";
import ROUTES from "@/lib/routes";
import { toGatedState, type GatedState } from "@/lib/change-requests";

export async function saveAIConnectorConfigAction(formData: FormData): Promise<GatedState> {
  const orgId = formData.get("org_id") as string | null;
  const enabled = formData.get("enabled") === "true";

  if (!orgId) return { outcome: "error", error: "Missing organization ID." };

  const result = await apiAction("PATCH", `/api/orgs/${orgId}/ai-connector-config`, { enabled });
  revalidatePath(ROUTES.ORG_SETTINGS_INTEGRATIONS);
  return toGatedState(result, "Failed to save AI connector configuration.");
}

export async function connectMeetingProviderAction(provider: string): Promise<ActionResult<{ authorize_url: string }>> {
  return apiAction<{ authorize_url: string }>("POST", `/api/org/meeting-providers/${encodeURIComponent(provider)}/connect`);
}

export async function disconnectMeetingProviderAction(provider: string): Promise<ActionResult<undefined>> {
  const result = await apiAction("DELETE", `/api/org/meeting-providers/${encodeURIComponent(provider)}`);
  if (result.ok) revalidatePath(ROUTES.ORG_SETTINGS_INTEGRATIONS);
  return result;
}

export async function setDefaultMeetingProviderAction(provider: string): Promise<ActionResult<undefined>> {
  const result = await apiAction("PUT", "/api/org/meeting-providers/default", { provider });
  if (result.ok) revalidatePath(ROUTES.ORG_SETTINGS_INTEGRATIONS);
  return result;
}
