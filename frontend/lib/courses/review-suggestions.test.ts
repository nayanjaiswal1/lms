import { describe, expect, it } from "vite-plus/test";
import { isSuggestion, nextSuggestion, reviewSuggestions } from "@/lib/courses/review-suggestions";

describe("reviewSuggestions", () => {
  it("offers nothing until the learner has given stars", () => {
    expect(reviewSuggestions(0, true)).toEqual([]);
  });

  it("fits the stars: praise for high ratings, problems for low ones", () => {
    expect(reviewSuggestions(5, true)).not.toEqual(reviewSuggestions(1, true));
    expect(reviewSuggestions(4, true)).toEqual(reviewSuggestions(5, true));
    expect(reviewSuggestions(2, true)).toEqual(reviewSuggestions(1, true));
  });

  it("fits the point in the course: finished learners look back, others speak of so far", () => {
    expect(reviewSuggestions(5, true)).not.toEqual(reviewSuggestions(5, false));
  });

  it("cycles through the list and only swaps text that is still a suggestion", () => {
    const [first, second] = reviewSuggestions(5, true);
    expect(nextSuggestion(5, true, "")).toBe(first);
    expect(nextSuggestion(5, true, first)).toBe(second);
    expect(isSuggestion(first)).toBe(true);
    expect(isSuggestion(`${first} Plus my own note.`)).toBe(false);
  });
});
