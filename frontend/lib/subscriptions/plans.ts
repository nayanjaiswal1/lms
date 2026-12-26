import type { PlanInterval, PlanOffer } from "./types";

export const PLAN_INTERVALS: readonly PlanInterval[] = ["month", "year"];

export const PLAN_INTERVAL_OPTIONS: readonly { value: PlanInterval; label: string }[] = [
  { value: "month", label: "Monthly" },
  { value: "year", label: "Yearly" },
];

export const CHECKOUT_DONE = "done";

export function offersOf<T extends PlanOffer>(offers: readonly T[], tierId: string): T[] {
  return offers.filter((o) => o.tier_id === tierId);
}

export function offerFor<T extends PlanOffer>(offers: readonly T[], interval: PlanInterval): T | undefined {
  return offers.find((o) => o.interval === interval) ?? offers[0];
}

export function hasBothIntervals(offers: readonly PlanOffer[]): boolean {
  return PLAN_INTERVALS.every((i) => offers.some((o) => o.interval === i));
}

export function monthlyCents(offer: PlanOffer): number {
  return offer.interval === "year" ? Math.round(offer.amount_cents / 12) : offer.amount_cents;
}

export function yearlySavingPercent(offers: readonly PlanOffer[]): number {
  const month = offers.find((o) => o.interval === "month");
  const year = offers.find((o) => o.interval === "year" && o.currency === month?.currency);
  if (!month || !year) return 0;
  return Math.max(0, Math.floor((1 - year.amount_cents / (month.amount_cents * 12)) * 100));
}

export function bestYearlySaving(offers: readonly PlanOffer[]): number {
  return Math.max(0, ...offers.map((o) => yearlySavingPercent(offersOf(offers, o.tier_id))));
}
