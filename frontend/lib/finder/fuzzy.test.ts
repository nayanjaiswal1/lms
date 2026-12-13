import { describe, expect, it } from "vite-plus/test";
import { fuzzyScore } from "@/lib/finder/fuzzy";

const hits = (q: string, text: string) => fuzzyScore(q, text) > 0;

describe("fuzzyScore", () => {
  it("matches exact, prefix and any-word queries, ignoring case and accents", () => {
    expect(hits("sql", "SQL Mastery")).toBe(true);
    expect(hits("mast", "SQL Mastery")).toBe(true);
    expect(hits("cafe", "Café Menu")).toBe(true);
  });

  it("tolerates typos and swapped letters, more for longer words", () => {
    expect(hits("pyhton", "Python Basics")).toBe(true);
    expect(hits("dashbord", "Dashboard")).toBe(true);
    expect(hits("mastry", "SQL Mastery")).toBe(true);
    expect(hits("sqk", "SQL Mastery")).toBe(false);
  });

  it("matches skipped letters in order, but not unrelated text", () => {
    expect(hits("pth", "Paths")).toBe(true);
    expect(hits("xyz", "Paths")).toBe(false);
  });

  it("needs every word of the query to match, and ranks an exact word above a typo", () => {
    expect(hits("sql zzz", "SQL Mastery")).toBe(false);
    expect(fuzzyScore("python", "Python")).toBeGreaterThan(fuzzyScore("pyhton", "Python"));
  });

  it("matches a single letter only at the start of a word", () => {
    expect(hits("a", "Assessments")).toBe(true);
    expect(hits("a", "Course Analytics")).toBe(true);
    expect(hits("a", "Dashboard")).toBe(false);
  });
});
