import { describe, expect, it } from "vite-plus/test";

import { buildOptions, MCQ_DISTRACTORS } from "./review-options";

const pool = ["a", "b", "c", "d", "e"].map((back, i) => ({ id: `id${i}`, back }));

describe("buildOptions", () => {
  it("includes the correct answer plus distinct distractors, deterministically", () => {
    const opts = buildOptions(pool[0], pool);
    expect(opts).toHaveLength(MCQ_DISTRACTORS + 1);
    expect(opts).toContain("a");
    expect(new Set(opts).size).toBe(opts?.length);
    expect(buildOptions(pool[0], pool)).toEqual(opts);
  });

  it("returns null when other cards cannot supply enough distinct wrong answers", () => {
    expect(buildOptions(pool[0], pool.slice(0, 3))).toBeNull();
    expect(buildOptions(pool[0], [pool[0], { id: "x", back: "a" }, { id: "y", back: "b" }, { id: "z", back: "b" }])).toBeNull();
  });
});
