import { DIFFICULTY_OPTIONS } from "@/lib/constants";
import { checkState } from "@/lib/paths/check-state";
import { noteText } from "@/lib/paths/note-text";
import { revisionState, toDateInput } from "@/lib/paths/revision";
import type { PathItem } from "@/lib/server/paths";

export interface Tally {
  label: string;
  done: number;
  total: number;
}

export type RevisionBucket = "overdue" | "due" | "upcoming" | "complete" | "skipped";

export interface Insights {
  total: number;
  solved: number;
  notes: number;
  /** Revisions logged across all problems. */
  revisions: number;
  /** Solved problems by where their revision stands. */
  buckets: Record<RevisionBucket, number>;
  byDifficulty: Tally[];
  /** Largest topics first. */
  byTopic: Tally[];
  /** Problems solved plus revisions done, by local day (`YYYY-MM-DD`). */
  activity: Map<string, number>;
  /** The first problem (in path order) not solved yet, or null when all are. */
  nextUp: PathItem | null;
  /** Problems whose revision can be logged now, most overdue first. */
  toRevise: RevisionDue[];
  /** Total solved at the end of each day, from the first solve (at most `SERIES_DAYS` back) to today. */
  series: { date: string; total: number }[];
}

/** A solved problem whose revision can be logged now; `daysUntil` is negative once overdue. */
export interface RevisionDue {
  item: PathItem;
  daysUntil: number;
}

export const SERIES_DAYS = 180;
const TOPIC_LIMIT = 12;
const DAY_MS = 86_400_000;

const isSolved = (item: PathItem) => item.status !== "todo" && Boolean(item.solved_at);

function tally(items: PathItem[], keyOf: (item: PathItem) => string | null, labelOf: (key: string) => string): Tally[] {
  const rows = new Map<string, Tally>();
  for (const item of items) {
    const key = keyOf(item);
    if (!key) continue;
    const row = rows.get(key) ?? { label: labelOf(key), done: 0, total: 0 };
    row.total += 1;
    if (isSolved(item)) row.done += 1;
    rows.set(key, row);
  }
  return [...rows.values()];
}

/** Every number and series the insights view draws, computed from the path's problems (as the page shows them) and its revision schedule. */
export function buildInsights(items: PathItem[], intervals: number[], now: Date): Insights {
  const buckets: Record<RevisionBucket, number> = { overdue: 0, due: 0, upcoming: 0, complete: 0, skipped: 0 };
  const activity = new Map<string, number>();
  const bump = (iso: string) => {
    const day = toDateInput(new Date(iso));
    activity.set(day, (activity.get(day) ?? 0) + 1);
  };
  const solveDays = new Map<string, number>();
  let revisions = 0;

  for (const item of items) {
    if (!isSolved(item)) continue;
    const phase = revisionState(item, intervals, now).phase;
    buckets[phase === "unsolved" ? "upcoming" : phase] += 1;
    bump(item.solved_at as string);
    const day = toDateInput(new Date(item.solved_at as string));
    solveDays.set(day, (solveDays.get(day) ?? 0) + 1);
    for (const review of item.reviews ?? []) {
      bump(review);
      revisions += 1;
    }
  }

  const difficultyLabel = new Map<string, string>(DIFFICULTY_OPTIONS.map((o) => [o.value, o.label]));
  const byDifficulty = tally(items, (i) => i.difficulty, (k) => difficultyLabel.get(k) ?? k).sort(
    (a, b) => DIFFICULTY_OPTIONS.findIndex((o) => o.label === a.label) - DIFFICULTY_OPTIONS.findIndex((o) => o.label === b.label),
  );
  const byTopic = tally(items, (i) => i.category, (k) => k)
    .sort((a, b) => b.total - a.total)
    .slice(0, TOPIC_LIMIT);

  const series: Insights["series"] = [];
  const first = [...solveDays.keys()].sort()[0];
  if (first) {
    const earliest = new Date(now.getTime() - (SERIES_DAYS - 1) * DAY_MS);
    let day = new Date(Math.max(new Date(`${first}T12:00:00`).getTime(), new Date(toDateInput(earliest) + "T12:00:00").getTime()));
    let total = 0;
    // problems solved before the window start the line already counted
    for (const [d, n] of solveDays) if (d < toDateInput(day)) total += n;
    const last = toDateInput(now);
    for (let guard = 0; guard <= SERIES_DAYS + 1; guard++) {
      const key = toDateInput(day);
      total += solveDays.get(key) ?? 0;
      series.push({ date: key, total });
      if (key >= last) break;
      day = new Date(day.getTime() + DAY_MS);
    }
  }

  const nextUp = items.filter((i) => i.status === "todo").sort((a, b) => a.order_index - b.order_index)[0] ?? null;
  const toRevise = items
    .filter((i) => checkState(i, intervals, now) === "due")
    .map((item) => ({ item, daysUntil: revisionState(item, intervals, now).daysUntil ?? 0 }))
    .sort((a, b) => a.daysUntil - b.daysUntil);

  return {
    nextUp,
    toRevise,
    total: items.length,
    solved: items.filter(isSolved).length,
    notes: items.filter((i) => noteText(i.notes) !== "").length,
    revisions,
    buckets,
    byDifficulty,
    byTopic,
    activity,
    series,
  };
}
