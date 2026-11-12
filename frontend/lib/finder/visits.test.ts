import { describe, expect, it } from "vite-plus/test";
import { matchNavHref } from "@/lib/finder/visits";

describe("matchNavHref", () => {
  const hrefs = ["/paths", "/paths/new", "/courses"];
  it("maps a URL to the longest menu page above it", () => {
    expect(matchNavHref("/paths/python", hrefs)).toBe("/paths");
    expect(matchNavHref("/paths/new/generate", hrefs)).toBe("/paths/new");
  });
  it("does not match a page that only shares a prefix, or no page at all", () => {
    expect(matchNavHref("/courses-archive", hrefs)).toBeNull();
    expect(matchNavHref("/settings", hrefs)).toBeNull();
  });
});
