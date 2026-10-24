import { RouteTabs } from "@/components/layout/route-tabs";
import ROUTES from "@/lib/routes";

export function LabsTabs() {
  return (
    <RouteTabs
      tabs={[
        { label: "Platform labs", href: ROUTES.ADMIN_LABS_PLATFORM },
        { label: "Lab economics", href: ROUTES.PLATFORM_LAB_ECONOMICS },
      ]}
    />
  );
}
