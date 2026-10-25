import { describe, expect, it } from "vite-plus/test";
import { formatDuration, splitDays, toDays } from "@/lib/paths/duration";

describe("duration", () => {
  it("converts to whole days, capped, and ignores junk", () => {
    expect(toDays("12", "weeks")).toBe(84);
    expect(toDays("3", "months")).toBe(90);
    expect(toDays("", "days")).toBe(0);
    expect(toDays("-2", "weeks")).toBe(0);
    expect(toDays("999", "months")).toBe(1095);
  });

  it("reads days back in the unit a person would say", () => {
    expect(formatDuration(84)).toBe("12 weeks");
    expect(formatDuration(90)).toBe("3 months");
    expect(formatDuration(7)).toBe("1 week");
    expect(formatDuration(10)).toBe("10 days");
    expect(splitDays(null)).toEqual({ value: "", unit: "weeks" });
  });
});
