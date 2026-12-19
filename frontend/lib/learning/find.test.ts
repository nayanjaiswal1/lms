import { describe, expect, it } from "vite-plus/test";
import { buildMatcher } from "@/lib/learning/find";

const base = { q: "rag", matchCase: false, wholeWord: false, regex: false };

describe("buildMatcher", () => {
  it("honours case and whole word", () => {
    expect(buildMatcher(base)?.test("Storage")).toBe(true);
    expect(buildMatcher({ ...base, matchCase: true })?.test("RAG")).toBe(false);
    expect(buildMatcher({ ...base, wholeWord: true })?.test("storage")).toBe(false);
    expect(buildMatcher({ ...base, wholeWord: true })?.test("a rag b")).toBe(true);
  });
  it("treats input literally unless regex, and survives a bad pattern", () => {
    expect(buildMatcher({ ...base, q: "a.c" })?.test("abc")).toBe(false);
    expect(buildMatcher({ ...base, q: "a.c", regex: true })?.test("abc")).toBe(true);
    expect(buildMatcher({ ...base, q: "(", regex: true })).toBeNull();
  });
});
