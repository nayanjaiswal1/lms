import { cache } from "react";
import { redirect } from "next/navigation";
import { getBootstrap } from "@/lib/server/bootstrap";
import { type Feature, type LockedFeatureInfo } from "@/lib/features";
import ROUTES from "@/lib/routes";

export interface FeatureConfig {
  orgFeatures:  Feature[];
  entitlements: Feature[];
  lockedInfo:   Partial<Record<Feature, LockedFeatureInfo>>;
}

const EMPTY_CONFIG: FeatureConfig = { orgFeatures: [], entitlements: [], lockedInfo: {} };

export const getFeatureConfig = cache(async (): Promise<FeatureConfig> => {
  return (await getBootstrap()).features ?? EMPTY_CONFIG;
});

function featureUnavailable(feature: Feature): never {
  redirect(`${ROUTES.UNAVAILABLE}?reason=feature&feature=${feature}`);
}

export async function requireOrgFeature(feature: Feature): Promise<void> {
  const { orgFeatures } = await getFeatureConfig();
  if (!orgFeatures.includes(feature)) featureUnavailable(feature);
}

export async function requireAccess(feature: Feature): Promise<void> {
  const { orgFeatures, entitlements, lockedInfo } = await getFeatureConfig();
  if (!orgFeatures.includes(feature)) featureUnavailable(feature);
  if (entitlements.includes(feature)) return;
  if (lockedInfo[feature]) redirect(`${ROUTES.BILLING}?feature=${feature}`);
  featureUnavailable(feature);
}
