import type { ReactNode } from "react";
import { redirect } from "next/navigation";
import { OrgSettingsNav } from "./org-nav";
import ROUTES from "@/lib/routes";
import { requireAnyPermission } from "@/lib/server/permissions";
import { ORG_SETTINGS_ACCESS } from "@/lib/org-settings-nav";
import { getCurrentOrgId } from "@/lib/server/claims";
import { getOrgUsage } from "@/lib/orgs/server";
import { UsageBanner } from "@/components/orgs/usage-banner";


export default async function OrgSettingsLayout({
  children,
}: {
  children: ReactNode;
}) {
  const orgId = await getCurrentOrgId();
  if (!orgId) redirect(ROUTES.ORG_SELECT);

  await requireAnyPermission(ORG_SETTINGS_ACCESS);
  const usage = await getOrgUsage();

  return (
    <div className="page-container min-h-dvh">
      <div className="py-6 lg:py-10">
        <h1 className="page-title mb-6">
          Organisation Settings
        </h1>

        <UsageBanner usage={usage} />

        <OrgSettingsNav variant="mobile" />

        <div className="lg:flex lg:gap-8">
          <OrgSettingsNav variant="desktop" />
          <main className="flex-1 min-w-0">{children}</main>
        </div>
      </div>
    </div>
  );
}
