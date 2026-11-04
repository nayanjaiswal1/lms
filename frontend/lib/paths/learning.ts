import type { JSONContent } from "@tiptap/react";
import { LEARNING_LIMITS } from "@/lib/constants";
import { parseIsoDate, toIsoDate } from "@/lib/paths/plan";
import type { PathItem } from "@/lib/server/paths";

const DAY_MS = 86_400_000;

/** Whole days from `from` to `to` (YYYY-MM-DD, local calendar). */
function daysBetween(from: string, to: string): number {
  return Math.round((parseIsoDate(to).getTime() - parseIsoDate(from).getTime()) / DAY_MS);
}

/** Planned days (1-based) whose minutes add up to more than `limit`. */
export function overloadedDays(
  items: Pick<PathItem, "day_offset" | "estimated_minutes">[],
  limit: number = LEARNING_LIMITS.dayMinutesSoft,
): { day: number; minutes: number }[] {
  const totals = new Map<number, number>();
  for (const { day_offset, estimated_minutes } of items) {
    if (typeof day_offset === "number") totals.set(day_offset, (totals.get(day_offset) ?? 0) + (estimated_minutes ?? 0));
  }
  return [...totals]
    .filter(([, minutes]) => minutes > limit)
    .sort(([a], [b]) => a - b)
    .map(([offset, minutes]) => ({ day: offset + 1, minutes }));
}

/**
 * Distinct days before `today` that still hold an open item, and the start date that would put the first
 * open day on today (null when nothing is behind).
 */
export function missedDays(
  items: Pick<PathItem, "day_offset" | "due_on" | "status">[],
  today: Date,
): { count: number; shiftTo: string | null } {
  const todayIso = toIsoDate(today);
  const behind = items.filter((i) => i.status !== "done" && i.due_on && i.due_on < todayIso && typeof i.day_offset === "number");
  if (behind.length === 0) return { count: 0, shiftTo: null };
  const firstOpen = Math.min(...behind.map((i) => i.day_offset as number));
  const start = parseIsoDate(todayIso);
  start.setDate(start.getDate() - firstOpen);
  return { count: new Set(behind.map((i) => i.due_on)).size, shiftTo: toIsoDate(start) };
}

/** How many of the last `window` days (today included) had an item done. Never a resetting streak. */
export function activeDays(items: Pick<PathItem, "solved_at">[], today: Date, window: number = LEARNING_LIMITS.activityWindowDays): number {
  const todayIso = toIsoDate(today);
  const days = new Set<string>();
  for (const { solved_at } of items) {
    if (!solved_at) continue;
    const day = toIsoDate(new Date(solved_at));
    const ago = daysBetween(day, todayIso);
    if (ago >= 0 && ago < window) days.add(day);
  }
  return days.size;
}

/**
 * The note as one line of text, or null when it holds more than a single plain paragraph (so a one-line box
 * never overwrites a richer note written in the notes panel).
 */
export function plainNote(notes: JSONContent | null | undefined): string | null {
  const blocks = notes?.content ?? [];
  if (blocks.length === 0) return "";
  if (blocks.length > 1 || blocks[0].type !== "paragraph") return null;
  const inline = blocks[0].content ?? [];
  return inline.every((n) => n.type === "text" && !n.marks?.length) ? inline.map((n) => n.text ?? "").join("") : null;
}

export function noteDoc(text: string): JSONContent {
  const value = text.trim();
  return { type: "doc", content: value ? [{ type: "paragraph", content: [{ type: "text", text: value }] }] : [] };
}
