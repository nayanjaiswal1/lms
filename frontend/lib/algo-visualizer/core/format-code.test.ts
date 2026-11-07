import { describe, expect, it } from "vite-plus/test";
import { runTrace } from "../languages/registry";
import { formatCode } from "./format-code";

const DOCSTRING_CODE = 'class S:\n    def f(self, n):\n        """\n        Do not return.\n\n\n        Really.\n        """\n        return n\n\n\nprint(S().f(1))\n';

describe("formatCode", () => {
  it("re-indents JS by bracket depth, ignores brackets in strings/comments, drops surplus blank lines", () => {
    const messy = 'function f(a) {\n\nif (a) {\nlet s = "}"; // {\nreturn s;\n\n}\n}   \n\n\n\n\nf(1);';
    expect(formatCode(messy, "javascript")).toBe(
      'function f(a) {\n  if (a) {\n    let s = "}"; // {\n    return s;\n  }\n}\n\nf(1);\n',
    );
  });

  it("rescales Python to 4 spaces, trims, and keeps two blank lines only after an indented block", () => {
    const messy = "def f():\n\n  x = 1  \n\n\n  return x\n\n\n\n\nprint(f())\nprint(2)\n\n\nprint(3)";
    expect(formatCode(messy, "python")).toBe("def f():\n    x = 1\n\n    return x\n\n\nprint(f())\nprint(2)\n\nprint(3)\n");
  });

  it("leaves a multi-line docstring untouched", () => {
    expect(formatCode(DOCSTRING_CODE, "python")).toBe(DOCSTRING_CODE);
  });
});

describe("python docstrings", () => {
  it("runs code that has a multi-line docstring", () => {
    const { steps, error } = runTrace(DOCSTRING_CODE, "python");
    expect(error).toBeNull();
    expect(steps.length).toBeGreaterThan(0);
  });
});
