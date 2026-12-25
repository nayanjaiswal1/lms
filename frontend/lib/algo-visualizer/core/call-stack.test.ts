import { describe, expect, it } from "vite-plus/test";
import { runTrace } from "../languages/registry";
import { callStackAt, callTreeAt, isRecursive } from "./call-stack";

const FIB = `def fib(n):
    if n < 2:
        return n
    return fib(n - 1) + fib(n - 2)


print(fib(3))
`;

describe("call tree", () => {
  it("keeps sibling calls apart and links each call to its caller", () => {
    const { steps } = runTrace(FIB, "python");
    expect(isRecursive(steps)).toBe(true);

    const nodes = callTreeAt(steps, steps.length - 1);
    const fibs = nodes.filter((n) => n.func === "fib");
    expect(fibs).toHaveLength(5);
    expect(nodes.filter((n) => n.parentId === fibs[0].id)).toHaveLength(2);
  });

  it("does not flag two separate calls as recursion", () => {
    const plain = runTrace("def f(n):\n    return n + 1\n\n\nprint(f(1))\nprint(f(2))\n", "python");
    expect(isRecursive(plain.steps)).toBe(false);
  });
});

describe("call stack", () => {
  it("lists the running call first and drops calls that returned", () => {
    const { steps } = runTrace(FIB, "python");
    const deepest = steps.findIndex((s) => s.depth === 3);
    expect(callStackAt(steps, deepest).map((f) => f.func)).toEqual(["fib", "fib", "fib", "<module>"]);
    expect(callStackAt(steps, 0).map((f) => f.func)).toEqual(["<module>"]);
    const last = steps.length - 1;
    expect(callStackAt(steps, last)).toHaveLength(steps[last].depth + 1);
  });
});

describe("operation counts", () => {
  it("counts comparisons, item writes and swaps up to each step", () => {
    const { steps } = runTrace("a = [2, 1]\nif a[0] > a[1]:\n    a[0], a[1] = a[1], a[0]\na[0] = 5\nprint(a)\n", "python");
    expect(steps[0].ops).toEqual({ compares: 0, writes: 0, swaps: 0 });
    expect(steps.at(-1)?.ops).toEqual({ compares: 1, writes: 3, swaps: 1 });
  });
});

describe("nested functions", () => {
  it("runs a nested def that reads and mutates the enclosing function's list", () => {
    const code = "class Solution:\n    def sortColors(self, nums: list[int]) -> None:\n        low, mid, high = 0,0,len(nums) - 1\n\n        def swap(a,b):\n            nums[a],nums[b] = nums[b],nums[a]\n\n        while mid <= high :\n            if nums[mid] == 2:\n                swap(mid,high)\n                high -= 1\n            elif nums[mid] == 0:\n                swap(mid,low)\n                low += 1\n                mid += 1\n            else :\n                mid += 1\n\n        return nums\n\nprint(Solution().sortColors([2,0,1,2,0]))\n";
    const { steps, error } = runTrace(code, "python");
    expect(error).toBeNull();
    const last = steps.filter((s) => s.func === "Solution.sortColors").at(-1);
    expect(last?.locals.nums).toEqual([0, 0, 1, 2, 2]);
  });
});
