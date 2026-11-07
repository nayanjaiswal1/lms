import { describe, expect, it } from "vite-plus/test";
import { runTrace } from "../languages/registry";
import { withDriver } from "./auto-driver";

const SORT_COLORS = 'class Solution:\n    def sortColors(self, nums: list[int]) -> None:\n        """\n        Do not return anything, modify nums in-place instead.\n        """\n        low, mid, high = 0,0,len(nums) - 1\n\n        def swap(a,b):\n            nums[a],nums[b] = nums[b],nums[a]\n\n        while mid <= high :\n            if nums[mid] == 2:\n                swap(mid,high)\n                high -= 1\n            elif nums[mid] == 0:\n                swap(mid,low)\n                low += 1\n                mid += 1\n            else :\n                mid += 1\n\n        return nums\n';

describe("withDriver", () => {
  it("adds a class-init + method call with random typed input, and the result runs and prints", () => {
    const code = withDriver(SORT_COLORS, "python");
    expect(code).toMatch(/nums = \[\d(, \d){5}\]\nsolution = Solution\(\)\nsolution\.sortColors\(nums\)\nprint\(nums\)/);
    const { error, outputLines } = runTrace(code, "python");
    expect(error).toBeNull();
    expect(JSON.parse(outputLines[0])).toHaveLength(6);
  });

  it("passes constructor args, un-hinted names, and leaves code that already calls something alone", () => {
    const withInit = "class Acc:\n    def __init__(self, start: int):\n        self.t = start\n\n    def add(self, n: int) -> int:\n        return self.t + n\n";
    expect(withDriver(withInit, "python")).toMatch(/acc = Acc\(\d+\)\nprint\(acc\.add\(n\)\)/);
    const called = "def f(n):\n    return n\n\nprint(f(1))\n";
    expect(withDriver(called, "python")).toBe(called);
  });

  it("drives a top-level JavaScript function", () => {
    const code = withDriver("function total(nums) {\n  let s = 0;\n  for (let i = 0; i < nums.length; i++) { s += nums[i]; }\n  return s;\n}\n", "javascript");
    expect(runTrace(code, "javascript").error).toBeNull();
  });
});
