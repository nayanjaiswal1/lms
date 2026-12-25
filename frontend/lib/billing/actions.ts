"use server";

import { cookies } from "next/headers";
import { revalidatePath } from "next/cache";
import { apiAction, apiActionPage, type ActionResult } from "@/lib/server/api";
import type { Page } from "@nayanjaiswal1/kit/lib/pagination";
import ROUTES from "@/lib/routes";
import { REFERRAL_COOKIE } from "./referral-cookie";
import type { BillingProfile, EarningEntry, EarningSource, Invoice, Payout, RevenueSettings, RevenueShare, TaxQuote, TaxRate } from "./types";

async function save<T = undefined>(method: string, path: string, body: unknown, page: string): Promise<ActionResult<T>> {
  const result = await apiAction<T>(method, path, body);
  if (result.ok) revalidatePath(page);
  return result;
}

export async function saveBillingProfileAction(input: BillingProfile): Promise<ActionResult<BillingProfile>> {
  return save("PUT", "/api/me/billing-profile", input, ROUTES.INVOICES);
}

export async function taxQuoteAction(amountCents: number): Promise<ActionResult<TaxQuote>> {
  return apiAction("GET", `/api/me/tax-quote?amount_cents=${amountCents}`);
}

export async function loadMoreInvoicesAction(cursor: string): Promise<ActionResult<Page<Invoice>>> {
  return apiActionPage("/api/me/invoices", cursor);
}

export async function redeemGiftAction(code: string): Promise<ActionResult<{ course_slug: string }>> {
  return save("POST", "/api/gifts/redeem", { code }, ROUTES.COURSES);
}

export async function loadMoreEntriesAction(cursor: string): Promise<ActionResult<Page<EarningEntry>>> {
  return apiActionPage("/api/me/earnings/entries", cursor);
}

export async function loadMoreMyPayoutsAction(cursor: string): Promise<ActionResult<Page<Payout>>> {
  return apiActionPage("/api/me/payouts", cursor);
}

export async function requestPayoutAction(source: EarningSource): Promise<ActionResult> {
  return save("POST", "/api/me/payouts", { source }, ROUTES.EARNINGS);
}

export async function savePayoutMethodAction(details: string): Promise<ActionResult> {
  return save("PUT", "/api/me/payout-method", { details }, ROUTES.EARNINGS);
}

export async function joinReferralsAction(): Promise<ActionResult> {
  return save("POST", "/api/me/referral", {}, ROUTES.EARNINGS);
}

export async function claimReferralAction(): Promise<void> {
  const store = await cookies();
  const code = store.get(REFERRAL_COOKIE)?.value;
  if (!code) return;
  const result = await apiAction("POST", "/api/me/referral/claim", { code });
  if (result.ok || result.status === 404) store.delete(REFERRAL_COOKIE);
}

export async function loadMoreOrgPayoutsAction(cursor: string): Promise<ActionResult<Page<Payout>>> {
  return apiActionPage("/api/org/payouts", cursor);
}

export async function settlePayoutAction(id: string, paid: boolean, note: string): Promise<ActionResult> {
  return save("POST", `/api/org/payouts/${id}/settle`, { paid, note }, ROUTES.ORG_SETTINGS_REVENUE);
}

export async function saveRevenueSettingsAction(input: RevenueSettings): Promise<ActionResult<RevenueSettings>> {
  return save("PUT", "/api/org/revenue-settings", input, ROUTES.ORG_SETTINGS_REVENUE);
}

export async function saveRevenueSharesAction(courseId: string, shares: RevenueShare[]): Promise<ActionResult> {
  return apiAction("PUT", `/api/courses/${courseId}/revenue-shares`, { shares });
}

export async function loadMoreTaxRatesAction(cursor: string): Promise<ActionResult<Page<TaxRate>>> {
  return apiActionPage("/api/admin/platform/tax-rates", cursor);
}

export async function addTaxRateAction(input: { country: string; region: string; name: string; rate_bp: number }): Promise<ActionResult<TaxRate>> {
  return save("POST", "/api/admin/platform/tax-rates", input, ROUTES.PLATFORM_PAYMENTS_TAXES);
}

export async function setTaxRateActiveAction(id: string, active: boolean): Promise<ActionResult> {
  return save("PUT", `/api/admin/platform/tax-rates/${id}/active`, { active }, ROUTES.PLATFORM_PAYMENTS_TAXES);
}
