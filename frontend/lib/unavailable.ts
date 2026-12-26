import { FEATURE_META, type Feature } from "@/lib/features";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import { createI18n, type I18n } from "@/lib/i18n/translate";
import ROUTES from "@/lib/routes";

export interface UnavailableNotice {
  description: string;
  action?: { label: string; href: string };
}

export interface UnavailableViewer {
  reason: string | undefined;
  feature: string | undefined;
  orgFeatures: readonly string[];
  permissions: readonly string[];
  platformStaff: boolean;
  orgId: string | null;
}

const ASK_ADMIN = "Ask your organization's admin if you need it.";

function featureOf(key: string | undefined): Feature | null {
  return key && Object.hasOwn(FEATURE_META, key) ? (key as Feature) : null;
}

export function unavailableNotice(v: UnavailableViewer, { t, text }: I18n = createI18n("en", null)): UnavailableNotice {
  if (v.reason !== "feature") {
    if (v.permissions.includes(PERMISSIONS.ADMIN.MANAGE_ROLES)) {
      return {
        description: t("Your role in this organization doesn't include the permission this page needs. You can add it to a role under Roles."),
        action: { label: "Open roles", href: ROUTES.ADMIN_RBAC_ROLES },
      };
    }
    return { description: `${t("Your role in this organization doesn't include this page.")} ${t(ASK_ADMIN)}` };
  }

  const feature = featureOf(v.feature);
  const name = text(feature ? FEATURE_META[feature].label : "This feature");
  if (feature && v.orgFeatures.includes(feature)) {
    const canOpenUsers = v.permissions.includes(PERMISSIONS.ADMIN.VIEW_MEMBERS) || v.permissions.includes(PERMISSIONS.ADMIN.MANAGE_MEMBERS);
    if (v.permissions.includes(PERMISSIONS.ADMIN.MANAGE_ORG) && canOpenUsers) {
      return {
        description: t("{name} is on for your organization, but your account doesn't include it. Turn it on for yourself or a member under Users, Manage features.", { name }),
        action: { label: "Open users", href: ROUTES.USERS },
      };
    }
    return { description: `${t("{name} is on for your organization, but your account doesn't include it.", { name })} ${t(ASK_ADMIN)}` };
  }
  if (v.platformStaff && v.orgId) {
    return {
      description: t("{name} is turned off for this organization. Turn it on in the platform's organization features.", { name }),
      action: { label: "Open organization features", href: ROUTES.platformOrgFeatures(v.orgId) },
    };
  }
  if (v.permissions.includes(PERMISSIONS.ADMIN.MANAGE_ORG)) {
    return {
      description: t("{name} is turned off for your organization. Features are switched on by the platform team: ask support to enable {name}.", { name }),
      action: { label: "Contact support", href: ROUTES.SUPPORT },
    };
  }
  return { description: `${t("{name} isn't turned on for your organization.", { name })} ${t(ASK_ADMIN)}` };
}
