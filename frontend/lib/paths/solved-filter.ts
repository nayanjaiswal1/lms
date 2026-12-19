import { toDateInput } from "@/lib/paths/revision";
import type { PathItem } from "@/lib/server/paths";
import { isOpen } from "@/lib/paths/status";

export interface SolvedRange {
  from: string;
  to: string;
}

const DAY = /^\d{4}-\d{2}-\d{2}$/;

export function parseSolvedRange(raw: string | null): SolvedRange | null {
  if (!raw) return null;
  const [from, to = from] = raw.split("..");
  if (!DAY.test(from) || !DAY.test(to)) return null;
  return from <= to ? { from, to } : { from: to, to: from };
}

export function formatSolvedRange({ from, to }: SolvedRange): string {
  return from === to ? from : `${from}..${to}`;
}

export function solvedInRange(item: Pick<PathItem, "status" | "solved_at">, range: SolvedRange): boolean {
  if (isOpen(item.status) || !item.solved_at) return false;
  const day = toDateInput(new Date(item.solved_at));
  return day >= range.from && day <= range.to;
}

export function lastDays(days: number, now = new Date()): SolvedRange {
  const start = new Date(now);
  start.setDate(start.getDate() - (days - 1));
  return { from: toDateInput(start), to: toDateInput(now) };
}
