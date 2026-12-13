"use server";

import { revalidatePath } from "next/cache";
import { apiAction } from "@/lib/server/api";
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
