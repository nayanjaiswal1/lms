import { describe, expect, it } from "vite-plus/test";
import { buildExport, parseExport } from "@/lib/paths/progress-export";
import type { PathItem } from "@/lib/server/paths";

const item = (topic_tag: string, over: Partial<PathItem> = {}) =>
  ({ topic_tag, status: "new", is_starred: false, no_revision: false, revision_at: null, reviews: [], ...over }) as PathItem;

describe("progress export", () => {
  it("restores only touched problems that are on the sheet, with revisions replayed oldest first", () => {
    const file = JSON.stringify(
      buildExport("s", [
        item("a", { status: "known", reviews: ["2026-02-01T00:00:00Z", "2026-01-01T00:00:00Z"], revision_at: "2026-03-01T00:00:00Z" }),
        item("b"),
        item("gone", { status: "known" }),
      ]),
    );
    const out = parseExport(file, new Set(["a", "b"]));
    expect("updates" in out && out.updates).toEqual([
      {
        topic_tag: "a",
        ops: [
          { type: "status", status: "known" },
          { type: "review_reset" },
          { type: "review_add", reviewed_at: "2026-01-01T00:00:00Z" },
          { type: "review_add", reviewed_at: "2026-02-01T00:00:00Z" },
          { type: "revision_at", revision_at: "2026-03-01T00:00:00Z" },
        ],
      },
    ]);
  });

  it("rejects files that are not a backup", () => {
    expect(parseExport("nope", new Set())).toHaveProperty("error");
    expect(parseExport('{"version":2,"items":[]}', new Set())).toHaveProperty("error");
  });
});
