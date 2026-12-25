import "server-only";

import { apiGet, apiGetPage } from "@/lib/server/api";
import type { Page } from "@nayanjaiswal1/kit/lib/pagination";
import type { CourseRevenue } from "@/lib/orgs/reports";
import type { BillingProfile, EarningEntry, EarningsOverview, Gift, Invoice, Payout, RevenueSettings, RevenueShare, TaxRate } from "./types";

export async function getBillingProfile(): Promise<BillingProfile | null> {
  return (await apiGet<{ profile: BillingProfile | null }>("/api/me/billing-profile")).profile;
}

export const getMyInvoices = (): Promise<Page<Invoice>> => apiGetPage<Invoice>("/api/me/invoices");
export const getInvoice = (id: string): Promise<Invoice> => apiGet<Invoice>(`/api/invoices/${id}`);
export const getMyGifts = (): Promise<Gift[]> => apiGet<Gift[]>("/api/me/gifts");
export const getEarnings = (): Promise<EarningsOverview> => apiGet<EarningsOverview>("/api/me/earnings");
export const getMyCourseRevenue = async (days: number): Promise<CourseRevenue[]> => (await apiGet<{ items: CourseRevenue[] }>(`/api/me/earnings/courses?days=${days}`)).items;
export const getEarningEntries = (): Promise<Page<EarningEntry>> => apiGetPage<EarningEntry>("/api/me/earnings/entries");
export const getMyPayouts = (): Promise<Page<Payout>> => apiGetPage<Payout>("/api/me/payouts");
export const getOrgPayouts = (): Promise<Page<Payout>> => apiGetPage<Payout>("/api/org/payouts");
export const getRevenueSettings = (): Promise<RevenueSettings> => apiGet<RevenueSettings>("/api/org/revenue-settings");
export const getRevenueShares = (courseId: string): Promise<RevenueShare[]> => apiGet<RevenueShare[]>(`/api/courses/${courseId}/revenue-shares`);
export const getTaxRates = (): Promise<Page<TaxRate>> => apiGetPage<TaxRate>("/api/admin/platform/tax-rates");
