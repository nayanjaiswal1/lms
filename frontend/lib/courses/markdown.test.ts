import { describe, expect, it } from "vite-plus/test";
import { renderModuleMarkdown } from "@/lib/courses/markdown";

const html = (body: string) =>
  renderModuleMarkdown(body)
    .segments.map((s) => (s.type === "html" ? s.html : ""))
    .join("");

describe("renderModuleMarkdown", () => {
  it("drops a leading h1, which repeats the lesson title shown above the body", () => {
    expect(html("# JWT, the full story\n\n## 1. Why\n\ntext")).not.toContain("<h1>");
  });

  it("keeps an h1 that is not the first block", () => {
    expect(html("Intro paragraph.\n\n# Part two")).toContain("Part two</h1>");
  });
});
