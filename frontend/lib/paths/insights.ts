import { DIFFICULTY_OPTIONS } from "@/lib/constants";
import { checkState } from "@/lib/paths/check-state";
import { noteText } from "@/lib/paths/note-text";
import { dayDiff, revisionState, toDateInput } from "@/lib/paths/revision";
import type { PathItem } from "@/lib/server/paths";
import { isOpen } from "@/lib/paths/status";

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
  revisions: number;
  buckets: Record<RevisionBucket, number>;
  byDifficulty: Tally[];
  byTopic: Tally[];
  activity: Map<string, number>;
  unsolved: PathItem[];
  toRevise: RevisionDue[];
  streak: number;
  schedule: { date: string; count: number }[];
  week: { solved: number; revised: number; previous: number };
  series: { date: string; total: number }[];
}

export interface RevisionDue {
  item: PathItem;
  daysUntil: number;
}

const SERIES_DAYS = 180;
const TOPIC_LIMIT = 12;
const DAY_MS = 86_400_000;
const WEEK_DAYS = 7;

const isSolved = (item: PathItem) => !isOpen(item.status) && Boolean(item.solved_at);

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

function dayKey(now: Date, offset: number): string {
  return toDateInput(new Date(now.getFullYear(), now.getMonth(), now.getDate() + offset));
}

function streakOf(activity: Map<string, number>, now: Date): number {
  let back = activity.has(dayKey(now, 0)) ? 0 : 1;
  let length = 0;
  for (; activity.has(dayKey(now, -back)); back++) length += 1;
  return length;
}

export function buildInsights(items: PathItem[], intervals: number[], now: Date): Insights {
  const buckets: Record<RevisionBucket, number> = { overdue: 0, due: 0, upcoming: 0, complete: 0, skipped: 0 };
  const activity = new Map<string, number>();
  const bump = (iso: string) => {
    const day = toDateInput(new Date(iso));
    activity.set(day, (activity.get(day) ?? 0) + 1);
  };
  const solveDays = new Map<string, number>();
  let revisions = 0;
  const week = { solved: 0, revised: 0, previous: 0 };
  const countWeek = (iso: string, kind: "solved" | "revised") => {
    const ago = dayDiff(now, new Date(iso));
    if (ago >= 0 && ago < WEEK_DAYS) week[kind] += 1;
    else if (ago >= WEEK_DAYS && ago < 2 * WEEK_DAYS) week.previous += 1;
  };
  const schedule = Array.from({ length: WEEK_DAYS }, (_, i) => ({ date: dayKey(now, i + 1), count: 0 }));

  for (const item of items) {
    if (!isSolved(item)) continue;
    const { phase, daysUntil } = revisionState(item, intervals, now);
    if (daysUntil !== null && daysUntil >= 1 && daysUntil <= WEEK_DAYS) schedule[daysUntil - 1].count += 1;
    buckets[phase === "unsolved" ? "upcoming" : phase] += 1;
    bump(item.solved_at as string);
    countWeek(item.solved_at as string, "solved");
    const day = toDateInput(new Date(item.solved_at as string));
    solveDays.set(day, (solveDays.get(day) ?? 0) + 1);
    for (const review of item.reviews ?? []) {
      bump(review);
      countWeek(review, "revised");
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

  const unsolved = items.filter((i) => isOpen(i.status)).sort((a, b) => a.order_index - b.order_index);
  const toRevise = items
    .filter((i) => checkState(i, intervals, now) === "due")
    .map((item) => ({ item, daysUntil: revisionState(item, intervals, now).daysUntil ?? 0 }))
    .sort((a, b) => a.daysUntil - b.daysUntil);

  return {
    unsolved,
    toRevise,
    streak: streakOf(activity, now),
    schedule,
    week,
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
