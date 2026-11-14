import { describe, expect, it } from "vite-plus/test";
import { buildInsights } from "@/lib/paths/insights";
import type { PathItem } from "@/lib/server/paths";

const STEPS = [1, 3];
const NOW = new Date("2026-03-10T12:00:00");
const day = (n: number) => new Date(NOW.getTime() + n * 86_400_000).toISOString();

function item(over: Partial<PathItem>): PathItem {
  return {
    id: "1", path_id: "s", title: "T", topic_tag: "t", category: "Arrays", difficulty: "easy", external_url: null, order_index: 1,
    status: "todo", solved_at: null, revision_at: null, review_count: 0, reviews: [], notes: {}, is_starred: false, no_revision: false, solved_elsewhere: false,
    created_at: day(-30), ...over,
  };
}

describe("buildInsights", () => {
  const items = [
    item({ id: "a", status: "done", solved_at: day(-5), revision_at: day(-2) }),
    item({ id: "b", status: "done", solved_at: day(-5), reviews: [day(-4), day(-1)], revision_at: null, category: "Graphs", difficulty: "hard" }),
    item({ id: "c", category: "Graphs", notes: { type: "doc", content: [{ type: "paragraph", content: [{ type: "text", text: "hi" }] }] } }),
    item({ id: "d", notes: { type: "doc", content: [{ type: "paragraph" }] } }),
  ];
  const out = buildInsights(items, STEPS, NOW);

  it("counts solved problems, revisions and real notes", () => {
    expect(out).toMatchObject({ total: 4, solved: 2, revisions: 2, notes: 1 });
  });

  it("buckets solved problems by revision state and tallies topics and difficulty", () => {
    expect(out.buckets).toMatchObject({ overdue: 1, complete: 1 });
    expect(out.byTopic).toEqual([
      { label: "Arrays", done: 1, total: 2 },
      { label: "Graphs", done: 1, total: 2 },
    ]);
    expect(out.byDifficulty.map((d) => d.label)).toEqual(["Easy", "Hard"]);
  });

  it("picks the first unsolved problem and lists due revisions, most overdue first", () => {
    const more = [
      ...items,
      item({ id: "e", status: "done", solved_at: day(-9), revision_at: day(-6), order_index: 5 }),
      item({ id: "f", order_index: 0 }),
    ];
    const r = buildInsights(more, STEPS, NOW);
    expect(r.nextUp?.id).toBe("f");
    expect(r.toRevise.map((d) => [d.item.id, d.daysUntil])).toEqual([["e", -6], ["a", -2]]);
  });

  it("builds a daily cumulative series that ends today and activity by day", () => {
    expect(out.series.at(0)).toMatchObject({ total: 2 });
    expect(out.series.at(-1)).toMatchObject({ date: "2026-03-10", total: 2 });
    expect(out.activity.get("2026-03-05")).toBe(2);
  });
});
