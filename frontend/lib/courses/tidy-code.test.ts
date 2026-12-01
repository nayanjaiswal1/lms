import { describe, expect, it } from "vite-plus/test";
import { tidyCode } from "./tidy-code";

describe("tidyCode", () => {
  it("changes only whitespace that carries no meaning", () => {
    expect(tidyCode("def f():\t \n\treturn 'a\tb'  \n\n\n", 4)).toBe("def f():\n    return 'a\tb'\n");
  });

  it("leaves code with multi-line strings alone", () => {
    expect(tidyCode('x = """keep   \n"""', 4)).toBeNull();
  });
});
