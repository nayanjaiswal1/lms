import { describe, expect, it } from "vite-plus/test";
import { appendOp, applyOps, type ProgressOp } from "@/lib/paths/progress-ops";
import type { PathItem } from "@/lib/server/paths";

const STEPS = [1, 3, 5, 7];
const NOW = new Date("2026-03-10T12:00:00.000Z");
const day = (n: number) => new Date(NOW.getTime() + n * 86_400_000).toISOString();

function todo(over: Partial<PathItem> = {}): PathItem {
  return {
    id: "1", path_id: "s", title: "Two Sum", topic_tag: "two-sum", category: null, difficulty: null, external_url: null,
    order_index: 1, status: "new", solved_at: null, revision_at: null, review_count: 0, reviews: [],
    notes: {}, is_starred: false, no_revision: false, created_at: day(-30), ...over,
  };
}
const run = (item: PathItem, ...ops: ProgressOp[]) => applyOps(item, ops, STEPS, NOW);

describe("applyOps (the backend's rules, predicted locally)", () => {
  it("solving dates the 1st revision one day out", () => {
    const it = run(todo(), { type: "status", status: "known" });
    expect(it).toMatchObject({ status: "known", solved_at: NOW.toISOString(), review_count: 0, revision_at: day(1) });
  });

  it("a tick on a topic already done keeps its schedule and only changes the status", () => {
    const solved = run(todo(), { type: "status", status: "known" }, { type: "review_add" });
    expect(run(solved, { type: "status", status: "mastered" })).toMatchObject({ status: "mastered", review_count: 1, revision_at: solved.revision_at });
  });

  it("an open status other than new keeps the solve date, like new", () => {
    const solved = run(todo(), { type: "status", status: "known" });
    expect(run(solved, { type: "status", status: "learning" })).toMatchObject({ status: "learning", revision_at: null, solved_at: solved.solved_at });
  });

  it("revising adds a dated revision and dates the next step from it", () => {
    const it = run(todo(), { type: "status", status: "known" }, { type: "review_add" });
    expect(it.reviews).toEqual([NOW.toISOString()]);
    expect(it).toMatchObject({ review_count: 1, revision_at: day(3) });
  });

  it("completes after the last step, ignores a further revision, and undo brings the last step back", () => {
    const solved = run(todo(), { type: "status", status: "known" });
    const four = run(solved, ...Array.from({ length: 4 }, (): ProgressOp => ({ type: "review_add" })));
    expect(four).toMatchObject({ review_count: 4, revision_at: null });
    expect(run(four, { type: "review_add" }).reviews).toHaveLength(4);
    expect(run(four, { type: "review_undo" })).toMatchObject({ review_count: 3, revision_at: day(7) });
  });

  it("reset restarts the schedule from the solve date", () => {
    const it = run(todo(), { type: "status", status: "known" }, { type: "review_add" }, { type: "review_reset" });
    expect(it).toMatchObject({ review_count: 0, reviews: [], revision_at: day(1) });
  });

  it("changing the date of the latest revision re-dates the next step", () => {
    const it = run(todo(), { type: "status", status: "known" }, { type: "review_add" }, { type: "review_date", review_no: 1, reviewed_at: day(-2) });
    expect(it.revision_at).toBe(day(1));
  });

  it("no revision needed removes the due date and blocks revisions; switching it off resumes", () => {
    const solved = run(todo(), { type: "status", status: "known" });
    const off = run(solved, { type: "no_revision", no_revision: true });
    expect(off).toMatchObject({ no_revision: true, revision_at: null });
    expect(run(off, { type: "review_add" }).reviews).toHaveLength(0);
    expect(run(off, { type: "no_revision", no_revision: false })).toMatchObject({ no_revision: false, revision_at: day(1) });
  });

  it("no revision needs a solved problem", () => {
    expect(run(todo(), { type: "no_revision", no_revision: true }).no_revision).toBe(false);
  });

  it("revisit keeps the history and is due now; todo keeps it too, and solving again resumes it", () => {
    const revised = run(todo(), { type: "status", status: "known" }, { type: "review_add" });
    expect(run(revised, { type: "status", status: "gap" })).toMatchObject({ status: "gap", revision_at: NOW.toISOString(), review_count: 1 });
    const unchecked = run(revised, { type: "status", status: "new" });
    expect(unchecked).toMatchObject({ status: "new", revision_at: null, review_count: 1 });
    expect(unchecked.solved_at).toBe(revised.solved_at);
    expect(run(unchecked, { type: "status", status: "known" })).toMatchObject({ status: "known", review_count: 1, revision_at: revised.revision_at });
  });

  it("moving the solve day re-dates the next revision, and needs a solved problem", () => {
    const solved = run(todo(), { type: "status", status: "known" });
    expect(run(solved, { type: "solved_at", solved_at: day(-10) })).toMatchObject({ solved_at: day(-10), revision_at: day(-9) });
    expect(run(todo(), { type: "solved_at", solved_at: day(-10) }).solved_at).toBeNull();
  });

  it("stars regardless of status", () => {
    expect(run(todo(), { type: "starred", starred: true }).is_starred).toBe(true);
  });

  it("does not need the item's revision fields (an older response)", () => {
    const bare = { ...todo(), reviews: undefined } as unknown as PathItem;
    expect(applyOps(bare, [{ type: "status", status: "known" }], STEPS, NOW).reviews).toEqual([]);
  });
});

describe("appendOp", () => {
  it("keeps only the last of adjacent values that are simply set", () => {
    let ops: ProgressOp[] = [];
    for (const starred of [true, false, true]) ops = appendOp(ops, { type: "starred", starred });
    expect(ops).toEqual([{ type: "starred", starred: true }]);
  });

  it("keeps status and revision ops exactly as clicked", () => {
    let ops: ProgressOp[] = [];
    for (const op of [{ type: "status", status: "known" }, { type: "status", status: "gap" }, { type: "review_add" }, { type: "review_add" }] as ProgressOp[]) {
      ops = appendOp(ops, op);
    }
    expect(ops).toHaveLength(4);
  });

  it("does not merge across a different op", () => {
    let ops = appendOp([], { type: "starred", starred: true });
    ops = appendOp(ops, { type: "status", status: "known" });
    ops = appendOp(ops, { type: "starred", starred: false });
    expect(ops).toHaveLength(3);
  });
});
