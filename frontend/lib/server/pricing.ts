import "server-only";

import { apiGet, apiGetPublic } from "@/lib/server/api";

export interface PricingTier {
  id: string;
  audience: "individual" | "org";
  position: number;
  name: string;
  price: string;
  billing_note: string;
  tagline: string;
  features: string[];
  cta_label: string;
  cta_disabled: boolean;
  cta_href?: string;
  highlighted: boolean;
  updated_at: string;
}

export async function getPublicPricingTiers(audience: "individual" | "org"): Promise<PricingTier[]> {
  const data = await apiGetPublic<{ tiers: PricingTier[] }>(
    `/api/public/pricing?audience=${audience}`,
    { revalidate: 60 },
  );
  return data.tiers;
}

export async function getAdminPricingTiers(): Promise<PricingTier[]> {
  const { tiers } = await apiGet<{ tiers: PricingTier[] }>("/api/admin/pricing");
  return tiers;
}
