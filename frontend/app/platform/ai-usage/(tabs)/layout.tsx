import { RouteTabs } from "@/components/layout/route-tabs";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import ROUTES from "@/lib/routes";

export default function PlatformAiUsageLayout({ children }: { children: React.ReactNode }) {
  return (
    <div className="page-container">
      <PageHeader
        description="LLM calls, tokens and estimated cost by model, feature and org, plus the quota and budget limits that stopped calls. Costs are USD estimates from the price table."
        title="AI usage"
      />
      <div className="mt-6">
        <RouteTabs
          tabs={[
            { label: "Overview", href: ROUTES.PLATFORM_AI_USAGE, exact: true },
            { label: "By org & budgets", href: ROUTES.PLATFORM_AI_USAGE_ORGS },
          ]}
        />
        {children}
      </div>
    </div>
  );
}
