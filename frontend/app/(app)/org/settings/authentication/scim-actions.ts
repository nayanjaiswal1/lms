"use server";

import { revalidatePath } from "next/cache";
import { apiAction, type ActionResult } from "@/lib/server/api";
import ROUTES from "@/lib/routes";
import type { ScimConfig } from "@/lib/orgs/types";

/** Creates the org's SCIM token, replacing (revoking) any existing one. The secret is in the result once. */
export async function issueScimTokenAction(): Promise<ActionResult<ScimConfig>> {
  const result = await apiAction<ScimConfig>("POST", "/api/org/scim/token");
  if (result.ok) revalidatePath(ROUTES.ORG_SETTINGS_AUTH);
  return result;
}

export async function revokeScimTokenAction(): Promise<ActionResult> {
  const result = await apiAction("DELETE", "/api/org/scim/token");
  if (result.ok) revalidatePath(ROUTES.ORG_SETTINGS_AUTH);
  return result;
}
