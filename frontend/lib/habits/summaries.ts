import { dateAt, daysInMonth, elapsedDays } from "@/lib/habits/dates";
import type { Habit } from "@/lib/server/habits";

export type MetadataByKey = Map<string, Record<string, unknown>>;

function metadataFor(habitId: string, period: string, metadata: MetadataByKey): Record<string, unknown> {
  return metadata.get(`${habitId}:${period}`) ?? {};
}

function parseTimeOfDay(value: unknown): number | null {
  if (typeof value !== "string") return null;
  const m = /^(\d{1,2}):(\d{2})$/.exec(value);
  if (!m) return null;
  return Number(m[1]) * 60 + Number(m[2]);
}

function sleepHours(sleptAt: unknown, wokeUp: unknown): number | null {
  const start = parseTimeOfDay(sleptAt);
  const end = parseTimeOfDay(wokeUp);
  if (start === null || end === null) return null;
  return ((end - start + 1440) % 1440) / 60;
}

export interface SleepPoint {
  day: number;
  hours: number | null;
  wakes: number | null;
}

function parseWakes(value: unknown): number | null {
  return typeof value === "number" && Number.isFinite(value) ? value : null;
}

export function sleepSeriesForMonth(habit: Habit, month: string, metadata: MetadataByKey, today: string): SleepPoint[] {
  const days = elapsedDays(month, daysInMonth(month), today);
  const points: SleepPoint[] = [];
  for (let day = 1; day <= days; day++) {
    const entry = metadataFor(habit.id, dateAt(month, day), metadata);
    points.push({ day, hours: sleepHours(entry.slept_at, entry.woke_up), wakes: parseWakes(entry.night_wakes) });
  }
  return points;
}

interface SleepTimes {
  sleptAt: string;
  wokeUp: string;
}

export function latestSleepTimes(habit: Habit, month: string, metadata: MetadataByKey, today: string): SleepTimes | null {
  const days = elapsedDays(month, daysInMonth(month), today);
  for (let day = days; day >= 1; day--) {
    const entry = metadataFor(habit.id, dateAt(month, day), metadata);
    if (typeof entry.slept_at === "string" && typeof entry.woke_up === "string") {
      return { sleptAt: entry.slept_at, wokeUp: entry.woke_up };
    }
  }
  return null;
}

export function latestMetadataEntry(habit: Habit, month: string, metadata: MetadataByKey, today: string): Record<string, unknown> | null {
  const days = elapsedDays(month, daysInMonth(month), today);
  for (let day = days; day >= 1; day--) {
    const entry = metadataFor(habit.id, dateAt(month, day), metadata);
    if (Object.keys(entry).length > 0) return entry;
  }
  return null;
}

export function sumNumericField(habit: Habit, month: string, metadata: MetadataByKey, today: string, field: string): number {
  const days = elapsedDays(month, daysInMonth(month), today);
  let total = 0;
  for (let day = 1; day <= days; day++) {
    const entry = metadataFor(habit.id, dateAt(month, day), metadata);
    if (typeof entry[field] === "number" && Number.isFinite(entry[field])) total += entry[field] as number;
  }
  return total;
}
