import { describe, expect, it } from "vite-plus/test";
import { addCount } from "./counts";

describe("addCount", () => {
  it("undoing one failed click keeps the later ones", () => {
    let counts = new Map<string, number>();
    counts = addCount(counts, "h", 1);
    counts = addCount(counts, "h", 1);
    expect(addCount(counts, "h", -1).get("h")).toBe(1);
  });
  it("drops a key at zero", () => {
    expect(addCount(new Map([["h", 1]]), "h", -1).has("h")).toBe(false);
  });
});
