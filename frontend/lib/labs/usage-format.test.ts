import { describe, expect, it } from "vite-plus/test";
import { containerHours, minutesMatchingTotal } from "./usage-format";

describe("containerHours", () => {
  it("converts seconds to one-decimal hours", () => {
    expect(containerHours(0)).toBe("0.0");
    expect(containerHours(5400)).toBe("1.5");
    expect(containerHours(3600 * 12 + 1000)).toBe("12.3");
  });
  it("clamps negatives", () => {
    expect(containerHours(-5)).toBe("0.0");
  });
});

describe("minutesMatchingTotal", () => {
  it("rounds rows so they add up to the rounded total", () => {
    const rows = [89, 89, 89, 89];
    const minutes = minutesMatchingTotal(rows, 356);
    expect(minutes.reduce((a, b) => a + b, 0)).toBe(6);
    expect(minutes.every((m) => m === 1 || m === 2)).toBe(true);
  });
});
