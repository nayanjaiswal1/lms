"use server";

import { revalidatePath } from "next/cache";
import { apiAction, type ActionResult } from "@/lib/server/api";
import ROUTES from "@/lib/routes";
import type { OrgDataExport, OrgRetention } from "@/lib/orgs/types";

export async function requestOrgExportAction(): Promise<ActionResult<OrgDataExport>> {
  const result = await apiAction<OrgDataExport>("POST", "/api/org/data/exports");
  if (result.ok) revalidatePath(ROUTES.ORG_SETTINGS_DATA);
  return result;
}

export async function saveRetentionAction(input: OrgRetention): Promise<ActionResult<OrgRetention>> {
  const result = await apiAction<OrgRetention>("PUT", "/api/org/data/retention", input);
  if (result.ok) revalidatePath(ROUTES.ORG_SETTINGS_DATA);
  return result;
}
