import { toDateInput } from "@/lib/paths/revision";
import type { PathItem } from "@/lib/server/paths";

/** Inclusive local-day range; `from === to` is a single day. */
export interface SolvedRange {
  from: string;
  to: string;
}

const DAY = /^\d{4}-\d{2}-\d{2}$/;

/** URL form: `2026-11-05` (one day) or `2026-11-01..2026-11-09`. Anything else means no filter. */
export function parseSolvedRange(raw: string | null): SolvedRange | null {
  if (!raw) return null;
  const [from, to = from] = raw.split("..");
  if (!DAY.test(from) || !DAY.test(to)) return null;
  return from <= to ? { from, to } : { from: to, to: from };
}

export function formatSolvedRange({ from, to }: SolvedRange): string {
  return from === to ? from : `${from}..${to}`;
}

/** Solved on a day inside the range, judged in the viewer's time zone (ISO dates compare as strings). */
export function solvedInRange(item: Pick<PathItem, "status" | "solved_at">, range: SolvedRange): boolean {
  if (item.status === "todo" || !item.solved_at) return false;
  const day = toDateInput(new Date(item.solved_at));
  return day >= range.from && day <= range.to;
}

/** Quick picks counted back from `today`, a local `YYYY-MM-DD`. */
export function lastDays(days: number, now = new Date()): SolvedRange {
  const start = new Date(now);
  start.setDate(start.getDate() - (days - 1));
  return { from: toDateInput(start), to: toDateInput(now) };
}
