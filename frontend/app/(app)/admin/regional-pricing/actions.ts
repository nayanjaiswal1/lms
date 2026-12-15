"use server";

import { revalidatePath } from "next/cache";
import { apiAction, type ActionResult } from "@/lib/server/api";
import type { RegionalPricingSettings, RegionalPricingView } from "@/lib/server/regional-pricing";
import ROUTES from "@/lib/routes";

export async function saveRegionalPricingAction(
  settings: RegionalPricingSettings,
): Promise<ActionResult<RegionalPricingView>> {
  const result = await apiAction<RegionalPricingView>("PUT", "/api/org/regional-pricing", settings);
  if (result.ok) revalidatePath(ROUTES.ADMIN_REGIONAL_PRICING);
  return result;
}
