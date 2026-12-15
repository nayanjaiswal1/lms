import "server-only";

import { apiGet } from "@/lib/server/api";

export interface RegionalPricingSettings {
  enabled: boolean;
  min_discount_pct: number;
  max_discount_pct: number;
  overrides: Record<string, number>;
}

export interface RegionalPricingCountry {
  code: string;
  factor: number;
  default: number;
  discount_pct: number;
}

export interface RegionalPricingView {
  settings: RegionalPricingSettings;
  countries: RegionalPricingCountry[];
}

export async function getRegionalPricing(): Promise<RegionalPricingView> {
  return apiGet<RegionalPricingView>("/api/org/regional-pricing");
}
