import { describe, expect, it } from "vite-plus/test";
import { lastChanges, lockedIds, nextUp, notTickableReason, sectionGroups, toTrackerItems } from "@/lib/courses/tracker";
import type { CourseModule, CourseSection } from "@/lib/server/courses";

const mod = (id: string, extra: Partial<CourseModule> = {}) => ({ id, title: id, type: "notes", position: 1, ...extra }) as CourseModule;
const section = (title: string, modules: CourseModule[], group_title: string | null = null) =>
  ({ id: title, title, group_title, modules }) as CourseSection;

describe("lockedIds", () => {
  const sections = [section("A", [mod("a1"), mod("a2", { type: "lab", lab_is_required: false }), mod("a3")]), section("B", [mod("b1")])];

  it("locks everything after the first unfinished required module, not the module itself", () => {
    expect([...lockedIds(sections, new Set(), true)]).toEqual(["a2", "a3", "b1"]);
  });

  it("lets an optional lab stay unfinished without closing the course", () => {
    expect([...lockedIds(sections, new Set(["a1", "a3"]), true)]).toEqual([]);
  });

  it("locks a lesson with its own rule even when order is not enforced", () => {
    const own = [section("A", [mod("a1"), mod("a2", { locked: true, lock_reason: "Opens later" }), mod("a3")])];
    expect([...lockedIds(own, new Set(), false)]).toEqual(["a2"]);
  });

  it("locks nothing on a course that does not enforce order", () => {
    expect(lockedIds(sections, new Set(), false).size).toBe(0);
  });
});

describe("nextUp", () => {
  it("skips finished and locked modules", () => {
    const sections = [section("A", [mod("a1"), mod("a2")])];
    expect(nextUp(sections, new Set(["a1"]), new Set())?.id).toBe("a2");
    expect(nextUp(sections, new Set(["a1"]), new Set(["a2"]))).toBeNull();
  });
});

describe("notTickableReason", () => {
  it("allows plain reading and blocks what the server completes itself", () => {
    expect(notTickableReason(mod("n"))).toBeNull();
    expect(notTickableReason(mod("l", { type: "lab" }))).not.toBeNull();
    expect(notTickableReason(mod("a", { type: "assessment" }))).not.toBeNull();
    expect(notTickableReason(mod("k", { knowledge_check: [{}] }))).not.toBeNull();
    const inline = mod("i", { content_body: "Intro\n```knowledge-check\n{}\n```" });
    expect(notTickableReason(inline)).not.toBeNull();
    expect(notTickableReason(inline, false)).toBeNull();
    expect(notTickableReason(mod("r", { lab_id: "x", lab_is_required: true }))).not.toBeNull();
  });
});

describe("sections as groups", () => {
  it("numbers repeated section titles so each keeps its own group", () => {
    const sections = [section("Intro", [mod("a")]), section("Intro", [mod("b")])];
    const groups = sectionGroups(sections, toTrackerItems("c", sections, []));
    expect(groups.map((g) => g.label)).toEqual(["Intro", "Intro (2)"]);
  });

  it("puts the group heading on the first visible section of a run", () => {
    const sections = [section("A", [mod("a")], "Basics"), section("B", [mod("b")], "Basics")];
    const items = toTrackerItems("c", sections, []).filter((i) => i.id === "b");
    expect(sectionGroups(sections, items).map((g) => g.eyebrow)).toEqual(["Basics"]);
  });
});

describe("lastChanges", () => {
  it("keeps the last tick or untick per module, in first-touched order", () => {
    const status = (s: "known" | "new") => ({ type: "status" as const, status: s });
    const out = lastChanges([
      { topic_tag: "a", ops: [status("known"), status("new")] },
      { topic_tag: "b", ops: [status("known")] },
    ]);
    expect(out).toEqual([
      { moduleId: "a", completed: false },
      { moduleId: "b", completed: true },
    ]);
  });
});
