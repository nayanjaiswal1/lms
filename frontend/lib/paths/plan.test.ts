import { describe, expect, it } from "vite-plus/test";
import { applyItemPatch, dueLabel, readItemForm, safeHref, toIsoDate } from "@/lib/paths/plan";

const form = (fields: Record<string, string>) => {
  const fd = new FormData();
  for (const [k, v] of Object.entries(fields)) fd.set(k, v);
  return fd;
};

describe("readItemForm", () => {
  it("turns the 1-based Day into day_offset and empties into null", () => {
    const { values, errors } = readItemForm(form({ title: " Read ch. 1 ", day: "1", cue_text: "", estimated_minutes: "" }));
    expect(errors).toEqual({});
    expect(values).toMatchObject({ title: "Read ch. 1", day_offset: 0, cue_text: null, estimated_minutes: null });
  });

  it("rejects out-of-range numbers and non-http links", () => {
    const { errors } = readItemForm(form({ title: "x", day: "1097", estimated_minutes: "0", external_url: "javascript:alert(1)" }));
    expect(Object.keys(errors).sort()).toEqual(["day_offset", "estimated_minutes", "external_url"]);
  });
});

describe("applyItemPatch", () => {
  it("moves due_on with day_offset and clears it with the day", () => {
    const item: { day_offset: number | null; due_on: string | null; title: string } = {
      day_offset: 2,
      due_on: "2026-01-12",
      title: "a",
    };
    expect(applyItemPatch(item, { day_offset: 5 })).toMatchObject({ day_offset: 5, due_on: "2026-01-15" });
    expect(applyItemPatch(item, { day_offset: null }).due_on).toBeNull();
    expect(applyItemPatch(item, { title: "b" }).due_on).toBe("2026-01-12");
  });
});

describe("safeHref", () => {
  it("keeps only http(s) links", () => {
    expect(safeHref("https://x.dev/a")).toBe("https://x.dev/a");
    expect(safeHref("javascript:alert(1)")).toBeUndefined();
    expect(safeHref(null)).toBeUndefined();
  });
});

describe("dueLabel", () => {
  const today = new Date(2026, 10, 4);
  it("states a missed date neutrally", () => {
    expect(dueLabel("2026-11-02", today, "en-US")).toBe("Was due Mon, Nov 2");
    expect(dueLabel("2026-11-04", today, "en-US")).toBe("Due today");
    expect(dueLabel("2026-11-06", today, "en-US")).toBe("Due Fri, Nov 6");
  });
  it("formats local dates round trip", () => {
    expect(toIsoDate(today)).toBe("2026-11-04");
  });
});
