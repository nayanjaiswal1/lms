import { describe, expect, it } from "vite-plus/test";
import type { SectionView } from "@/lib/server/concepts";
import { applyChanges, dropFailed, hasDate, NO_CHANGES, routeParam, toBatch } from "./notebook";

const sec = (id: string): SectionView => ({ id, kind: "example", title: id, body: id }) as SectionView;

describe("toBatch", () => {
  it("merges field edits per section and drops edits and order entries of deleted sections", () => {
    const batch = toBatch({
      "f:a:title": { op: "field", id: "a", field: "title", value: "T" },
      "f:a:body": { op: "field", id: "a", field: "body", value: "B" },
      "f:b:title": { op: "field", id: "b", field: "title", value: "gone" },
      "d:b": { op: "delete", id: "b" },
      o: { op: "order", ids: ["b", "a"] },
    });
    expect(batch).toEqual({ edits: [{ id: "a", title: "T", body: "B" }], delete: ["b"], order: ["a"] });
  });
});

describe("applyChanges", () => {
  it("overlays edits, removes deleted ids and puts unknown sections after the ordered ones", () => {
    const out = applyChanges([sec("a"), sec("b"), sec("c")], {
      ...NO_CHANGES,
      fields: { a: { title: "A2" } },
      removed: ["b"],
      order: ["c"],
    });
    expect(out.map((s) => [s.id, s.title])).toEqual([["c", "c"], ["a", "A2"]]);
  });
});

describe("hasDate", () => {
  it("treats null and Go's zero time as no date", () => {
    expect(hasDate(null)).toBe(false);
    expect(hasDate("0001-01-01T00:00:00Z")).toBe(false);
    expect(hasDate("2026-03-02T10:00:00Z")).toBe(true);
  });
});

describe("dropFailed", () => {
  it("reverts only what the failed request held and keeps other typed edits", () => {
    const c = { fields: { a: { title: "A2", body: "B2" }, b: { title: "B1" } }, removed: ["x"], order: ["b", "a"] };
    const next = dropFailed(c, [{ op: "field", id: "a", field: "title", value: "A2" }, { op: "delete", id: "x" }]);
    expect(next).toEqual({ fields: { a: { body: "B2" }, b: { title: "B1" } }, removed: [], order: ["b", "a"] });
  });
});

describe("routeParam", () => {
  it("decodes a param Next leaves encoded and keeps an already-decoded one", () => {
    expect(routeParam("AI%20%2F%20LLM")).toBe("AI / LLM");
    expect(routeParam("System Design")).toBe("System Design");
    expect(routeParam("100% coverage")).toBe("100% coverage");
  });
});
