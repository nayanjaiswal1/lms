import { describe, expect, it } from "vite-plus/test";
import { runTrace } from "../languages/registry";
import { callStackAt, isRecursive } from "./call-stack";

const FACTORIAL = `def factorial(n):
    if n <= 1:
        return 1
    return n * factorial(n - 1)


print(factorial(3))
`;

describe("call stack", () => {
  it("detects recursion and builds the stack from nested calls", () => {
    const { steps } = runTrace(FACTORIAL, "python");
    expect(isRecursive(steps)).toBe(true);

    const deepest = Math.max(...steps.map((s) => s.depth));
    const deepIndex = steps.findIndex((s) => s.depth === deepest);
    expect(callStackAt(steps, deepIndex).map((f) => f.func)).toEqual(["<module>", "factorial", "factorial", "factorial"]);
  });

  it("does not flag a plain loop or a single call as recursion", () => {
    const loop = runTrace("def f(n):\n    return n + 1\n\n\nprint(f(1))\nprint(f(2))\n", "python");
    expect(isRecursive(loop.steps)).toBe(false);
  });
});
