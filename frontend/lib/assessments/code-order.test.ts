import { describe, expect, it } from "vite-plus/test";
import { moveBlock, orderedBlocks } from "@/lib/assessments/code-order";

const blocks = [{ id: "a", text: "1" }, { id: "b", text: "2" }, { id: "c", text: "3" }];

describe("code ordering", () => {
  it("moves a block both ways and ignores moves past the ends", () => {
    expect(moveBlock(["a", "b", "c"], 0, 2)).toEqual(["b", "c", "a"]);
    expect(moveBlock(["a", "b", "c"], 2, 0)).toEqual(["c", "a", "b"]);
    expect(moveBlock(["a", "b", "c"], 2, 3)).toEqual(["a", "b", "c"]);
  });

  it("keeps every block once when the saved order is stale", () => {
    expect(orderedBlocks(blocks, ["c", "gone", "c", "a"]).map((b) => b.id)).toEqual(["c", "a", "b"]);
  });
});
