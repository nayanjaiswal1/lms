"use client";

import { useIsEntitled } from "@/lib/feature-context";
import { FEATURES } from "@/lib/features";
import { useEffect, useMemo, useRef, useState, type ReactNode } from "react";
import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { List, Map as MapIcon, NotebookText, ChartNoAxesColumn, PanelLeftClose, PanelLeftOpen, PanelRightClose, Pencil, Plus, Table2, X } from "lucide-react";
import { parseAsString, parseAsStringLiteral, useQueryState } from "nuqs";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { GroupExpandProvider } from "@/components/paths/group-expand-context";
import { GroupExpandToggle } from "@/components/paths/group-expand-toggle";
import { GuestContext } from "@/components/paths/guest-context";
import { GuestNotices } from "@/components/paths/guest-notices";
import { NotesPanelProvider, useNotesPanel } from "@/components/paths/notes-panel-context";
import { PathControls, STATUS_VALUES, type StatusChoice } from "@/components/paths/path-controls";
import { PathInsightsView } from "@/components/paths/path-insights-view";
import { PathNotesView } from "@/components/paths/path-notes-view";
import { PathSidebar } from "@/components/paths/path-sidebar";
import { PathGridView } from "@/components/paths/path-grid-view";
import { PathSplitView } from "@/components/paths/path-split-view";
import { PathTable } from "@/components/paths/path-table";
import { GuestProgressProvider, ProgressSyncProvider, useOptimisticItems } from "@/components/paths/progress-sync-context";
import { ProgressMeter } from "@/components/paths/progress-meter";
import { ReplanBanner } from "@/components/paths/replan-banner";
import { RevisionScheduleProvider } from "@/components/paths/revision-schedule-context";
import { RevisionSettings } from "@/components/paths/revision-settings";
import { StartDateControl } from "@/components/paths/start-date-control";
import { TodayStrip } from "@/components/paths/today-strip";
import { RoadmapGraph } from "@/components/paths/roadmap-graph";
import { Segmented, type SegmentedOption } from "@/components/shared/segmented";
import { GuestStore } from "@/lib/paths/guest-progress";
import { isGenerated } from "@/lib/paths/generated";
import { DAY_GROUP, groupItems, groupOptions, hasDay, phaseGroups, type GroupBy } from "@/lib/paths/group-items";
import { pathRowId, revealRow } from "@/lib/paths/row-id";
import { pathPreferencesSaver } from "@/lib/paths/preferences-saver";
import { parseSolvedRange, solvedInRange } from "@/lib/paths/solved-filter";
import { buildRoadmapTree } from "@/lib/paths/roadmap-tree";
import type { PathMistake } from "@/lib/server/mistakes";
import type { LearningPath, PathItem, PathPreferences } from "@/lib/server/paths";

const VIEW_OPTIONS = {
  list: { value: "list", label: "List view", icon: List },
  table: { value: "table", label: "Table view", icon: Table2 },
  map: { value: "map", label: "Map view", icon: MapIcon },
  notes: { value: "notes", label: "Notes view", icon: NotebookText },
  insights: { value: "insights", label: "Insights", icon: ChartNoAxesColumn },
} as const satisfies Record<string, SegmentedOption<string>>;
type PathViewMode = keyof typeof VIEW_OPTIONS;
const PATH_VIEW_MODES = ["list", "table", "map", "notes", "insights"] as const;
const LIST_VIEWS = ["list", "table"] as const;
const GENERATED_VIEWS = ["list", "table", "map"] as const;

interface PathDetailBodyProps {
  path: LearningPath;
  items: PathItem[];
  /** The caller's revision schedule for this path ([] when not tracked). */
  intervals: number[];
  /** The path is on the caller's account: stars, revision, notes and saving work. Otherwise progress stays in the browser. */
  tracked: boolean;
  isOwner: boolean;
  /** The layout and grouping saved on the account; null when there is none (signed out or not tracked). */
  saved: PathPreferences | null;
  /** Community median progress in percent, when the stats are public. */
  medianProgress: number | null;
  /** The path's title block; the actions and the progress sit at its right. */
  header: ReactNode;
  /** The owner's path actions (a three-dot menu), top right. */
  menu: ReactNode;
  /** What to do about a path you do not track, shown under the header. */
  notice: ReactNode;
  /** The study-buddy panel (owners and subscribers only); null for everyone else. */
  buddy: ReactNode;
  /** Today's study log text. */
  dailyLog: string;
  /** The mistakes logged on this path's problems. */
  mistakes: PathMistake[];
}

/** Everything below a path's title, the same for every path, signed in or out. */
export function PathDetailBody(props: PathDetailBodyProps) {
  const { path, items, intervals, tracked } = props;
  const ordered = useMemo(() => phaseGroups(items), [items]);
  return (
    <RevisionScheduleProvider intervals={intervals} pathId={path.id}>
      <ProgressScope items={ordered} slug={path.slug} tracked={tracked}>
        {(base) => (
          <GroupExpandProvider>
            <NotesPanelProvider>
              <Content {...props} items={base} />
            </NotesPanelProvider>
          </GroupExpandProvider>
        )}
      </ProgressScope>
    </RevisionScheduleProvider>
  );
}

// Tracked: progress saves to the account. Otherwise it is kept in this browser, ticks laid over the items.
function ProgressScope({ tracked, items, slug, children }: { tracked: boolean; items: PathItem[]; slug: string; children: (items: PathItem[]) => ReactNode }) {
  const refs = useMemo(() => items.map((i) => i.topic_tag), [items]);
  const store = useMemo(() => new GuestStore("path", slug, refs), [slug, refs]);
  const positions = useMemo(() => new Map(refs.map((ref, i) => [ref, i + 1])), [refs]);
  if (tracked) return <ProgressSyncProvider>{children(items)}</ProgressSyncProvider>;
  return (
    <GuestContext.Provider value={{ store, positions }}>
      <GuestProgressProvider items={items}>{children}</GuestProgressProvider>
    </GuestContext.Provider>
  );
}

function Content({ path, items, tracked, isOwner, saved, medianProgress, header, menu, notice, buddy, dailyLog, mistakes }: PathDetailBodyProps) {
  const generated = isGenerated(path);
  const listOn = useIsEntitled(FEATURES.PATH_LIST_VIEW);
  const search = useSearchParams();
  // URL -> saved on the account -> default
  const [view, setView] = useQueryState("view", parseAsStringLiteral(PATH_VIEW_MODES).withDefault(saved?.view ?? "list"));
  // a path with planned days opens grouped by day unless the URL or the account says otherwise
  const planned = useMemo(() => items.some(hasDay), [items]);
  const [groupParam] = useQueryState("group", parseAsString.withDefault(saved?.group_by ?? (planned ? DAY_GROUP : "topic")));
  const [status, setStatus] = useQueryState("status", parseAsStringLiteral(STATUS_VALUES).withDefault("all"));
  const [solvedParam, setSolved] = useQueryState("solved", parseAsString);
  const solved = useMemo(() => parseSolvedRange(solvedParam), [solvedParam]);
  const [edit] = useQueryState("edit");
  const [adding] = useQueryState("item");
  const [panelOpen, setPanelOpen] = useState(true);
  const notes = useNotesPanel();
  const canEdit = tracked && isOwner;
  const editing = canEdit && edit === "1";
  // the list view is behind a feature flag (off by default); editing items only exists there, so it opens it
  // Notes (only the problems that have one) needs an account to hold them
  const views: readonly PathViewMode[] = [...(generated ? GENERATED_VIEWS : LIST_VIEWS), ...(tracked ? (["notes"] as const) : [])].filter(
    (v) => v !== "list" || listOn || editing,
  );
  // Insights is opened from the path settings menu, not the view switcher
  const shownView = view === "insights" && tracked ? "insights" : views.includes(view) ? view : views[0];

  const live = useOptimisticItems(items);
  const done = live.filter((i) => i.status === "done").length;
  // filter on what the click just did, but hand the rows the base items (they apply the queued changes themselves)
  const visible = useMemo(
    () =>
      items.filter(
        (_, i) =>
          matches(live[i], tracked ? status : status === "revisit" || status === "starred" ? "all" : status) && (!solved || (live[i] !== undefined && solvedInRange(live[i], solved))),
      ),
    [items, live, status, tracked, solved],
  );

  const href = (changes: Record<string, string | null>) => {
    const qs = new URLSearchParams(search.toString());
    for (const [k, v] of Object.entries(changes)) {
      if (v === null) qs.delete(k);
      else qs.set(k, v);
    }
    const query = qs.toString();
    return query ? `?${query}` : "?";
  };

  function pickView(next: PathViewMode) {
    void setView(next);
    if (tracked && next !== "map" && next !== "notes" && next !== "insights") pathPreferencesSaver.queue({ view: next }, { view: saved?.view ?? null });
  }
  function pickGroup(next: GroupBy) {
    if (tracked) pathPreferencesSaver.queue({ group_by: next }, { group_by: saved?.group_by ?? null });
  }

  const options = useMemo(() => groupOptions(items, generated ? "Phase" : "Topic"), [items, generated]);
  // a saved or linked grouping this path's data no longer supports falls back to topic
  const groupBy = options.some((o) => o.value === groupParam) ? groupParam : planned ? DAY_GROUP : "topic";
  const filters = status === "all" ? [] : [status];
  // the Categories box sits left of the content (lg+) when the path is grouped; the map has no groups to jump to
  const groups = useMemo(() => (groupBy === "none" ? [] : groupItems(visible, groupBy, path.group_meta)), [visible, groupBy, path.group_meta]);
  // the notes view needs the width: the Categories box steps aside while it is open
  const notesShown = notes.open && shownView === "list";
  // the map and the notes-only view are flat: no categories to jump to
  const flat = shownView === "map" || shownView === "notes" || shownView === "insights";
  const sideBox = panelOpen && !notesShown && !flat && groups.length > 0;
  // Opening the path (no #row link) scrolls to the first problem not yet done, in the order shown.
  const firstOpen = useRef<string | null>(null);
  const firstOpenId = (groupBy === "none" ? visible : groups.flatMap((g) => g.items)).find((i) => live.find((l) => l.id === i.id)?.status !== "done")?.id ?? null;
  useEffect(() => {
    firstOpen.current = firstOpenId;
  });
  useEffect(() => {
    // ponytail: tracked only (a guest's ticks load after mount); one scan per open, find() per item is O(n²) at path sizes
    if (!tracked || window.location.hash || !firstOpen.current) return;
    revealRow(pathRowId(firstOpen.current));
  }, [tracked]);
  const phases = useMemo(() => buildRoadmapTree(visible, path.group_meta), [visible, path.group_meta]);

  // nuqs setters, not a Link: the date picker and status menu write through nuqs, which a plain navigation does not reset
  const clearFilter = (
    <Button size="sm" variant="outline" onClick={() => { void setStatus(null, { history: "replace", scroll: false }); void setSolved(null, { history: "replace", scroll: false }); }}>
      Clear filter
    </Button>
  );
  const controls = (
    <>
      <PathControls grouped={!flat} groupBy={groupBy} groupOptions={options} solved={solved} status={status} tracked={tracked} onGroupPick={pickGroup} />
      {groupBy !== "none" && !flat && <GroupExpandToggle />}
    </>
  );

  // the insights view is about the whole path: the status filter and grouping don't apply to it
  const content =
    shownView === "insights" ? (
      <PathInsightsView items={live} />
    ) : visible.length === 0 && items.length > 0 ? (
      <div className="flex flex-col items-center gap-3 py-6 text-center text-sm text-muted-foreground">
        <p>Nothing matches this filter.</p>
        {clearFilter}
      </div>
    ) : shownView === "map" ? (
      <RoadmapGraph phases={phases} />
    ) : shownView === "notes" ? (
      <PathNotesView clearFilter={status !== "all" || solved ? clearFilter : null} items={visible} mistakes={mistakes} />
    ) : shownView === "table" ? (
      <PathGridView filters={filters} groupBy={groupBy} groupMeta={path.group_meta} items={visible} />
    ) : tracked ? (
      <PathSplitView
        cancelAddItemHref={href({ item: null })}
        groupBy={groupBy}
        groupMeta={path.group_meta}
        isAdding={adding === "new"}
        isEditMode={editing}
        isOwner={canEdit}
        items={visible}
        pathId={path.id}
      />
    ) : (
      <PathTable
        cancelAddItemHref=""
        groupBy={groupBy}
        groupMeta={path.group_meta}
        isAdding={false}
        isEditMode={false}
        isOwner={false}
        items={visible}
        pathId={path.id}
      />
    );

  return (
    <div className="flex flex-col gap-5">
      <div className="flex flex-wrap items-start justify-between gap-x-6 gap-y-4">
        <div className="flex min-w-0 flex-1 basis-80 flex-col gap-2">
          {header}
          {notice}
        </div>
        <div className="flex flex-1 flex-wrap items-center justify-end gap-3 sm:flex-none">
          <ProgressMeter done={done} medianProgress={tracked ? null : medianProgress} total={items.length} />
          <div className="flex items-center gap-1">
            {tracked && canEdit && editing && adding !== "new" && (
              <Button asChild size="sm" variant="outline">
                <Link href={href({ item: "new" })}>
                  <Plus aria-hidden className="h-4 w-4" />
                  Add problem
                </Link>
              </Button>
            )}
            {tracked && canEdit && (
              <Button asChild size="sm" variant={editing ? "secondary" : "outline"}>
                <Link href={href({ edit: editing ? null : "1", item: null, ...(editing ? {} : { view: "list" }) })}>
                  <Pencil aria-hidden className="h-4 w-4" />
                  {editing ? "Done editing" : "Edit items"}
                </Link>
              </Button>
            )}
            {tracked && <RevisionSettings items={live} slug={path.slug} />}
            {buddy}
            {menu}
          </div>
        </div>
      </div>
      {tracked && path.is_behind && path.status === "active" && <ReplanBanner path={path} />}
      {!tracked && <GuestNotices />}
      {tracked && planned && <StartDateControl key={path.id} pathId={path.id} startedOn={path.started_on ?? null} remindTime={path.remind_time ?? null} />}
      {tracked && planned && <TodayStrip authoring={editing} currentDay={path.current_day ?? 1} initialLog={dailyLog} items={live} paused={Boolean(path.paused_since)} pathId={path.id} />}

      <div className="flex flex-wrap items-center gap-2">
        <div className="flex flex-wrap items-center gap-2">{shownView !== "insights" && controls}</div>
        <div className="ml-auto flex items-center gap-4">
          {notes.open && shownView === "list" && (
            <>
              <Button size="sm" type="button" variant={notes.editing ? "secondary" : "outline"} onClick={notes.toggleEditing}>
                <Pencil aria-hidden className="h-4 w-4" />
                {notes.editing ? "Done editing notes" : "Edit notes"}
              </Button>
              <Button size="sm" type="button" variant="ghost" onClick={notes.closePanel}>
                <PanelRightClose aria-hidden className="h-4 w-4" />
                Hide notes
              </Button>
            </>
          )}
          {!flat && !notesShown && groupBy !== "none" && (
            <Button
              aria-expanded={panelOpen}
              aria-label={panelOpen ? "Hide categories" : "Show categories"}
              className="hidden lg:inline-flex"
              size="sm"
              type="button"
              variant="ghost"
              onClick={() => setPanelOpen((open) => !open)}
            >
              {panelOpen ? <PanelLeftClose aria-hidden className="h-4 w-4" /> : <PanelLeftOpen aria-hidden className="h-4 w-4" />}
              {panelOpen ? "Hide categories" : "Show categories"}
            </Button>
          )}
          {shownView === "insights" ? (
            <Button size="sm" type="button" variant="outline" onClick={() => void setView(null)}>
              <X aria-hidden className="h-4 w-4" />
              Close insights
            </Button>
          ) : (
            views.length > 1 && <Segmented ariaLabel="View" options={views.map((v) => VIEW_OPTIONS[v])} value={shownView} onChange={pickView} />
          )}
        </div>
      </div>

      <div className={sideBox ? "lg:grid lg:grid-cols-[15rem_1fr] lg:items-start lg:gap-6" : undefined}>
        {sideBox ? (
          <div className="flex flex-col gap-4 lg:self-stretch">
            <PathSidebar groups={groups} title={options.find((o) => o.value === groupBy)?.label ?? "Contents"} />
          </div>
        ) : null}
        <div className="min-w-0">{content}</div>
      </div>
    </div>
  );
}

function matches(item: PathItem | undefined, status: StatusChoice): boolean {
  if (!item || status === "all") return true;
  if (status === "starred") return item.is_starred;
  return item.status === status;
}
