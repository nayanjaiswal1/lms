import { describe, expect, it } from "vite-plus/test";
import { groupSections } from "@/lib/courses/section-groups";

const s = (title: string, group_title: string | null) => ({ title, group_title });

describe("groupSections", () => {
  it("shows each group heading once when its sections are not next to each other", () => {
    const out = groupSections([s("a", "Core"), s("b", "Extra"), s("c", "Core"), s("d", null)]);
    expect(out.map((g) => g.section.title)).toEqual(["a", "c", "b", "d"]);
    expect(out.filter((g) => g.isGroupStart).map((g) => g.section.group_title)).toEqual(["Core", "Extra"]);
  });
});
