import { DIFFICULTY_OPTIONS } from "@/lib/constants";
import type { Column, Row } from "@/vendor/notion-table/notion-table";
import type { ProgressStatus, SheetItem } from "@/lib/server/sheets";
import type { GroupBy } from "@/lib/sheets/group-items";
import { formatRevisionDate, relativeDue, revisionState, type RevisionPhase } from "@/lib/sheets/revision";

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
  { key: "title", label: "Problem", readonly: true, href: "url" },
  { key: "difficulty", label: "Difficulty", width: 110, readonly: true },
];

/**
 * Columns that a grouping or a single status filter already states for every visible row:
 * grouping by topic/difficulty makes that column constant per group, and one `done` / `revisit`
 * / `starred` filter makes Status / Star constant. Showing them again is noise.
 */
export function redundantColumns(groupBy: GroupBy, filters: readonly string[]): string[] {
  const hidden: string[] = [];
  if (groupBy === "topic") hidden.push("topic");
  if (groupBy === "difficulty") hidden.push("difficulty");
  if (filters.length === 1) hidden.push(filters[0] === "starred" ? "starred" : "status");
  return hidden;
}

export const REVISED_LABEL = "Revised";
const NOT_REVISED_LABEL = "Not revised";
export const NO_REVISION_LABEL = "No revision needed";
const REVISION_ON_LABEL = "Revision on";

/** Row key of the checkbox for revision step `index` (0-based): `rev1`, `rev2`, ... */
const stepKey = (index: number) => `rev${index + 1}`;
const STEP_KEY = /^rev(\d+)$/;

/** The 1-based revision number a grid column key stands for, or null when it is not a revision checkbox. */
export function revisionNumber(key: string): number | null {
  const match = STEP_KEY.exec(key);
  return match ? Number(match[1]) : null;
}

/** A "no revision needed" checkbox, one checkbox per revision step (check = revised today, uncheck = undo the latest) and the next due date. */
function revisionColumns(intervals: number[]): Column[] {
  return [
    {
      key: "skip",
      label: "Skip",
      type: "tristate",
      options: [REVISION_ON_LABEL, NO_REVISION_LABEL],
      tipKey: "skipTip",
      disabledKey: "skipOff",
      width: 52,
      align: "center",
    },
    ...intervals.map(
      (_, i): Column => ({
        key: stepKey(i),
        label: `R${i + 1}`,
        type: "tristate",
        options: [NOT_REVISED_LABEL, REVISED_LABEL],
        tipKey: `${stepKey(i)}Tip`,
        disabledKey: `${stepKey(i)}Off`,
        width: 44,
        align: "center",
      }),
    ),
    { key: "next", label: "Next", toneKey: "nextTone", readonly: true, width: 110 },
  ];
}

/** The grid's columns for these rows: no `hidden` ones, no Day column unless some problem is scheduled by day, then the revision columns. */
export function gridColumns(items: SheetItem[], hidden: readonly string[] = [], intervals: number[] = []): Column[] {
  const hasDay = items.some((item) => typeof item.metadata?.day === "number");
  return [
    ...GRID_COLUMNS.filter((col) => !hidden.includes(col.key) && (hasDay || col.key !== "day")),
    ...revisionColumns(intervals),
  ];
}

/** `topicTag` is not a column — it keys the progress update fired by a cell edit. */
export interface GridRow extends Row {
  topicTag: string;
}

const NEXT_TONE: Record<RevisionPhase, string> = {
  unsolved: "",
  skipped: "muted",
  upcoming: "",
  due: "due",
  overdue: "overdue",
  complete: "ok",
};

export function toGridRows(items: SheetItem[], intervals: number[]): GridRow[] {
  return items.map((item) => {
    const revision = revisionState(item, intervals);
    const solved = revision.phase !== "unsolved";
    const row: GridRow = {
      status: STATUS_LABEL[item.status],
      starred: item.is_starred ? STARRED_LABEL : UNSTARRED_LABEL,
      day: item.metadata?.day ?? "",
      topic: item.category ?? "",
      title: item.title,
      difficulty: item.difficulty ? DIFFICULTY_LABEL[item.difficulty] : "",
      next:
        revision.phase === "complete"
          ? "Done"
          : revision.phase === "skipped"
            ? "Not needed"
            : revision.daysUntil === null
              ? ""
              : relativeDue(revision.daysUntil),
      nextTone: NEXT_TONE[revision.phase],
      url: item.external_url ?? "",
      topicTag: item.topic_tag,
      skip: item.no_revision ? NO_REVISION_LABEL : REVISION_ON_LABEL,
      skipOff: !solved,
      skipTip: !solved
        ? "Mark the problem solved first"
        : item.no_revision
          ? "No revision needed · uncheck to resume revising"
          : "Check if this problem needs no revision",
    };
    intervals.forEach((days, i) => {
      const key = stepKey(i);
      const step = revision.steps[i];
      row[key] = i < revision.done ? REVISED_LABEL : NOT_REVISED_LABEL;
      // Only the next revision (check) and the latest one done (uncheck) can be clicked, so the order always holds.
      row[`${key}Off`] = !solved || item.no_revision || (i !== revision.done && i !== revision.done - 1);
      row[`${key}Tip`] = !solved
        ? "Mark the problem solved first"
        : item.no_revision
          ? "Revision is switched off for this problem"
          : step?.state === "done"
          ? `Revision ${i + 1} done ${formatRevisionDate(step.date)}${i === revision.done - 1 ? " · uncheck to undo" : ""}`
          : step?.state === "next"
            ? `Revision ${i + 1} due ${formatRevisionDate(step.date)} · check to mark it revised today`
            : `Revision ${i + 1} · ${days}d after ${i === 0 ? "solving" : `revision ${i}`}`;
    });
    return row;
  });
}
