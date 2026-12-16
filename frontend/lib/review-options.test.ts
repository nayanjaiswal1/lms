import { describe, expect, it } from "vite-plus/test";

import { buildOptions, MCQ_DISTRACTORS } from "./review-options";

const card = (id: string, front: string, back: string) => ({ id, front, back });

const goroutines = [
  card("g0", "What does a goroutine leak look like?", "A goroutine blocked forever on a channel"),
  card("g1", "Why close a channel?", "Receivers ranging over the channel stop"),
  card("g2", "Unbuffered channel send?", "Blocks until a goroutine receives"),
  card("g3", "What is select for?", "Waiting on several channel operations"),
  card("g4", "Buffered channel full?", "Send blocks until a goroutine reads"),
];
const unrelated = [card("u1", "SQL index type?", "A btree for range lookups"), card("u2", "HTTP 204?", "No content in the response body")];

describe("buildOptions", () => {
  it("takes wrong choices from related cards, deterministically", () => {
    const opts = buildOptions(goroutines[0], [...goroutines, ...unrelated]);
    expect(opts).toHaveLength(MCQ_DISTRACTORS + 1);
    expect(opts).toContain(goroutines[0].back);
    expect(opts).not.toContain(unrelated[0].back);
    expect(opts).not.toContain(unrelated[1].back);
    expect(new Set(opts).size).toBe(opts?.length);
    expect(buildOptions(goroutines[0], [...goroutines, ...unrelated])).toEqual(opts);
  });

  it("falls back to self-rating when too few related cards exist", () => {
    expect(buildOptions(goroutines[0], [goroutines[0], goroutines[1], ...unrelated])).toBeNull();
  });

  it("skips choices whose length gives the answer away", () => {
    const long = card("l", "channel", "channel ".repeat(40));
    expect(buildOptions(goroutines[0], [goroutines[0], goroutines[1], goroutines[2], long])).toBeNull();
  });
});
