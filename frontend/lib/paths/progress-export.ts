import { z } from "zod";
import type { ProgressOp, ProgressUpdate } from "@/lib/paths/progress-ops";
import type { PathItem } from "@/lib/server/paths";

const FORMAT_VERSION = 1;

const entrySchema = z.object({
  topic_tag: z.string().min(1),
  status: z.enum(["todo", "done", "revisit"]),
  is_starred: z.boolean(),
  no_revision: z.boolean(),
  revision_at: z.string().nullable(),
  reviews: z.array(z.string()),
});

const fileSchema = z.object({
  version: z.literal(FORMAT_VERSION),
  items: z.array(entrySchema),
});

type ExportFile = z.infer<typeof fileSchema> & { path: string; exported_at: string };

/** The sheet's progress as a JSON backup, keyed by `topic_tag` so it restores onto any sheet sharing those problems. */
export function buildExport(slug: string, items: PathItem[], now = new Date()): ExportFile {
  return {
    version: FORMAT_VERSION,
    path: slug,
    exported_at: now.toISOString(),
    items: items.map((i) => ({
      topic_tag: i.topic_tag,
      status: i.status,
      is_starred: i.is_starred,
      no_revision: i.no_revision,
      revision_at: i.revision_at,
      reviews: i.reviews,
    })),
  };
}

/**
 * Turns a backup file into bulk changes for this sheet. Problems not on the sheet and problems with nothing to
 * restore (todo, no star, no revisions) are skipped, so an import adds to current progress and never clears it.
 * Returns an error message when the text is not a backup this app wrote.
 */
export function parseExport(text: string, sheetTags: ReadonlySet<string>): { updates: ProgressUpdate[] } | { error: string } {
  let json: unknown;
  try {
    json = JSON.parse(text);
  } catch {
    return { error: "That file isn't valid JSON." };
  }
  const parsed = fileSchema.safeParse(json);
  if (!parsed.success) return { error: "That isn't a sheet progress backup." };

  const updates: ProgressUpdate[] = [];
  for (const e of parsed.data.items) {
    if (!sheetTags.has(e.topic_tag)) continue;
    const reviews = [...e.reviews].sort();
    if (e.status === "todo" && !e.is_starred && reviews.length === 0) continue;
    const ops: ProgressOp[] = [{ type: "status", status: e.status }];
    if (e.status !== "todo") {
      // the status change may already have recorded a revision; replace the history with the backed-up one
      ops.push({ type: "review_reset" }, ...reviews.map((reviewed_at): ProgressOp => ({ type: "review_add", reviewed_at })));
      if (e.no_revision) ops.push({ type: "no_revision", no_revision: true });
      else if (e.revision_at) ops.push({ type: "revision_at", revision_at: e.revision_at });
    }
    if (e.is_starred) ops.push({ type: "starred", starred: true });
    updates.push({ topic_tag: e.topic_tag, ops });
  }
  return { updates };
}

/** Saves the backup as a file download in the browser. */
export function downloadExport(slug: string, items: PathItem[]): void {
  const stamp = new Date().toISOString().slice(0, 10);
  const blob = new Blob([JSON.stringify(buildExport(slug, items), null, 2)], { type: "application/json" });
  const url = URL.createObjectURL(blob);
  const a = document.createElement("a");
  a.href = url;
  a.download = `${slug}-progress-${stamp}.json`;
  a.click();
  URL.revokeObjectURL(url);
}
