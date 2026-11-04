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

describe("planned-day grouping", () => {
  const planned = (id: string, day_offset: number | null) => ({ id, title: id, day_offset }) as PathItem;
  it("orders days earliest first as 1-based labels and puts unplanned items last", () => {
    const groups = groupItems([planned("a", 6), planned("b", 0), planned("c", null), planned("d", 6)], "day");
    expect(groups.map((g) => [g.label, g.items.map((i) => i.id)])).toEqual([
      ["Day 1", ["b"]],
      ["Day 7", ["a", "d"]],
      ["Unspecified", ["c"]],
    ]);
  });
});
