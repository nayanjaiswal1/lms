import { DIFFICULTY_OPTIONS } from "@/lib/constants";
import type { Avatar, Column, Row } from "@/vendor/notion-table/notion-table";
import type { PathItem } from "@/lib/server/paths";
import { checkState, type CheckState } from "@/lib/paths/check-state";
import { META_PREFIX, type GroupBy } from "@/lib/paths/group-items";
import { revisionState, type RevisionPhase } from "@/lib/paths/revision";

const CHECK_LABEL: Record<CheckState, string> = {
  todo: "To do",
  done: "Done",
  due: "Revision due",
};

export const STARRED_LABEL = "★ Starred";
const UNSTARRED_LABEL = "Not starred";

const DIFFICULTY_LABEL: Record<string, string> = Object.fromEntries(
  DIFFICULTY_OPTIONS.map((o) => [o.value, o.label]),
);

const GRID_COLUMNS: Column[] = [
  { key: "status", label: "Status", type: "tristate", nameKey: "title", options: [CHECK_LABEL.todo, CHECK_LABEL.done, CHECK_LABEL.due], width: 72, compact: 64, align: "center" },
  { key: "starred", label: "Star", type: "tristate", icon: "star", nameKey: "title", options: [UNSTARRED_LABEL, STARRED_LABEL], width: 56, compact: 52, align: "center" },
  { key: "day", label: "Day", type: "number", width: 70, readonly: true },
  { key: "topic", label: "Topic", width: 180, compact: 96, readonly: true },
  { key: "title", label: "Problem", readonly: true, href: "url", avatars: "buddies" },
  { key: "difficulty", label: "Difficulty", width: 110, readonly: true },
  { key: "revision", label: "Revision", readonly: true, clickable: true, toneKey: "revisionTone", width: 170 },
];

export function redundantColumns(groupBy: GroupBy, filters: readonly string[]): string[] {
  const hidden: string[] = [];
  if (groupBy === "topic") hidden.push("topic");
  if (groupBy === "difficulty") hidden.push("difficulty");
  if (groupBy.startsWith(META_PREFIX)) hidden.push(groupBy.slice(META_PREFIX.length));
  if (filters.length === 1) hidden.push(filters[0] === "starred" ? "starred" : "status");
  return hidden;
}

export function gridColumns(items: PathItem[], hidden: readonly string[] = [], tracked = true): Column[] {
  const hasData: Record<string, boolean> = {
    day: items.some((item) => typeof item.metadata?.day === "number"),
    topic: items.some((item) => item.category),
    difficulty: items.some((item) => item.difficulty),
  };
  const untracked = tracked ? [] : ["starred", "revision"];
  return GRID_COLUMNS.filter((col) => !hidden.includes(col.key) && !untracked.includes(col.key) && hasData[col.key] !== false).map((col) =>
    !tracked && col.key === "status" ? { ...col, options: [CHECK_LABEL.todo, CHECK_LABEL.done] } : col,
  );
}

export const noteSlot = (topicTag: string) => `note-${topicTag}`;

const LAST_OPENED_COLOR = "b-yellow";

export interface GridRow extends Row {
  topicTag: string;
  check: CheckState;
}

const REVISION_TONE: Record<RevisionPhase, string> = {
  unsolved: "muted",
  skipped: "muted",
  upcoming: "",
  due: "due",
  overdue: "overdue",
  complete: "ok",
};

export function toGridRows(
  items: PathItem[],
  intervals: number[],
  lastOpenedId: string | null = null,
  today: Date | null = null,
  buddyAvatars: (topicTag: string) => Avatar[] = () => [],
  openNotes: ReadonlySet<string> = new Set(),
): GridRow[] {
  return items.map((item) => {
    const revision = today ? revisionState(item, intervals, today) : null;
    const check = checkState(item, intervals, today);
    return {
      status: CHECK_LABEL[check],
      check,
      starred: item.is_starred ? STARRED_LABEL : UNSTARRED_LABEL,
      day: typeof item.metadata?.day === "number" ? item.metadata.day : "",
      topic: item.category ?? "",
      title: item.title,
      buddies: buddyAvatars(item.topic_tag),
      difficulty: item.difficulty ? DIFFICULTY_LABEL[item.difficulty] : "",
      revision: revision?.label ?? "",
      revisionTone: revision ? REVISION_TONE[revision.phase] : "",
      url: item.external_url ?? "",
      topicTag: item.topic_tag,
      ...(openNotes.has(item.topic_tag) && { _detail: noteSlot(item.topic_tag) }),
      ...(item.id === lastOpenedId && { _color: LAST_OPENED_COLOR }),
    };
  });
}
