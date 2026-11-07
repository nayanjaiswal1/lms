import { describe, expect, it } from "vite-plus/test";
import { formatCode } from "./format-code";

describe("formatCode", () => {
  it("re-indents JS by bracket depth and ignores brackets in strings and comments", () => {
    const messy = 'function f(a) {\nif (a) {\nlet s = "}"; // {\nreturn s;\n}\n}   \n\n\n\n\nf(1);';
    expect(formatCode(messy, "javascript")).toBe(
      'function f(a) {\n  if (a) {\n    let s = "}"; // {\n    return s;\n  }\n}\n\n\nf(1);\n',
    );
  });

  it("keeps Python indentation, turning tabs into spaces and trimming trailing space", () => {
    expect(formatCode("def f():\n\treturn 1  \n", "python")).toBe("def f():\n    return 1\n");
  });
});
