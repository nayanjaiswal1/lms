import "server-only";

import { apiGet, apiGetPublic } from "@/lib/server/api";
import type { PlanOffer, SubscriptionAccount, SubscriptionAdmin, SubscriptionOverview, SubscriptionReport } from "@/lib/subscriptions/types";

const ADMIN = "/api/admin/platform/subscriptions";

export async function getPublicPlanOffers(audience: "individual" | "org"): Promise<PlanOffer[]> {
  return (await apiGetPublic<{ offers: PlanOffer[] }>(`/api/public/subscription-offers?audience=${audience}`, { revalidate: 60 })).offers;
}

export const getSubscription = (account: SubscriptionAccount): Promise<SubscriptionOverview> => apiGet<SubscriptionOverview>(`/api/${account}/subscription`);
export const getSubscriptionAdmin = (): Promise<SubscriptionAdmin> => apiGet<SubscriptionAdmin>(ADMIN);
export const getSubscriptionReport = (): Promise<SubscriptionReport> => apiGet<SubscriptionReport>(`${ADMIN}/report`);
