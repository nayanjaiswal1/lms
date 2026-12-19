import { describe, expect, it } from "vite-plus/test";
import { buildRoadmapTree, nextModule } from "@/lib/paths/roadmap-tree";
import type { PathItem } from "@/lib/server/paths";

function item(id: string, order: number, path: string[], status: PathItem["status"] = "new"): PathItem {
  return { id, order_index: order, group_path: path, status, title: id } as PathItem;
}

describe("buildRoadmapTree", () => {
  it("groups by path in order_index order and attaches group_meta", () => {
    const tree = buildRoadmapTree(
      [item("c", 3, ["B", "b1"]), item("a", 1, ["A", "a1"]), item("b", 2, ["A", "a1"]), item("d", 4, ["A", "a2"])],
      { A: { description: "d", estimated_weeks: 2 }, "A/a1": { estimated_hours: 5 } },
    );
    expect(tree.map((p) => p.title)).toEqual(["A", "B"]);
    expect(tree[0].estimatedWeeks).toBe(2);
    expect(tree[0].milestones.map((m) => [m.title, m.items.map((i) => i.id), m.estimatedHours])).toEqual([
      ["a1", ["a", "b"], 5],
      ["a2", ["d"], null],
    ]);
  });

  it("keeps modules directly under a phase and unpathed items in Other", () => {
    const tree = buildRoadmapTree([item("a", 1, ["A"]), item("z", 2, [])]);
    expect(tree[0].milestones[0].title).toBe("");
    expect(tree[1].title).toBe("Other");
  });

  it("finds the first module not done", () => {
    const tree = buildRoadmapTree([item("a", 1, ["A", "m"], "known"), item("b", 2, ["A", "m"])]);
    expect(nextModule(tree)?.item.id).toBe("b");
    expect(nextModule(buildRoadmapTree([item("a", 1, ["A"], "known")]))).toBeNull();
  });
});
