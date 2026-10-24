import { RouteTabs } from "@/components/layout/route-tabs";
import ROUTES from "@/lib/routes";

export function OrgLabsTabs() {
  return (
    <RouteTabs
      tabs={[
        { label: "Settings", href: ROUTES.ORG_SETTINGS_LABS },
        { label: "Usage", href: ROUTES.ADMIN_LABS_USAGE },
        { label: "Warm pools", href: ROUTES.ADMIN_LABS_WARM_POOLS },
      ]}
    />
  );
}
