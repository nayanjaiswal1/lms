import { describe, expect, it } from "vite-plus/test";
import { hasOwnPage, humanizeSegment } from "./breadcrumb-labels";

describe("humanizeSegment", () => {
  it("keeps acronyms in capitals", () => {
    expect(humanizeSegment("sql-mastery")).toBe("SQL mastery");
    expect(humanizeSegment("faq")).toBe("FAQ");
    expect(humanizeSegment("ai-usage")).toBe("AI usage");
    expect(humanizeSegment("whats-new")).toBe("What's new");
    expect(humanizeSegment("qa-test-user")).toBe("QA test user");
  });

  it("names id segments as details", () => {
    expect(humanizeSegment("3f2b6c1a-1111-2222-3333-444455556666")).toBe("Details");
  });
});

describe("hasOwnPage", () => {
  it("skips path prefixes that have no page", () => {
    expect(hasOwnPage("/assessments/result")).toBe(false);
    expect(hasOwnPage("/u")).toBe(false);
    expect(hasOwnPage("/assessments")).toBe(true);
    expect(hasOwnPage("/assessments/result/abc")).toBe(true);
  });
});
