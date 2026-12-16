import { readdirSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { describe, expect, it } from "vite-plus/test";
import { APP_TOP_SEGMENTS, isKnownAppPath } from "@/lib/known-routes";

const appDir = fileURLToPath(new URL("../app", import.meta.url));
const dirs = (path: string) => readdirSync(path, { withFileTypes: true }).filter((d) => d.isDirectory()).map((d) => d.name);
const isGroup = (name: string) => name.startsWith("(");

describe("known app routes", () => {
  it("lists exactly the top-level route folders of the app", () => {
    const top = dirs(appDir).flatMap((name) => (isGroup(name) ? dirs(`${appDir}/${name}`) : [name]));
    expect([...new Set(top)].filter((name) => !name.startsWith("@")).sort()).toEqual([...APP_TOP_SEGMENTS].sort());
  });

  it("treats the home page and known sections as routes, anything else as unknown", () => {
    expect(isKnownAppPath("/")).toBe(true);
    expect(isKnownAppPath("/courses/some-course")).toBe(true);
    expect(isKnownAppPath("/no-such-page")).toBe(false);
  });
});
