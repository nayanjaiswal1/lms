import { describe, expect, it } from "vite-plus/test";
import { checkClickOp, checkState } from "@/lib/paths/check-state";
import type { PathItem } from "@/lib/server/paths";

const STEPS = [1, 3];
const NOW = new Date("2026-03-10T12:00:00");
const day = (n: number) => new Date(NOW.getTime() + n * 86_400_000).toISOString();

function item(over: Partial<PathItem>): PathItem {
  return {
    id: "1", path_id: "s", title: "T", topic_tag: "t", category: null, difficulty: null, external_url: null, order_index: 1,
    status: "done", solved_at: day(-5), revision_at: day(2), review_count: 0, reviews: [], notes: {}, is_starred: false,
    no_revision: false, solved_elsewhere: false, created_at: day(-30), ...over,
  };
}

describe("checkState", () => {
  it("is due once the revision day has come, solved before that", () => {
    expect(checkState(item({ revision_at: day(2) }), STEPS, NOW)).toBe("done");
    expect(checkState(item({ revision_at: day(0) }), STEPS, NOW)).toBe("due");
    expect(checkState(item({ revision_at: day(-3) }), STEPS, NOW)).toBe("due");
  });

  it("is never due for an unsolved problem, a skipped or finished schedule", () => {
    expect(checkState(item({ status: "todo", revision_at: null }), STEPS, NOW)).toBe("todo");
    expect(checkState(item({ no_revision: true, revision_at: null }), STEPS, NOW)).toBe("done");
    expect(checkState(item({ reviews: [day(-4), day(-1)], revision_at: null }), STEPS, NOW)).toBe("done");
  });

  it("treats a marked-to-revisit problem as due unless nothing is left to revise", () => {
    expect(checkState(item({ status: "revisit", revision_at: day(0) }), STEPS, NOW)).toBe("due");
    expect(checkState(item({ status: "revisit", no_revision: true, revision_at: null }), STEPS, NOW)).toBe("done");
  });
});

describe("checkClickOp", () => {
  it("solves, un-solves, and logs a due revision as done today", () => {
    expect(checkClickOp("todo", true)).toEqual({ type: "status", status: "done" });
    expect(checkClickOp("done", true)).toEqual({ type: "status", status: "todo" });
    expect(checkClickOp("due", true)).toEqual({ type: "review_add" });
  });

  it("only toggles for progress kept in the browser", () => {
    expect(checkClickOp("due", false)).toEqual({ type: "status", status: "todo" });
  });
});
