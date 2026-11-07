import { describe, expect, it } from "vite-plus/test";
import { runTrace } from "../languages/registry";
import { callTreeAt, isRecursive } from "./call-stack";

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
