import { describe, expect, it } from "vite-plus/test";
import { runTrace } from "./registry";

const CODE = `from typing import List, Optional

class Stack:
    def __init__(self, items: List[int] = None) -> None:
        self.items: List[int] = []
        self.size = 0

    def push(self, x: int) -> None:
        self.items.append(x)
        self.size += 1

    def peek(self) -> Optional[int]:
        return self.items[-1]

class Counted(Stack):
    def __init__(self) -> None:
        super().__init__()
        self.pushes = 0

    def push(self, x: int) -> None:
        super().push(x)
        self.pushes += 1

s: Counted = Counted()
s.push(4)
s.push(7)
print(s.peek(), s.size, s.pushes, s is s)
`;

describe("python classes + type hints", () => {
  it("runs inheritance, super(), attributes and annotations", () => {
    const r = runTrace(CODE, "python");
    expect(r.error).toBeNull();
    expect(r.output).toBe("7 2 2 True");
  });

  it("reports a missing attribute", () => {
    const r = runTrace("class A:\n    pass\na = A()\nprint(a.x)\n", "python");
    expect(r.error).toContain("AttributeError");
  });
});
