import "server-only";
import { getFeatureConfig } from "@/lib/server/features";
import { getMyPermissions } from "@/lib/server/permissions";
import { getCurrentUser } from "@/lib/server/auth";
import { getCurrentOrgId } from "@/lib/server/claims";
import { getI18n } from "@/lib/server/i18n";
import { isPlatformStaff } from "@/lib/platform";
import { unavailableNotice, type UnavailableNotice } from "@/lib/unavailable";

export async function getUnavailableNotice(reason: string | undefined, feature: string | undefined): Promise<UnavailableNotice> {
  const [{ orgFeatures }, permissions, user, orgId, i18n] = await Promise.all([
    getFeatureConfig(),
    getMyPermissions(),
    getCurrentUser(),
    getCurrentOrgId(),
    getI18n(),
  ]);
  return unavailableNotice({ reason, feature, orgFeatures, permissions, platformStaff: isPlatformStaff(user), orgId }, i18n);
}
