import { ENGLISH } from "@/lib/i18n/translate";
import type { Translate } from "@/lib/i18n/translate";
import type { DURATION_UNIT_OPTIONS } from "@/lib/constants";

export type DurationUnit = (typeof DURATION_UNIT_OPTIONS)[number]["value"];

const DAYS_PER_UNIT: Record<DurationUnit, number> = { days: 1, weeks: 7, months: 30 };
const MAX_DURATION_DAYS = 1095;

export function toDays(value: string | number, unit: DurationUnit): number {
  const n = Math.round(Number(value) * DAYS_PER_UNIT[unit]);
  return Number.isFinite(n) && n > 0 ? Math.min(n, MAX_DURATION_DAYS) : 0;
}

export function splitDays(days: number | null | undefined): { value: string; unit: DurationUnit } {
  if (!days) return { value: "", unit: "weeks" };
  if (days % 30 === 0 && days >= 60) return { value: String(days / 30), unit: "months" };
  if (days % 7 === 0) return { value: String(days / 7), unit: "weeks" };
  return { value: String(days), unit: "days" };
}

export function formatDuration(days: number, { plural }: Pick<Translate, "plural"> = ENGLISH): string {
  const { value, unit } = splitDays(days);
  if (unit === "days") return plural({ one: "{count} day", other: "{count} days" }, Number(value));
  if (unit === "weeks") return plural({ one: "{count} week", other: "{count} weeks" }, Number(value));
  return plural({ one: "{count} month", other: "{count} months" }, Number(value));
}
