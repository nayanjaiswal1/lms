import { RouteTabs } from "@/components/layout/route-tabs";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import ROUTES from "@/lib/routes";

export default function PlatformPaymentsLayout({ children }: { children: React.ReactNode }) {
  return (
    <div className="page-container">
      <PageHeader
        description="Every purchase on the platform, the gateway events behind them, and revenue. Amounts are in each purchase's own currency."
        title="Payments"
      />
      <div className="mt-6">
        <RouteTabs
          tabs={[
            { label: "Purchases", href: ROUTES.PLATFORM_PAYMENTS, exact: true },
            { label: "Webhooks", href: ROUTES.PLATFORM_PAYMENTS_WEBHOOKS },
            { label: "Taxes", href: ROUTES.PLATFORM_PAYMENTS_TAXES },
            { label: "Revenue", href: ROUTES.PLATFORM_PAYMENTS_REVENUE },
            { label: "Subscriptions", href: ROUTES.PLATFORM_PAYMENTS_SUBSCRIPTIONS },
          ]}
        />
        {children}
      </div>
    </div>
  );
}
