import { describe, expect, it } from "vite-plus/test";
import { monthRange, parseCalendarMonth, shiftMonth } from "@/lib/diary/calendar-month";

describe("calendar month", () => {
  const latest = { year: 2026, month: 10 };

  it("reads ?month=, falls back to the entry's month, and never goes past the latest month", () => {
    expect(parseCalendarMonth("2026-03", "2026-10-20", latest)).toEqual({ year: 2026, month: 3 });
    expect(parseCalendarMonth("2026-13", "2026-10-20", latest)).toEqual({ year: 2026, month: 10 });
    expect(parseCalendarMonth(undefined, "2025-12-31", latest)).toEqual({ year: 2025, month: 12 });
    expect(parseCalendarMonth("2027-01", "2026-10-20", latest)).toEqual(latest);
  });

  it("shifts across year boundaries", () => {
    expect(shiftMonth({ year: 2026, month: 1 }, -1)).toEqual({ year: 2025, month: 12 });
    expect(shiftMonth({ year: 2025, month: 12 }, 1)).toEqual({ year: 2026, month: 1 });
  });

  it("spans the whole month, leap February included", () => {
    expect(monthRange({ year: 2028, month: 2 })).toEqual({ from: "2028-02-01", to: "2028-02-29" });
    expect(monthRange({ year: 2026, month: 4 })).toEqual({ from: "2026-04-01", to: "2026-04-30" });
  });
});
