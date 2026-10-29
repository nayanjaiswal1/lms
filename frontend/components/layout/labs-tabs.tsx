import { RouteTabs } from "@/components/layout/route-tabs";
import { isCurrentUserPlatformOwner } from "@/lib/server/auth";
import ROUTES from "@/lib/routes";

/** Platform labs is owner-only; staff only reach Lab economics, so they get no tab strip. */
export async function LabsTabs() {
  if (!(await isCurrentUserPlatformOwner())) return null;
  return (
    <RouteTabs
      tabs={[
        { label: "Platform labs", href: ROUTES.ADMIN_LABS_PLATFORM },
        { label: "Lab economics", href: ROUTES.PLATFORM_LAB_ECONOMICS },
      ]}
    />
  );
}
