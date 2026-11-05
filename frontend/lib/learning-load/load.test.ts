import { describe, expect, it } from "vite-plus/test";

import { buildLoadItems, isOverloaded, wouldOverload } from "@/lib/learning-load/load";
import type { Enrollment } from "@/lib/server/courses";
import type { UserPathSummary } from "@/lib/server/paths";

const course = (id: string, completed: number, total: number, completedAt: string | null = null) =>
  ({ id, completed_at: completedAt, course: { id, title: id, slug: id }, progress: { completed, total, pct: total ? (completed / total) * 100 : 0 } }) as unknown as Enrollment;
const path = (id: string, p: Partial<UserPathSummary>) => ({ id, name: id, slug: id, item_count: 10, solved_count: 0, role: "subscriber", status: "active", ...p }) as UserPathSummary;

describe("buildLoadItems", () => {
  it("counts unfinished courses and unfinished active paths, nearest to done first", () => {
    const items = buildLoadItems(
      [course("c-half", 5, 10), course("c-done", 10, 10), course("c-cert", 3, 10, "2026-01-01"), course("c-new", 0, 0)],
      [
        path("r-active", { solved_count: 8, role: "owner" }),
        path("r-archived", { status: "archived", solved_count: 8, role: "owner" }),
        path("l-open", { solved_count: 2 }),
        path("l-finished", { solved_count: 10 }),
        path("l-owned", { solved_count: 1, role: "owner" }),
      ],
    );
    expect(items.map((i) => i.id)).toEqual(["r-active", "c-half", "l-open", "l-owned", "c-new"]);
    expect(items.find((i) => i.id === "l-owned")?.pause).toBe("archive");
    expect(items.find((i) => i.id === "l-open")?.pause).toBe("untrack");
    expect(items.find((i) => i.id === "r-active")?.pause).toBe("archive");
  });
});

describe("overload thresholds", () => {
  const items = (n: number) => buildLoadItems(Array.from({ length: n }, (_, i) => course(`c${i}`, 1, 10)), []);
  it("asks before the 4th and notes the dashboard from the 4th, unless reminders are off", () => {
    expect(wouldOverload({ items: items(2), remind: true })).toBe(false);
    expect(wouldOverload({ items: items(3), remind: true })).toBe(true);
    expect(isOverloaded({ items: items(3), remind: true })).toBe(false);
    expect(isOverloaded({ items: items(4), remind: true })).toBe(true);
    expect(wouldOverload({ items: items(9), remind: false })).toBe(false);
  });
});
