import type { GroupMeta, PathItem } from "@/lib/server/paths";
import { humanizeKey } from "@/lib/humanize";

export type GroupBy = string;

export const META_PREFIX = "meta:";

export interface GroupOption {
  value: GroupBy;
  label: string;
}

export interface ItemGroup {
  label: string;
  items: PathItem[];
  icon?: string | null;
  eyebrow?: string;
}

const DIFFICULTY_ORDER = ["easy", "medium", "hard"] as const;
const DIFFICULTY_LABEL: Record<string, string> = { easy: "Easy", medium: "Medium", hard: "Hard" };
const UNSPECIFIED = "Unspecified";
export const DAY_GROUP = "day";

const metaValue = (item: PathItem, key: string): string | number | null => {
  const value = item.metadata?.[key];
  return typeof value === "string" || typeof value === "number" ? value : null;
};
const metaLabel = (key: string) => humanizeKey(key);

export const hasDay = (item: PathItem) => typeof item.day_offset === "number";

function groupByDay(items: PathItem[]): ItemGroup[] {
  const days = new Map<number, PathItem[]>();
  const unplanned: PathItem[] = [];
  for (const item of items) {
    if (typeof item.day_offset !== "number") unplanned.push(item);
    else days.set(item.day_offset, [...(days.get(item.day_offset) ?? []), item]);
  }
  const out = [...days.entries()].sort(([a], [b]) => a - b).map(([day, rows]) => ({ label: `Day ${day + 1}`, items: rows }));
  return unplanned.length ? [...out, { label: UNSPECIFIED, items: unplanned }] : out;
}

export function groupOptions(items: PathItem[], topicLabel: string): GroupOption[] {
  const keys = new Set<string>();
  for (const item of items) for (const key of Object.keys(item.metadata ?? {})) if (metaValue(item, key) !== null) keys.add(key);
  return [
    { value: "none", label: "None" },
    { value: "topic", label: topicLabel },
    { value: "difficulty", label: "Difficulty" },
    ...(items.some(hasDay) ? [{ value: DAY_GROUP, label: "Plan day" }] : []),
    ...[...keys].map((key) => ({ value: META_PREFIX + key, label: metaLabel(key) })),
  ];
}

function groupByMeta(items: PathItem[], key: string, meta: Record<string, GroupMeta>): ItemGroup[] {
  const groups = new Map<string | number, PathItem[]>();
  const missing: PathItem[] = [];
  for (const item of items) {
    const value = metaValue(item, key);
    if (value === null) missing.push(item);
    else groups.set(value, [...(groups.get(value) ?? []), item]);
  }
  const entries = [...groups.entries()];
  if (entries.every(([value]) => typeof value === "number")) entries.sort(([a], [b]) => Number(a) - Number(b));
  const label = (value: string | number) => (typeof value === "number" ? `${metaLabel(key)} ${value}` : value);
  const out = entries.map(([value, rows]) => ({ label: label(value), items: rows, icon: meta[label(value)]?.icon }));
  return missing.length ? [...out, { label: UNSPECIFIED, items: missing }] : out;
}

export function groupItems(items: PathItem[], groupBy: GroupBy, meta: Record<string, GroupMeta> = {}): ItemGroup[] {
  if (groupBy === DAY_GROUP) return groupByDay(items);
  if (groupBy.startsWith(META_PREFIX)) return groupByMeta(items, groupBy.slice(META_PREFIX.length), meta);

  const groups = new Map<string, PathItem[]>();
  for (const item of items) {
    const key = groupBy === "topic" ? item.category ?? UNSPECIFIED : item.difficulty ?? UNSPECIFIED;
    const bucket = groups.get(key);
    if (bucket) bucket.push(item);
    else groups.set(key, [item]);
  }

  if (groupBy === "difficulty") {
    const orderedKeys = [...DIFFICULTY_ORDER, UNSPECIFIED];
    return orderedKeys
      .filter((key) => groups.has(key))
      .map((key) => ({ label: DIFFICULTY_LABEL[key] ?? key, items: groups.get(key) ?? [] }));
  }

  return Array.from(groups.entries()).map(([label, groupItems]) => ({ label, items: groupItems, icon: meta[label]?.icon }));
}

export function phaseGroups(items: PathItem[]): PathItem[] {
  return [...items].sort((a, b) => a.order_index - b.order_index).map((i) => ({ ...i, category: i.group_path?.[0] ?? i.category }));
}
