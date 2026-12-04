import { readFileSync } from "node:fs";
import { createRequire } from "node:module";
import { dirname, join } from "node:path";
import { describe, expect, it } from "vite-plus/test";

describe("public/sql-wasm.wasm", () => {
  it("matches the installed sql.js", () => {
    const dist = dirname(createRequire(import.meta.url).resolve("sql.js"));
    const same = readFileSync(join(process.cwd(), "public/sql-wasm.wasm")).equals(
      readFileSync(join(dist, "sql-wasm-browser.wasm")),
    );
    expect(same, "copy node_modules/sql.js/dist/sql-wasm-browser.wasm to public/sql-wasm.wasm").toBe(true);
  });
});
