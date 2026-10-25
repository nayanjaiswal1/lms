import { describe, expect, it } from "vite-plus/test";
import { groupItems, groupOptions } from "@/lib/paths/group-items";
import type { PathItem } from "@/lib/server/paths";

const item = (id: string, metadata: PathItem["metadata"]) => ({ id, title: id, metadata }) as PathItem;

describe("metadata groupings", () => {
  const items = [item("a", { day: 10 }), item("b", { day: 2 }), item("c", { day: 10, week: "w1" }), item("d", {})];

  it("offers one option per scalar metadata key beside the built-ins", () => {
    expect(groupOptions(items, "Phase").map((o) => o.value)).toEqual(["none", "topic", "difficulty", "meta:day", "meta:week"]);
  });

  it("groups numbers in numeric order and puts items without the key last", () => {
    const groups = groupItems(items, "meta:day");
    expect(groups.map((g) => [g.label, g.items.map((i) => i.id)])).toEqual([
      ["Day 2", ["b"]],
      ["Day 10", ["a", "c"]],
      ["Unspecified", ["d"]],
    ]);
  });
});
