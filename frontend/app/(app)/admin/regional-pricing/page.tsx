import { notFound } from "next/navigation";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import { getMyPermissions } from "@/lib/server/permissions";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import { getRegionalPricing } from "@/lib/server/regional-pricing";
import { RegionalPricingForm } from "./regional-pricing-form";
import { RegionalPricingTable } from "./regional-pricing-table";

export const metadata = { title: "Regional pricing" };

export default async function RegionalPricingPage() {
  const myPerms = await getMyPermissions();
  if (!myPerms.includes(PERMISSIONS.PAYMENTS.MANAGE_REGIONAL_PRICING)) {
    notFound();
  }
  const view = await getRegionalPricing();

  return (
    <div className="page-container space-y-6">
      <PageHeader
        title="Regional pricing"
        description="Lower course prices for learners in countries with lower purchasing power. The billing country is checked at payment."
      />
      <RegionalPricingForm settings={view.settings} />
      <RegionalPricingTable countries={view.countries} enabled={view.settings.enabled} />
    </div>
  );
}
