import type { SheetItem } from "@/lib/server/sheets";

export type GroupBy = "none" | "topic" | "difficulty";

export interface ItemGroup {
  label: string;
  items: SheetItem[];
}

const DIFFICULTY_ORDER = ["easy", "medium", "hard"] as const;
const DIFFICULTY_LABEL: Record<string, string> = { easy: "Easy", medium: "Medium", hard: "Hard" };
const UNSPECIFIED = "Unspecified";

/** Buckets items by topic or difficulty; difficulty groups follow easy → hard, topics keep first-seen order. */
export function groupItems(items: SheetItem[], groupBy: GroupBy): ItemGroup[] {
  const groups = new Map<string, SheetItem[]>();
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

  return Array.from(groups.entries()).map(([label, groupItems]) => ({ label, items: groupItems }));
}
