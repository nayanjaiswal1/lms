import { describe, expect, it } from "vite-plus/test";
import { assignedState, groupResultsBySource, sortAssigned } from "@/lib/assessments/student-view";
import type { AssessmentResult, AssignedAssessment } from "@/lib/assessments/types";

const NOW = Date.parse("2026-12-24T12:00:00Z");

function assigned(over: Partial<AssignedAssessment>): AssignedAssessment {
  return {
    id: "a", attempts_used: 0, max_attempts: 3, starts_at: null, ends_at: null,
    active_attempt_id: null, evaluating_attempt_id: null, ...over,
  } as AssignedAssessment;
}

function result(id: string, type: AssessmentResult["source"]["type"], sourceId: string | null, passed: boolean): AssessmentResult {
  return { assessment_id: id, passed, source: { type, id: sourceId, title: null, slug: null, path: null } } as AssessmentResult;
}

describe("assignedState", () => {
  it("follows the same open window and attempt limit as the server", () => {
    expect(assignedState(assigned({}), NOW)).toBe("start");
    expect(assignedState(assigned({ attempts_used: 1 }), NOW)).toBe("retake");
    expect(assignedState(assigned({ attempts_used: 3 }), NOW)).toBe("exhausted");
    expect(assignedState(assigned({ starts_at: "2026-12-25T00:00:00Z" }), NOW)).toBe("upcoming");
    expect(assignedState(assigned({ ends_at: "2026-12-24T11:59:00Z" }), NOW)).toBe("closed");
  });

  it("lets an attempt already under way resume whatever the window or limit says", () => {
    expect(assignedState(assigned({ active_attempt_id: "x", attempts_used: 3, ends_at: "2026-12-01T00:00:00Z" }), NOW)).toBe("resume");
  });
});

describe("sortAssigned", () => {
  it("puts what needs action first, then the nearest closing time", () => {
    const order = sortAssigned(
      [
        assigned({ id: "closed", ends_at: "2026-12-01T00:00:00Z" }),
        assigned({ id: "later" }),
        assigned({ id: "soon", ends_at: "2026-12-25T00:00:00Z" }),
        assigned({ id: "running", active_attempt_id: "x" }),
      ],
      NOW,
    ).map((r) => r.assessment.id);
    expect(order).toEqual(["running", "soon", "later", "closed"]);
  });
});

describe("groupResultsBySource", () => {
  it("keeps one section per source in most-recent order, across pages", () => {
    const sections = groupResultsBySource([
      result("1", "course", "sql", true),
      result("2", "direct", null, false),
      result("3", "course", "sql", false),
      result("4", "group", "sql", true),
    ]);
    expect(sections.map((s) => [s.key, s.results.length, s.passed])).toEqual([
      ["course:sql", 2, 1],
      ["direct:", 1, 0],
      ["group:sql", 1, 1],
    ]);
  });
});
