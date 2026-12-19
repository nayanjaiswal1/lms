import { z } from "zod";
import type { ProgressOp, ProgressUpdate } from "@/lib/paths/progress-ops";
import type { PathItem } from "@/lib/server/paths";
import { PROGRESS_STATUSES, isOpen, type ProgressStatus } from "@/lib/paths/status";

const FORMAT_VERSION = 1;
const LEGACY_STATUSES = ["todo", "done", "revisit"] as const;
type LegacyStatus = (typeof LEGACY_STATUSES)[number];
const LEGACY_MAP: Record<LegacyStatus, ProgressStatus> = { todo: "new", done: "known", revisit: "gap" };

const entrySchema = z.object({
  topic_tag: z.string().min(1),
  status: z.enum([...PROGRESS_STATUSES, ...LEGACY_STATUSES]).transform((s) => LEGACY_MAP[s as LegacyStatus] ?? (s as ProgressStatus)),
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
    if (isOpen(e.status) && !e.is_starred && reviews.length === 0) continue;
    const ops: ProgressOp[] = [{ type: "status", status: e.status }];
    if (!isOpen(e.status)) {
      ops.push({ type: "review_reset" }, ...reviews.map((reviewed_at): ProgressOp => ({ type: "review_add", reviewed_at })));
      if (e.no_revision) ops.push({ type: "no_revision", no_revision: true });
      else if (e.revision_at) ops.push({ type: "revision_at", revision_at: e.revision_at });
    }
    if (e.is_starred) ops.push({ type: "starred", starred: true });
    updates.push({ topic_tag: e.topic_tag, ops });
  }
  return { updates };
}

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
