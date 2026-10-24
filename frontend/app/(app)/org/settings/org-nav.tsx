"use client";

import { SettingsMobileNav, SettingsDesktopNav } from "@/app/(app)/settings/_components/settings-nav";
import { usePermissions } from "@/lib/auth/permissions";
import { visibleOrgSettingsNav } from "@/lib/org-settings-nav";

export function OrgSettingsNav({ variant }: { variant: "mobile" | "desktop" }) {
  const groups = [{ label: "Organisation", items: visibleOrgSettingsNav(usePermissions()) }];
  return variant === "mobile" ? <SettingsMobileNav groups={groups} /> : <SettingsDesktopNav groups={groups} />;
}
