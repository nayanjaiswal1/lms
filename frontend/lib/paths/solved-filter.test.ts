import { describe, expect, it } from "vite-plus/test";
import { lastDays, parseSolvedRange, solvedInRange } from "@/lib/paths/solved-filter";

describe("solved-on filter", () => {
  it("parses a single day, a range, a reversed range, and rejects junk", () => {
    expect(parseSolvedRange("2026-11-05")).toEqual({ from: "2026-11-05", to: "2026-11-05" });
    expect(parseSolvedRange("2026-11-01..2026-11-09")).toEqual({ from: "2026-11-01", to: "2026-11-09" });
    expect(parseSolvedRange("2026-11-09..2026-11-01")).toEqual({ from: "2026-11-01", to: "2026-11-09" });
    expect(parseSolvedRange("nope")).toBeNull();
    expect(parseSolvedRange(null)).toBeNull();
  });

  it("includes both bounds by local day and drops unsolved items", () => {
    const range = { from: "2026-11-05", to: "2026-11-06" };
    const done = (solved_at: string | null) => ({ status: "done" as const, solved_at });
    expect(solvedInRange(done("2026-11-05T00:30:00"), range)).toBe(true);
    expect(solvedInRange(done("2026-11-06T23:30:00"), range)).toBe(true);
    expect(solvedInRange(done("2026-11-07T00:00:00"), range)).toBe(false);
    expect(solvedInRange(done(null), range)).toBe(false);
    expect(solvedInRange({ status: "todo", solved_at: "2026-11-05T10:00:00" }, range)).toBe(false);
  });

  it("counts a quick pick back from today, today included", () => {
    expect(lastDays(7, new Date("2026-11-09T12:00:00"))).toEqual({ from: "2026-11-03", to: "2026-11-09" });
  });
});
