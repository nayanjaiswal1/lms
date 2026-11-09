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
  // Checkbox order = the three looks: unchecked, checked, mixed (revision due). A click's effect comes from the problem's state, not from the cycle (see PathGridTable).
  { key: "status", label: "Status", type: "tristate", options: [CHECK_LABEL.todo, CHECK_LABEL.done, CHECK_LABEL.due], width: 72, compact: 44, align: "center" },
  { key: "starred", label: "Star", type: "tristate", icon: "star", options: [UNSTARRED_LABEL, STARRED_LABEL], width: 56, compact: 40, align: "center" },
  { key: "day", label: "Day", type: "number", width: 70, readonly: true },
  { key: "topic", label: "Topic", width: 180, compact: 96, readonly: true },
  { key: "title", label: "Problem", readonly: true, href: "url", avatars: "buddies" },
  { key: "difficulty", label: "Difficulty", width: 110, readonly: true },
  // Clicking a revision cell opens the revision panel (see PathGridTable).
  { key: "revision", label: "Revision", readonly: true, clickable: true, toneKey: "revisionTone", width: 170 },
];

/**
 * Columns that a grouping or a single status filter already states for every visible row:
 * grouping by topic/difficulty/metadata key (e.g. day) makes that column constant per group, and one `done` / `revisit`
 * / `starred` filter makes Status / Star constant. Showing them again is noise.
 */
export function redundantColumns(groupBy: GroupBy, filters: readonly string[]): string[] {
  const hidden: string[] = [];
  if (groupBy === "topic") hidden.push("topic");
  if (groupBy === "difficulty") hidden.push("difficulty");
  if (groupBy.startsWith(META_PREFIX)) hidden.push(groupBy.slice(META_PREFIX.length));
  if (filters.length === 1) hidden.push(filters[0] === "starred" ? "starred" : "status");
  return hidden;
}

/** The grid's columns for these rows: no `hidden` ones, and no Day / Topic / Difficulty column when no problem has a value for it. */
export function gridColumns(items: PathItem[], hidden: readonly string[] = [], tracked = true): Column[] {
  const hasData: Record<string, boolean> = {
    day: items.some((item) => typeof item.metadata?.day === "number"),
    topic: items.some((item) => item.category),
    difficulty: items.some((item) => item.difficulty),
  };
  // progress kept in the browser has no stars, revision schedule or "revisit" status
  const untracked = tracked ? [] : ["starred", "revision"];
  return GRID_COLUMNS.filter((col) => !hidden.includes(col.key) && !untracked.includes(col.key) && hasData[col.key] !== false).map((col) =>
    !tracked && col.key === "status" ? { ...col, options: [CHECK_LABEL.todo, CHECK_LABEL.done] } : col,
  );
}

/** Slot name of the note editor shown under a problem's row. */
export const noteSlot = (topicTag: string) => `note-${topicTag}`;

const LAST_OPENED_COLOR = "b-yellow";

/** `topicTag` is not a column — it keys the progress update fired by a cell edit. */
export interface GridRow extends Row {
  topicTag: string;
  /** The checkbox's state before a click (the table cycles its own copy of `status`). */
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

/** `today` dates the revision cells. `lastOpenedId` is the problem the visitor left from: its row gets a background so it is easy to spot on return. */
/** `buddyAvatars` lists the study buddies to draw at the right edge of a problem's title cell (by topic tag): filled = finished it. Empty when none or when buddies are hidden. */
export function toGridRows(
  items: PathItem[],
  intervals: number[],
  lastOpenedId: string | null = null,
  today: Date | null = null,
  buddyAvatars: (topicTag: string) => Avatar[] = () => [],
  /** Topic tags whose note editor is open under the row. */
  openNotes: ReadonlySet<string> = new Set(),
): GridRow[] {
  return items.map((item) => {
    // `today` is null until the browser knows the visitor's day; the revision cell stays empty until then.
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
