"use server";

import { revalidatePath } from "next/cache";

import { apiAction, type ActionResult } from "@/lib/server/api";
import type { AdminBanner, Maintenance } from "@/lib/site-status";

// The banner and the maintenance notice sit in the root layout of every page, so refresh them all.
function refresh() {
  revalidatePath("/", "layout");
}

export async function saveSiteBannerAction(input: AdminBanner): Promise<ActionResult<AdminBanner>> {
  const result = await apiAction<AdminBanner>("PUT", "/api/admin/site-status/banner", input);
  if (result.ok) refresh();
  return result;
}

export async function clearSiteBannerAction(): Promise<ActionResult> {
  const result = await apiAction("DELETE", "/api/admin/site-status/banner");
  if (result.ok) refresh();
  return result;
}

export async function setMaintenanceAction(input: Maintenance): Promise<ActionResult<Maintenance>> {
  const result = await apiAction<Maintenance>("PUT", "/api/admin/site-status/maintenance", input);
  if (result.ok) refresh();
  return result;
}
