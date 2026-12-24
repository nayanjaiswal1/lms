import { readFileSync, readdirSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { describe, expect, it } from "vite-plus/test";

const root = fileURLToPath(new URL("..", import.meta.url));

function tsxFiles(dir: string): string[] {
  return readdirSync(dir, { withFileTypes: true }).flatMap((d) => {
    const path = join(dir, d.name);
    if (d.isDirectory()) return d.name === "node_modules" ? [] : tsxFiles(path);
    return d.name.endsWith(".tsx") ? [path] : [];
  });
}

describe("lists", () => {
  it("never use a stack-* utility, which turns them into one wide row on larger screens", () => {
    const offenders = ["app", "components"]
      .flatMap((dir) => tsxFiles(join(root, dir)))
      .filter((file) => /<(ul|ol)\b[^>]*className="[^"]*\bstack-(sm|md|lg)\b/.test(readFileSync(file, "utf8")))
      .map((file) => file.slice(root.length));
    expect(offenders).toEqual([]);
  });
});
