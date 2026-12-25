import { describe, expect, it } from "vite-plus/test";

import { bestYearlySaving, hasBothIntervals, offerFor, yearlySavingPercent } from "./plans";
import type { PlanOffer } from "./types";

const offer = (tier_id: string, interval: "month" | "year", amount_cents: number, currency = "INR"): PlanOffer => ({
  tier_id, tier_name: tier_id, interval, currency, amount_cents, trial_days: 0,
});

describe("plan offers", () => {
  it("never claims a bigger yearly saving than the buyer gets", () => {
    expect(yearlySavingPercent([offer("pro", "month", 49900), offer("pro", "year", 479900)])).toBe(19);
    expect(yearlySavingPercent([offer("pro", "month", 100), offer("pro", "year", 1300)])).toBe(0);
    expect(yearlySavingPercent([offer("pro", "month", 100), offer("pro", "year", 600, "USD")])).toBe(0);
    expect(yearlySavingPercent([offer("pro", "year", 600)])).toBe(0);
  });

  it("compares a yearly price only with the same plan", () => {
    expect(bestYearlySaving([offer("plus", "month", 100), offer("pro", "year", 600)])).toBe(0);
    expect(bestYearlySaving([])).toBe(0);
  });

  it("falls back to the interval a plan is sold in", () => {
    const only = [offer("plus", "month", 100)];
    expect(offerFor(only, "year")?.interval).toBe("month");
    expect(hasBothIntervals(only)).toBe(false);
  });
});
