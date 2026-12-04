import { RouteTabs } from "@/components/layout/route-tabs";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import ROUTES from "@/lib/routes";

export default function PlatformEmailLayout({ children }: { children: React.ReactNode }) {
  return (
    <div className="page-container">
      <PageHeader
        description="Every email the platform sends, where it got to, and the addresses we no longer send to."
        title="Email"
      />
      <div className="mt-6">
        <RouteTabs
          tabs={[
            { label: "Delivery log", href: ROUTES.PLATFORM_EMAIL, exact: true },
            { label: "Suppressions", href: ROUTES.PLATFORM_EMAIL_SUPPRESSIONS },
          ]}
        />
        {children}
      </div>
    </div>
  );
}
