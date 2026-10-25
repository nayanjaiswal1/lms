import type { GroupMeta, PathItem } from "@/lib/server/paths";

export type GroupBy = "none" | "topic" | "difficulty";

export interface ItemGroup {
  label: string;
  items: PathItem[];
  /** Icon name from the path's `group_meta` (topic groups only). */
  icon?: string | null;
}

const DIFFICULTY_ORDER = ["easy", "medium", "hard"] as const;
const DIFFICULTY_LABEL: Record<string, string> = { easy: "Easy", medium: "Medium", hard: "Hard" };
const UNSPECIFIED = "Unspecified";

/** Buckets items by topic or difficulty; difficulty groups follow easy → hard, topics keep first-seen order. */
export function groupItems(items: PathItem[], groupBy: GroupBy, meta: Record<string, GroupMeta> = {}): ItemGroup[] {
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
