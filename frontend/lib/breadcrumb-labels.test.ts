import { describe, expect, it } from "vite-plus/test";
import { hasOwnPage, humanizeSegment, pageTitleLabel } from "./breadcrumb-labels";

describe("humanizeSegment", () => {
  it("keeps acronyms in capitals", () => {
    expect(humanizeSegment("sql-mastery")).toBe("SQL mastery");
    expect(humanizeSegment("faq")).toBe("FAQ");
    expect(humanizeSegment("ai-usage")).toBe("AI usage");
    expect(humanizeSegment("whats-new")).toBe("What's new");
    expect(humanizeSegment("qa-test-user")).toBe("QA test user");
    expect(humanizeSegment("ci-cd", "/learning/subjects/ci-cd")).toBe("ci-cd");
  });

  it("names id segments as details", () => {
    expect(humanizeSegment("3f2b6c1a-1111-2222-3333-444455556666")).toBe("Details");
  });
});

describe("hasOwnPage", () => {
  it("skips path prefixes that have no page", () => {
    expect(hasOwnPage("/assessments/result")).toBe(false);
    expect(hasOwnPage("/u")).toBe(false);
    expect(hasOwnPage("/admin/labs")).toBe(false);
    expect(hasOwnPage("/assessments")).toBe(true);
    expect(hasOwnPage("/assessments/result/abc")).toBe(true);
  });
});

describe("pageTitleLabel", () => {
  it("takes the page name from a branded title and ignores the bare site title", () => {
    expect(pageTitleLabel("LeetCode 150 Roadmap | SadhakLab", "SadhakLab")).toBe("LeetCode 150 Roadmap");
    expect(pageTitleLabel("SadhakLab — Forge your knowledge", "SadhakLab")).toBeNull();
    expect(pageTitleLabel("Docker basics | MindForge", "SadhakLab")).toBeNull();
  });
});
