import { describe, expect, it } from "vite-plus/test";
import { activeDays, missedDays, noteDoc, overloadedDays, plainNote } from "@/lib/paths/learning";

const today = new Date(2026, 10, 10);

describe("missedDays", () => {
  it("counts days behind and moves the first open day onto today", () => {
    const items = [
      { day_offset: 0, due_on: "2026-11-07", status: "todo" as const },
      { day_offset: 1, due_on: "2026-11-08", status: "todo" as const },
      { day_offset: 2, due_on: "2026-11-09", status: "done" as const },
      { day_offset: 3, due_on: "2026-11-10", status: "todo" as const },
    ];
    expect(missedDays(items, today)).toEqual({ count: 2, shiftTo: "2026-11-10" });
  });
  it("is empty when nothing is behind", () => {
    expect(missedDays([{ day_offset: 0, due_on: "2026-11-10", status: "todo" }], today)).toEqual({ count: 0, shiftTo: null });
  });
});

describe("overloadedDays", () => {
  it("lists only days over the limit, 1-based", () => {
    const items = [
      { day_offset: 0, estimated_minutes: 40 },
      { day_offset: 0, estimated_minutes: 30 },
      { day_offset: 1, estimated_minutes: 60 },
    ];
    expect(overloadedDays(items)).toEqual([{ day: 1, minutes: 70 }]);
  });
});

describe("activeDays", () => {
  it("counts distinct days inside the window only", () => {
    const items = [
      { solved_at: "2026-11-10T08:00:00" },
      { solved_at: "2026-11-10T20:00:00" },
      { solved_at: "2026-11-01T08:00:00" },
      { solved_at: "2026-10-01T08:00:00" },
    ];
    expect(activeDays(items, today)).toBe(2);
  });
});

describe("plainNote", () => {
  it("round-trips a one-line note and refuses richer content", () => {
    expect(plainNote(noteDoc("recall me"))).toBe("recall me");
    expect(plainNote(noteDoc(""))).toBe("");
    expect(plainNote({ type: "doc", content: [{ type: "heading" }, { type: "paragraph" }] })).toBeNull();
  });
});
