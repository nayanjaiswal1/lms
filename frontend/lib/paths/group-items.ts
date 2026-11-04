import type { GroupMeta, PathItem } from "@/lib/server/paths";

/** "none", "topic", "difficulty", or `meta:<key>` to group by a path-item metadata key (e.g. `meta:day`). */
export type GroupBy = string;

export const META_PREFIX = "meta:";

export interface GroupOption {
  value: GroupBy;
  label: string;
}

export interface ItemGroup {
  label: string;
  items: PathItem[];
  /** Icon name from the path's `group_meta` (topic groups only). */
  icon?: string | null;
  /** A heading drawn above this group, for the first of a run that shares one (a course's section groups). */
  eyebrow?: string;
}

const DIFFICULTY_ORDER = ["easy", "medium", "hard"] as const;
const DIFFICULTY_LABEL: Record<string, string> = { easy: "Easy", medium: "Medium", hard: "Hard" };
const UNSPECIFIED = "Unspecified";
/** Groups by the item's planned day (`day_offset`), earliest first. */
export const DAY_GROUP = "day";

const metaValue = (item: PathItem, key: string): string | number | null => {
  const value = item.metadata?.[key];
  return typeof value === "string" || typeof value === "number" ? value : null;
};
const metaLabel = (key: string) => key.charAt(0).toUpperCase() + key.slice(1).replace(/_/g, " ");

export const hasDay = (item: PathItem) => typeof item.day_offset === "number";

/** Planned-day groups ("Day 1" = offset 0), earliest first, unplanned items last. */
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

/** The groupings a path's data supports: the built-ins plus one per metadata key its items carry, so new data needs no code. */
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

/** Metadata groups in value order (numbers numerically, else first-seen), items without the key last. */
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

/** Buckets items by topic or difficulty; difficulty groups follow easy → hard, topics keep first-seen order. */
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

/**
 * A roadmap's items, in order, with the phase as the topic so one grouping (and one table column) serves both kinds.
 * A list's items are returned as they are.
 */
export function phaseGroups(items: PathItem[], kind: "list" | "roadmap"): PathItem[] {
  const ordered = [...items].sort((a, b) => a.order_index - b.order_index);
  return kind === "roadmap" ? ordered.map((i) => ({ ...i, category: i.group_path?.[0] ?? i.category })) : ordered;
}
