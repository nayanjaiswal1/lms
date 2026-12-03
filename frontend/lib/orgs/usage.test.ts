import { describe, expect, it } from "vite-plus/test";

import { nearLimit, usagePercent } from "@/lib/orgs/usage";

describe("org usage thresholds", () => {
  it("warns from 80% and ranks fullest first", () => {
    const usage = [
      { key: "a", used: 79, limit: 100 },
      { key: "b", used: 80, limit: 100 },
      { key: "c", used: 120, limit: 100 },
      { key: "d", used: 5_000, limit: null },
    ];
    expect(nearLimit(usage).map((s) => s.key)).toEqual(["c", "b"]);
    expect(usagePercent(usage[2])).toBe(100);
  });

  it("treats a zero limit as full", () => {
    expect(usagePercent({ key: "a", used: 0, limit: 0 })).toBe(100);
  });
});
