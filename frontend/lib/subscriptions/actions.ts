"use server";

import { revalidatePath } from "next/cache";

import ROUTES from "@/lib/routes";
import { apiAction, type ActionResult } from "@/lib/server/api";
import type { PlanInterval, RoutingRule, SubscriptionAccount, SubscriptionCheckout, SubscriptionSettings } from "./types";

const ADMIN = "/api/admin/platform/subscriptions";

async function save<T = undefined>(method: string, path: string, body: unknown, page: string): Promise<ActionResult<T>> {
  const result = await apiAction<T>(method, path, body);
  if (result.ok) revalidatePath(page);
  return result;
}

const post = <T = undefined>(account: SubscriptionAccount, action: string, body: unknown = {}): Promise<ActionResult<T>> =>
  save<T>("POST", `/api/${account === "org" ? "org" : "me"}/subscription/${action}`, body, account === "org" ? ROUTES.ORG_SETTINGS_USAGE : ROUTES.BILLING);

interface PlanChoice {
  tier_id: string;
  interval: PlanInterval;
  currency: string;
}

export async function startSubscriptionAction(account: SubscriptionAccount, choice: PlanChoice): Promise<ActionResult<SubscriptionCheckout>> {
  return post<SubscriptionCheckout>(account, "checkout", choice);
}

export async function changePlanAction(account: SubscriptionAccount, choice: PlanChoice): Promise<ActionResult> {
  return post(account, "change", choice);
}

export async function undoPlanChangeAction(account: SubscriptionAccount): Promise<ActionResult> {
  return post(account, "undo-change");
}

export async function cancelSubscriptionAction(account: SubscriptionAccount, now: boolean): Promise<ActionResult> {
  return post(account, "cancel", { now });
}

export async function resumeSubscriptionAction(account: SubscriptionAccount): Promise<ActionResult> {
  return post(account, "resume");
}

export async function openBillingPortalAction(account: SubscriptionAccount): Promise<ActionResult<{ url: string }>> {
  return post<{ url: string }>(account, "portal");
}

export async function saveSubscriptionSettingsAction(input: SubscriptionSettings): Promise<ActionResult<SubscriptionSettings>> {
  return save("PUT", `${ADMIN}/settings`, input, ROUTES.PLATFORM_PAYMENTS_SUBSCRIPTIONS);
}

export async function savePaymentRoutingAction(rules: RoutingRule[]): Promise<ActionResult> {
  return save("PUT", `${ADMIN}/routing`, { rules }, ROUTES.PLATFORM_PAYMENTS_SUBSCRIPTIONS);
}

export async function addPlanPriceAction(input: { tier_id: string; provider: string; provider_price_ref: string }): Promise<ActionResult> {
  return save("POST", `${ADMIN}/prices`, input, ROUTES.PLATFORM_PAYMENTS_SUBSCRIPTIONS);
}

export async function removePlanPriceAction(id: string): Promise<ActionResult> {
  return save("DELETE", `${ADMIN}/prices/${id}`, undefined, ROUTES.PLATFORM_PAYMENTS_SUBSCRIPTIONS);
}

export async function saveTrialDaysAction(tierId: string, days: number): Promise<ActionResult> {
  return save("PUT", `${ADMIN}/plans/${encodeURIComponent(tierId)}/trial`, { trial_days: days }, ROUTES.PLATFORM_PAYMENTS_SUBSCRIPTIONS);
}
