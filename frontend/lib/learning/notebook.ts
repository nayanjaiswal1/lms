import type { ConceptSummary, SectionView } from "@/lib/server/concepts";

/** knowledge.ViewEdit / ViewRead and GroupSubject / GroupStatus. */
export const NOTEBOOK_VIEWS = ["edit", "read"] as const;
export const NOTEBOOK_GROUPS = ["subject", "status"] as const;
export type NotebookView = (typeof NOTEBOOK_VIEWS)[number];
export type NotebookGroup = (typeof NOTEBOOK_GROUPS)[number];
export interface NotebookPrefs {
  view: NotebookView;
  group: NotebookGroup;
}
/** knowledge.DefaultPrefs */
export const NOTEBOOK_DEFAULTS: NotebookPrefs = { view: "edit", group: "subject" };

/** knowledge.SectionKinds, with the label each block shows. */
export const SECTION_KINDS = [
  { value: "explanation", label: "Explanation" },
  { value: "example", label: "Example" },
  { value: "gotcha", label: "Gotcha" },
  { value: "qa", label: "Q&A" },
  { value: "problem", label: "Problem" },
  { value: "session", label: "Session" },
] as const;
/** knowledge.MaxSectionTitleRunes / MaxSectionBodyRunes */
export const MAX_TITLE = 120;
export const MAX_BODY = 4000;
/** knowledge.MaxSectionOps */
export const MAX_SECTION_OPS = 100;

export type SectionFields = Pick<SectionView, "kind" | "title" | "body">;

/** What the learner changed so far, by section id; the page shows it over the server's sections. */
export interface SectionChanges {
  fields: Record<string, Partial<SectionFields>>;
  removed: string[];
  /** Ids in the wanted order; null while the order is untouched. */
  order: string[] | null;
}
export const NO_CHANGES: SectionChanges = { fields: {}, removed: [], order: null };

/** The sections as the learner sees them: server rows with the pending changes applied. */
export function applyChanges(sections: SectionView[], c: SectionChanges): SectionView[] {
  const live = sections.filter((s) => !c.removed.includes(s.id)).map((s) => ({ ...s, ...c.fields[s.id] }));
  if (!c.order) return live;
  const order = c.order;
  const rank = new Map(order.map((id, i) => [id, i]));
  // Sections the order does not know (added meanwhile) keep their place after the known ones.
  return [...live].sort((a, b) => (rank.get(a.id) ?? order.length) - (rank.get(b.id) ?? order.length));
}

export interface SectionsBatch {
  edits: ({ id: string } & Partial<SectionFields>)[];
  delete: string[];
  order: string[];
}

/** One queued change; the saver keeps the last one per key (`f:<id>:<field>`, `d:<id>`, `o`). */
export type QueueItem =
  | { op: "field"; id: string; field: keyof SectionFields; value: string }
  | { op: "delete"; id: string }
  | { op: "order"; ids: string[] };
export type Queue = Record<string, QueueItem>;

/** The one request for a set of queued changes: the same shape as the backend's SectionsEdit. */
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

/** The changes minus the ones a rejected request carried: the shown page reverts for those and keeps the rest. */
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

/** Bumps the remount counter of every block whose field edit failed. */
export function bump(epochs: Record<string, number>, failed: QueueItem[]): Record<string, number> {
  const next = { ...epochs };
  for (const q of failed) if (q.op === "field") next[q.id] = (next[q.id] ?? 0) + 1;
  return next;
}

/** Moves one section a step up or down in the shown order. */
export function move(ids: string[], id: string, by: -1 | 1): string[] {
  const from = ids.indexOf(id);
  const to = from + by;
  if (from < 0 || to < 0 || to >= ids.length) return ids;
  const next = [...ids];
  [next[from], next[to]] = [next[to], next[from]];
  return next;
}

/** Status groups in the order the sidebar lists them: what needs work first. */
const STATUS_ORDER = ["gap", "stuck", "learning", "taught", "fixed", "new", "mastered", "known", "suppressed"];

export interface ConceptGroup {
  key: string;
  items: ConceptSummary[];
}

/** The sidebar tree: concepts matching `query`, grouped by subject (A-Z) or by status (needs work first). */
export function groupConcepts(concepts: ConceptSummary[], group: NotebookGroup, query: string): ConceptGroup[] {
  const q = query.trim().toLowerCase();
  const shown = q ? concepts.filter((c) => `${c.subject} ${c.concept}`.toLowerCase().includes(q)) : concepts;
  const by = new Map<string, ConceptSummary[]>();
  for (const c of shown) {
    const key = group === "subject" ? c.subject : c.status;
    by.set(key, [...(by.get(key) ?? []), c]);
  }
  const rank = (k: string) => (group === "status" ? STATUS_ORDER.indexOf(k) : 0);
  return [...by].sort(([a], [b]) => rank(a) - rank(b) || a.localeCompare(b)).map(([key, items]) => ({ key, items }));
}

/** The backend sends a missing date as null or Go's zero time ("0001-01-01..."); neither is a due date. */
export const hasDate = (iso: string | null | undefined): iso is string => !!iso && !iso.startsWith("0001-");
