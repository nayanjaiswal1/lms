import type { ConceptSummary, SectionView } from "@/lib/server/concepts";

export const NOTEBOOK_VIEWS = ["edit", "read"] as const;
export const NOTEBOOK_GROUPS = ["subject", "status", "path"] as const;
export type NotebookView = (typeof NOTEBOOK_VIEWS)[number];
export type NotebookGroup = (typeof NOTEBOOK_GROUPS)[number];
export interface NotebookPrefs {
  view: NotebookView;
  group: NotebookGroup;
}
export const NOTEBOOK_GROUP_NEXT: Record<NotebookGroup, NotebookGroup> = { subject: "status", status: "path", path: "subject" };
export const NOTEBOOK_DEFAULTS: NotebookPrefs = { view: "edit", group: "subject" };

export const SECTION_KINDS = [
  { value: "explanation", label: "Explanation" },
  { value: "example", label: "Example" },
  { value: "gotcha", label: "Gotcha" },
  { value: "qa", label: "Q&A" },
  { value: "problem", label: "Problem" },
  { value: "session", label: "Session" },
  { value: "note", label: "Note" },
] as const;
export const MAX_TITLE = 120;
export const MAX_BODY = 20000;
export const MAX_SECTION_OPS = 100;

export type SectionFields = Pick<SectionView, "kind" | "title" | "body">;

export interface SectionChanges {
  fields: Record<string, Partial<SectionFields>>;
  removed: string[];
  order: string[] | null;
}
export const NO_CHANGES: SectionChanges = { fields: {}, removed: [], order: null };

export function applyChanges(sections: SectionView[], c: SectionChanges): SectionView[] {
  const live = sections.filter((s) => !c.removed.includes(s.id)).map((s) => ({ ...s, ...c.fields[s.id] }));
  if (!c.order) return live;
  const order = c.order;
  const rank = new Map(order.map((id, i) => [id, i]));
  return [...live].sort((a, b) => (rank.get(a.id) ?? order.length) - (rank.get(b.id) ?? order.length));
}

export interface SectionsBatch {
  edits: ({ id: string } & Partial<SectionFields>)[];
  delete: string[];
  order: string[];
}

export type QueueItem =
  | { op: "field"; id: string; field: keyof SectionFields; value: string }
  | { op: "delete"; id: string }
  | { op: "order"; ids: string[] };
export type Queue = Record<string, QueueItem>;

export function toBatch(queue: Queue): SectionsBatch {
  const items = Object.values(queue);
  const gone = new Set(items.flatMap((q) => (q.op === "delete" ? [q.id] : [])));
  const edits = new Map<string, { id: string } & Partial<SectionFields>>();
  let order: string[] = [];
  for (const q of items) {
    if (q.op === "field" && !gone.has(q.id)) edits.set(q.id, { ...edits.get(q.id), id: q.id, [q.field]: q.value });
    if (q.op === "order") order = q.ids.filter((id) => !gone.has(id));
  }
  return { edits: [...edits.values()], delete: [...gone], order };
}

export function dropFailed(c: SectionChanges, failed: QueueItem[]): SectionChanges {
  const fields = { ...c.fields };
  let { removed, order } = c;
  for (const q of failed) {
    if (q.op === "field" && fields[q.id]) {
      const { [q.field]: _dropped, ...rest } = fields[q.id];
      fields[q.id] = rest;
    }
    if (q.op === "delete") removed = removed.filter((id) => id !== q.id);
    if (q.op === "order") order = null;
  }
  return { fields, removed, order };
}

export function bump(epochs: Record<string, number>, failed: QueueItem[]): Record<string, number> {
  const next = { ...epochs };
  for (const q of failed) if (q.op === "field") next[q.id] = (next[q.id] ?? 0) + 1;
  return next;
}

export function move(ids: string[], id: string, by: -1 | 1): string[] {
  const from = ids.indexOf(id);
  const to = from + by;
  if (from < 0 || to < 0 || to >= ids.length) return ids;
  const next = [...ids];
  [next[from], next[to]] = [next[to], next[from]];
  return next;
}

const STATUS_ORDER = ["gap", "stuck", "learning", "taught", "fixed", "new", "mastered", "known", "suppressed"];

export interface ConceptGroup {
  key: string;
  items: ConceptSummary[];
}

export const NO_PATH_GROUP = "Not in a path";

export function groupConcepts(concepts: ConceptSummary[], group: NotebookGroup, query: string): ConceptGroup[] {
  const q = query.trim().toLowerCase();
  const shown = q ? concepts.filter((c) => `${c.subject} ${c.concept}`.toLowerCase().includes(q)) : concepts;
  const by = new Map<string, ConceptSummary[]>();
  for (const c of shown) {
    const key = group === "subject" ? c.subject : group === "status" ? c.status : c.path || NO_PATH_GROUP;
    by.set(key, [...(by.get(key) ?? []), c]);
  }
  const rank = (k: string) => (group === "status" ? STATUS_ORDER.indexOf(k) : group === "path" && k === NO_PATH_GROUP ? 1 : 0);
  return [...by].sort(([a], [b]) => rank(a) - rank(b) || a.localeCompare(b)).map(([key, items]) => ({ key, items }));
}

export const hasDate = (iso: string | null | undefined): iso is string => !!iso && !iso.startsWith("0001-");

export function routeParam(v: string): string {
  try {
    return decodeURIComponent(v);
  } catch {
    return v;
  }
}

/** The notes page of one topic. */
export const notesHref = (subject: string, concept: string) => `/learning/subjects/${encodeURIComponent(subject)}/${encodeURIComponent(concept)}`;
