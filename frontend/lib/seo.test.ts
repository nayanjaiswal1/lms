import { describe, expect, it } from "vite-plus/test";

import { plainSummary } from "./seo";

describe("plainSummary", () => {
  it("drops headings, fences, links and markup, then cuts on a word boundary", () => {
    const md = "# Title\n\n```sh\nrm -rf /\n```\n\nUse **kubectl** to [inspect](http://x) pods " + "and more ".repeat(40);
    const out = plainSummary(md);
    expect(out.startsWith("Use kubectl to inspect pods")).toBe(true);
    expect(out.length).toBeLessThanOrEqual(160);
    expect(out.endsWith("…")).toBe(true);
    expect(out).not.toMatch(/rm -rf|Title|\*\*|http/);
  });

  it("returns an empty string for no body", () => {
    expect(plainSummary(null)).toBe("");
  });
});
