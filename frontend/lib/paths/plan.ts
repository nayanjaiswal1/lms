import { DIFFICULTY_OPTIONS, PATH_ITEM_LIMITS, PATH_ITEM_TYPE_OPTIONS, PATH_PLAN_COPY } from "@/lib/constants";
import type { Difficulty, ItemType } from "@/lib/server/paths";

/** The planning fields of a path item as the forms hold them. `day` is 1-based (the API's day_offset + 1). */
interface PlanValues {
  day_offset: number | null;
  cue_text: string | null;
  estimated_minutes: number | null;
}

export interface ItemFormValues extends PlanValues {
  title: string;
  external_url: string | null;
  /** Only present when the form has a details field (the edit dialog). */
  description?: string;
  category?: string;
  difficulty?: Difficulty;
  item_type?: ItemType;
  group_path?: string[];
}

export type FieldErrors = Partial<Record<keyof ItemFormValues, string>>;

/** The link when it is http(s), else undefined: stored links are untrusted, so never put another scheme in an href. */
export function safeHref(url: string | null | undefined): string | undefined {
  return url && /^https?:\/\//i.test(url) ? url : undefined;
}

const text = (fd: FormData, key: string) => String((fd.get(key) as string | null) ?? "").trim();

function wholeNumber(raw: string, min: number, max: number): number | null | undefined {
  if (!raw) return null;
  const n = Number(raw);
  return Number.isInteger(n) && n >= min && n <= max ? n : undefined;
}

/** Reads and checks the item form (title, link, details, day, cue, minutes); the server stays authoritative. */
export function readItemForm(fd: FormData): { values: ItemFormValues; errors: FieldErrors } {
  const errors: FieldErrors = {};
  const title = text(fd, "title");
  if (!title) errors.title = PATH_PLAN_COPY.titleRequired;
  else if (Array.from(title).length > PATH_ITEM_LIMITS.titleMax) errors.title = PATH_PLAN_COPY.titleTooLong;

  const link = text(fd, "external_url");
  if (link && !safeHref(link)) errors.external_url = PATH_PLAN_COPY.urlInvalid;

  const day = wholeNumber(text(fd, "day"), 1, PATH_ITEM_LIMITS.dayOffsetMax + 1);
  if (day === undefined) errors.day_offset = PATH_PLAN_COPY.dayInvalid;

  const cue = text(fd, "cue_text");
  if (Array.from(cue).length > PATH_ITEM_LIMITS.cueMax) errors.cue_text = PATH_PLAN_COPY.cueTooLong;

  const minutes = wholeNumber(text(fd, "estimated_minutes"), 1, PATH_ITEM_LIMITS.minutesMax);
  if (minutes === undefined) errors.estimated_minutes = PATH_PLAN_COPY.minutesInvalid;

  const description = fd.has("description") ? text(fd, "description") : undefined;
  if (description !== undefined && Array.from(description).length > PATH_ITEM_LIMITS.descriptionMax) errors.description = PATH_PLAN_COPY.descriptionTooLong;

  const extra: Partial<ItemFormValues> = {};
  if (fd.has("category")) {
    extra.category = text(fd, "category");
    if (Array.from(extra.category).length > PATH_ITEM_LIMITS.categoryMax) errors.category = PATH_PLAN_COPY.categoryTooLong;
  }
  const difficulty = DIFFICULTY_OPTIONS.find((o) => o.value === text(fd, "difficulty"));
  if (difficulty) extra.difficulty = difficulty.value;
  const type = PATH_ITEM_TYPE_OPTIONS.find((o) => o.value === text(fd, "item_type"));
  if (type) extra.item_type = type.value;
  if (fd.has("phase")) {
    const phase = text(fd, "phase");
    const milestone = text(fd, "milestone");
    if (phase.includes("/") || milestone.includes("/")) errors.group_path = PATH_PLAN_COPY.groupInvalid;
    else if (milestone && !phase) errors.group_path = PATH_PLAN_COPY.milestoneNeedsPhase;
    else extra.group_path = phase ? (milestone ? [phase, milestone] : [phase]) : [];
  }

  return {
    errors,
    values: {
      title,
      ...extra,
      ...(description === undefined ? {} : { description }),
      external_url: link || null,
      day_offset: day === null || day === undefined ? null : day - 1,
      cue_text: cue || null,
      estimated_minutes: minutes ?? null,
    },
  };
}

/** A local calendar date as YYYY-MM-DD (what the API and `<input type="date">` use). */
export function toIsoDate(date: Date): string {
  const pad = (n: number) => String(n).padStart(2, "0");
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`;
}

/** Parses YYYY-MM-DD as a local date (not UTC, which would shift the day west of Greenwich). */
export function parseIsoDate(iso: string): Date {
  const [y, m, d] = iso.split("-").map(Number);
  return new Date(y, m - 1, d);
}

/**
 * The item as it will look after an edit. due_on follows the new day_offset: the start date is recovered from
 * the current due_on - day_offset, so with no current due date there is nothing to count from and it is null
 * until the server's copy arrives.
 */
export function applyItemPatch<T extends { day_offset?: number | null; due_on?: string | null }>(current: T, patch: Partial<T>): T {
  const next = { ...current, ...patch };
  if (patch.day_offset === undefined) return next;
  const { due_on: dueOn, day_offset: oldOffset } = current;
  if (typeof next.day_offset !== "number" || !dueOn || typeof oldOffset !== "number") return { ...next, due_on: null };
  const due = parseIsoDate(dueOn);
  due.setDate(due.getDate() - oldOffset + next.day_offset);
  return { ...next, due_on: toIsoDate(due) };
}

/**
 * The due-date label of a not-yet-done item. A missed date is stated plainly ("Was due ..."), never as a failure.
 */
export function dueLabel(dueOn: string, today: Date, locale?: string): string {
  const due = parseIsoDate(dueOn);
  const day = new Date(today.getFullYear(), today.getMonth(), today.getDate());
  const shown = new Intl.DateTimeFormat(locale, { weekday: "short", day: "numeric", month: "short" }).format(due);
  if (due.getTime() === day.getTime()) return "Due today";
  return due.getTime() > day.getTime() ? `Due ${shown}` : `Was due ${shown}`;
}
