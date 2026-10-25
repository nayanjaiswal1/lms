import { describe, expect, it } from "vite-plus/test";
import { MAX_FRAGMENT_BYTES, mergeDone, parseProgressFragment, refsAt } from "@/lib/paths/progress-link";

describe("progress link", () => {
  it("drops unknown positions, rejects an oversized or stale fragment, and merges as a union", () => {
    const refs = ["a", "b", "c", "d", "e"];

    // positions past the path (and 0) are dropped; ranges expand
    const ok = parseProgressFragment("#p=0,2-3,9&s=2026-11-01&n=2&c=5", refs.length);
    expect(ok).toEqual({ ok: true, link: { positions: [2, 3], start: "2026-11-01", perDay: 2 } });
    expect(refsAt([2, 3, 9], refs)).toEqual(["b", "c"]);

    expect(parseProgressFragment(`#p=${"1,".repeat(MAX_FRAGMENT_BYTES)}1`, 5).ok).toBe(false);
    expect(parseProgressFragment("#p=1&c=6", 5).ok).toBe(false); // made for a different version of the path
    expect(parseProgressFragment("#p=1-999999", 5)).toEqual({ ok: true, link: { positions: [1, 2, 3, 4, 5], start: null, perDay: null } });

    // applying a link only ever adds
    const merged = mergeDone(new Set(["a", "e"]), ["b", "e"]);
    expect([...merged].sort()).toEqual(["a", "b", "e"]);
  });
});
