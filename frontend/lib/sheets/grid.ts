import { DIFFICULTY_OPTIONS } from "@/lib/constants";
import type { Column, Row } from "@/vendor/notion-table/notion-table";
import type { ProgressStatus, SheetItem } from "@/lib/server/sheets";

export const STATUS_LABEL: Record<ProgressStatus, string> = {
  todo: "To do",
  done: "Done",
  revisit: "Revisit",
};

export const STATUS_BY_LABEL: Record<string, ProgressStatus> = Object.fromEntries(
  Object.entries(STATUS_LABEL).map(([status, label]) => [label, status as ProgressStatus]),
);

export const STARRED_LABEL = "★ Starred";
const UNSTARRED_LABEL = "Not starred";

const DIFFICULTY_LABEL: Record<string, string> = Object.fromEntries(
  DIFFICULTY_OPTIONS.map((o) => [o.value, o.label]),
);

export const GRID_COLUMNS: Column[] = [
  // Checkbox order = cycle order: unchecked → checked → mixed, same as the list view (todo → done → revisit).
  { key: "status", label: "Status", type: "tristate", options: [STATUS_LABEL.todo, STATUS_LABEL.done, STATUS_LABEL.revisit], width: 72, align: "center" },
  { key: "starred", label: "Star", type: "tristate", icon: "star", options: [UNSTARRED_LABEL, STARRED_LABEL], width: 56, align: "center" },
  { key: "day", label: "Day", type: "number", width: 70, readonly: true },
  { key: "topic", label: "Topic", width: 180, readonly: true },
  { key: "title", label: "Problem", readonly: true },
  { key: "difficulty", label: "Difficulty", width: 110, readonly: true },
  { key: "revision", label: "Revision", width: 120, readonly: true },
  { key: "url", label: "Link", type: "link", width: 80 },
];

/** The Day column only makes sense for a sheet that schedules problems by day; without any, drop it. */
export function gridColumns(items: SheetItem[]): Column[] {
  const hasDay = items.some((item) => typeof item.metadata?.day === "number");
  return hasDay ? GRID_COLUMNS : GRID_COLUMNS.filter((col) => col.key !== "day");
}

/** `topicTag` is not a column — it keys the progress update fired by a cell edit. */
export interface GridRow extends Row {
  topicTag: string;
}

export function toGridRows(items: SheetItem[]): GridRow[] {
  return items.map((item) => ({
    status: STATUS_LABEL[item.status],
    starred: item.is_starred ? STARRED_LABEL : UNSTARRED_LABEL,
    day: item.metadata?.day ?? "",
    topic: item.category ?? "",
    title: item.title,
    difficulty: item.difficulty ? DIFFICULTY_LABEL[item.difficulty] : "",
    revision: item.revision_at ? new Date(item.revision_at).toLocaleDateString() : "",
    url: item.external_url ?? "",
    topicTag: item.topic_tag,
  }));
}
