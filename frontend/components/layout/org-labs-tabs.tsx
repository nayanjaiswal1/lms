import { RouteTabs } from "@/components/layout/route-tabs";
import { getCurrentUser } from "@/lib/server/auth";
import { isPlatformStaff } from "@/lib/platform";
import ROUTES from "@/lib/routes";

export async function OrgLabsTabs() {
  const staff = isPlatformStaff(await getCurrentUser());
  return (
    <RouteTabs
      tabs={[
        { label: "Settings", href: ROUTES.ORG_SETTINGS_LABS },
        { label: "Usage", href: ROUTES.ADMIN_LABS_USAGE },
        ...(staff ? [{ label: "Warm pools", href: ROUTES.ADMIN_LABS_WARM_POOLS }] : []),
      ]}
    />
  );
}
