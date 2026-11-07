import { describe, expect, it } from "vite-plus/test";
import { applyEditKey } from "./editor-keys";

const tab = { key: "Tab", shift: false, mod: false };

describe("applyEditKey", () => {
  it("Shift+Tab outdents every selected line by one step and never past column 0", () => {
    const value = "    a\n  b\nc";
    const r = applyEditKey({ ...tab, shift: true }, { value, start: 0, end: value.length }, "python");
    expect(r?.value).toBe("a\nb\nc");
  });

  it("Tab with a selection indents each non-empty line; without one it inserts an indent", () => {
    expect(applyEditKey(tab, { value: "a\n\nb", start: 0, end: 4 }, "javascript")?.value).toBe("  a\n\n  b");
    expect(applyEditKey(tab, { value: "ab", start: 1, end: 1 }, "python")).toEqual({ value: "a    b", start: 5, end: 5 });
  });

  it("Enter keeps indentation and deepens after a colon or bracket", () => {
    expect(applyEditKey({ key: "Enter", shift: false, mod: false }, { value: "  if x:", start: 7, end: 7 }, "python")?.value).toBe("  if x:\n      ");
  });

  it("Ctrl+/ comments then uncomments the selected lines", () => {
    const slash = { key: "/", shift: false, mod: true };
    const on = applyEditKey(slash, { value: "a\n  b", start: 0, end: 5 }, "python");
    if (!on) throw new Error("Ctrl+/ produced no edit");
    expect(on.value).toBe("# a\n  # b");
    expect(applyEditKey(slash, { ...on, start: 0, end: on.value.length }, "python")?.value).toBe("a\n  b");
  });

  it("ignores ordinary keys", () => {
    expect(applyEditKey({ key: "a", shift: false, mod: false }, { value: "", start: 0, end: 0 }, "python")).toBeNull();
  });
});
