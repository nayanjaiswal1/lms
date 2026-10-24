import { describe, expect, it } from "vite-plus/test";
import { cumulativeDays, dayDiff, revisionState, type RevisionSource } from "@/lib/sheets/revision";

const NOW = new Date(2026, 2, 10, 15, 0, 0); // 10 Mar 2026, local
const iso = (offset: number, hour = 9) => new Date(2026, 2, 10 + offset, hour).toISOString();
const STEPS = [1, 3, 5, 7];

function item(over: Partial<RevisionSource>): RevisionSource {
  return { status: "done", solved_at: iso(-1), revision_at: iso(0), reviews: [], ...over };
}

describe("revisionState", () => {
  it("is empty for an unsolved item", () => {
    const s = revisionState(item({ status: "todo", solved_at: null, revision_at: null }), STEPS, NOW);
    expect(s).toMatchObject({ phase: "unsolved", done: 0, total: 4, steps: [], label: "—" });
  });

  it("reports the next revision as due today and projects the steps after it", () => {
    const s = revisionState(item({}), STEPS, NOW);
    expect(s).toMatchObject({ phase: "due", done: 0, total: 4, daysUntil: 0, label: "0/4 · due today" });
    expect(s.steps.map((x) => x.state)).toEqual(["next", "upcoming", "upcoming", "upcoming"]);
    // each projected step is its length after the previous milestone: due day 0, then +3, +5, +7
    expect(s.steps.slice(1).map((x) => dayDiff(x.date, NOW))).toEqual([3, 8, 15]);
  });

  it("counts revisions done and keeps their dates", () => {
    const s = revisionState(item({ reviews: [iso(-1), iso(0)], revision_at: iso(5) }), STEPS, NOW);
    expect(s).toMatchObject({ phase: "upcoming", done: 2, daysUntil: 5, label: "2/4 · in 5d" });
    expect(s.steps.map((x) => x.state)).toEqual(["done", "done", "next", "upcoming"]);
    expect(s.steps[1].date.toISOString()).toBe(iso(0));
  });

  it("flags an overdue revision", () => {
    const s = revisionState(item({ revision_at: iso(-2) }), STEPS, NOW);
    expect(s).toMatchObject({ phase: "overdue", daysUntil: -2, label: "0/4 · 2d overdue" });
  });

  it("is complete once every step is done", () => {
    const reviews = [iso(-4), iso(-3), iso(-2), iso(-1)];
    const s = revisionState(item({ reviews, revision_at: null }), STEPS, NOW);
    expect(s).toMatchObject({ phase: "complete", done: 4, nextDue: null, label: "4/4 done" });
    expect(s.steps.every((x) => x.state === "done")).toBe(true);
  });

  it("treats a schedule shortened below the revisions already done as complete", () => {
    const s = revisionState(item({ reviews: [iso(-3), iso(-2), iso(-1)], revision_at: null }), [2, 4], NOW);
    expect(s).toMatchObject({ phase: "complete", done: 2, total: 2 });
  });

  it("is skipped, with no due date, when the problem needs no revision", () => {
    const s = revisionState(item({ no_revision: true, revision_at: null, reviews: [iso(-1)] }), STEPS, NOW);
    expect(s).toMatchObject({ phase: "skipped", done: 1, nextDue: null, daysUntil: null, label: "No revision needed" });
    expect(s.steps.map((x) => x.state)).toEqual(["done", "upcoming", "upcoming", "upcoming"]);
  });

  it("treats a revisit item as due now", () => {
    const s = revisionState(item({ status: "revisit", revision_at: iso(0) }), STEPS, NOW);
    expect(s.phase).toBe("due");
  });
});

describe("cumulativeDays", () => {
  it("adds each step to the ones before it", () => {
    expect(cumulativeDays(STEPS)).toEqual([1, 4, 9, 16]);
  });
});
