import { describe, expect, it } from "vite-plus/test";
import { commentBlocks } from "./comment-blocks";

describe("commentBlocks", () => {
  it("groups adjacent # comments and multi-line docstrings, ignores trailing comments", () => {
    const code = ["# a", "# b", "def f(x):", '    """', "    doc", '    """', "    return x  # keep", "", "# c"];
    expect(commentBlocks(code, "python")).toEqual([
      { start: 1, end: 2 },
      { start: 4, end: 6 },
      { start: 9, end: 9 },
    ]);
  });

  it("handles JS line and block comments", () => {
    expect(commentBlocks(["// a", "/* b", " c */", "let x = 1;"], "javascript")).toEqual([{ start: 1, end: 3 }]);
  });
});
