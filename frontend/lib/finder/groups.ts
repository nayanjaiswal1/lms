import { Bug, CircleDot, GraduationCap, Layers, ListChecks, PlayCircle, type LucideIcon } from "lucide-react";
import type { FinderEntry, FinderGroup, FinderObjectKind } from "@/lib/finder/scope-actions";
import type { NavGroup } from "@/lib/nav";
import { fuzzyScore } from "@/lib/finder/fuzzy";
import { NO_VISITS, type VisitLists } from "@/lib/finder/visits";
import ROUTES from "@/lib/routes";

type NavItem = NavGroup["items"][number];

export interface Row {
  label: string;
  description?: string;
  href: string;
  icon: LucideIcon;
  current: boolean;
  /** A course or path: Tab opens what is inside it. */
  object?: { kind: FinderObjectKind; slug: string };
}

export interface RowGroup {
  label?: string;
  /** Which finder level the group belongs to: a scope group's label, or PAGES_LABEL. */
  level: string;
  rows: Row[];
}

/** The object Tab stepped into; `entries` is null while they load. */
export interface Inside {
  kind: FinderObjectKind;
  slug: string;
  label: string;
  entries: FinderEntry[] | null;
}

const ALL_LABEL = "All";
const PAGES_LABEL = "Pages";
const RESULTS_LABEL = "Results";
const ENTRY_ICON: Record<FinderEntry["kind"], LucideIcon> = {
  course: GraduationCap,
  path: ListChecks,
  item: CircleDot,
  module: PlayCircle,
  labs: Bug,
  "labs-stack": Layers,
  lab: Bug,
};

// Pages whose Tab opens a list of their own (Labs > a stack > its labs).
const PAGE_OBJECTS: Record<string, NonNullable<Row["object"]>> = {
  [ROUTES.LABS_CATALOG]: { kind: "labs", slug: "all" },
};

const entryRow = (e: FinderEntry): Row => ({
  label: e.label,
  description: e.description,
  href: e.href,
  icon: ENTRY_ICON[e.kind],
  current: !!e.current,
  object: e.object,
});

// Title matches count double, so "sql" opens SQL Mastery before a course that only mentions SQL in its description.
// Typos and skipped letters still match (see fuzzy.ts); best matches come first.
const TITLE_WEIGHT = 2;
const rowScore = (row: Row, q: string) =>
  Math.max(fuzzyScore(q, row.label) * TITLE_WEIGHT, row.description ? fuzzyScore(q, row.description) : 0);
const search = (rows: Row[], q: string) =>
  rows
    .map((row) => ({ row, score: rowScore(row, q) }))
    .filter((r) => r.score > 0)
    .sort((a, b) => b.score - a.score)
    .map((r) => r.row);

/** The levels Ctrl K steps through: everything, what the page's objects add (courses, paths, this path), then the pages. */
export const finderLevels = (scope: FinderGroup[]): string[] =>
  scope.length > 0 ? [ALL_LABEL, ...scope.map((g) => g.label), PAGES_LABEL] : [];

/**
 * What the › after a breadcrumb step offers: the menu pages directly under `parent` (/paths -> /paths/new) plus
 * the courses, paths, modules and path items whose parent it is (/paths -> your paths).
 */
export const siblingsOf = (parent: string, items: NavItem[], scope: FinderGroup[]): Pick<NavItem, "label" | "description" | "href" | "icon">[] => {
  const pages = items.filter((i) => i.href.startsWith(`${parent}/`) && !i.href.slice(parent.length + 1).includes("/"));
  const objects = scope.flatMap((g) => g.entries).filter((e) => e.parent === parent);
  const rows = [...pages, ...objects.map((e) => ({ label: e.label, description: e.description, href: e.href, icon: ENTRY_ICON[e.kind] }))];
  return rows.filter((r, i) => rows.findIndex((o) => o.href === r.href) === i);
};

interface BuildArgs {
  sections: NavGroup[];
  allItems: NavItem[];
  onPath: (item: NavItem) => boolean;
  scope: FinderGroup[];
  inside: Inside | null;
  query: string;
  level: number;
  visits?: VisitLists;
}

const RECENT_LABEL = "Recent";
const FREQUENT_LABEL = "Most visited";
const VISIT_ROWS = 3;
// At the All level an object (a path with hundreds of problems) shows only its first rows, so the pages below stay in view; its own level lists them all.
const ALL_LEVEL_SCOPE_ROWS = 5;

/**
 * The finder's list. Inside an object: its entries. Otherwise, at "All": the object you are on, then the pages (menu
 * sections, or every page once typing); other objects (your courses and paths) join once there is a query. Picking a
 * level shows only that level.
 */
export function buildGroups({ sections, allItems, onPath, scope, inside, query, level, visits = NO_VISITS }: BuildArgs): RowGroup[] {
  const q = query.trim();
  const filter = (rows: Row[]) => (q ? search(rows, q) : rows);
  const navRow = (i: NavItem): Row => ({
    label: i.label,
    description: i.description,
    href: i.href,
    icon: i.icon,
    current: onPath(i),
    object: PAGE_OBJECTS[i.href],
  });
  const nonEmpty = (g: RowGroup) => g.rows.length > 0;

  if (inside) {
    return [{ label: inside.label, level: ALL_LABEL, rows: filter((inside.entries ?? []).map(entryRow)) }].filter(nonEmpty);
  }

  const active = finderLevels(scope)[level] ?? ALL_LABEL;
  const scoped: RowGroup[] = scope
    .filter((g) => (active === ALL_LABEL ? q || g.browse : g.label === active))
    .map((g) => ({ label: g.label, level: g.label, rows: g.entries.map(entryRow) }));
  // The menu leaves out a page that sits under another listed page (/learning/subjects under /learning); typing finds it.
  const parents = sections.flatMap((g) => g.items.map((i) => `${i.href}/`));
  const topLevel = (i: NavItem) => !parents.some((p) => i.href.startsWith(p));
  const pages: RowGroup[] =
    active === ALL_LABEL || active === PAGES_LABEL
      ? q
        ? [{ label: RESULTS_LABEL, level: PAGES_LABEL, rows: allItems.map(navRow) }]
        : sections.map((g) => ({ label: g.label, level: PAGES_LABEL, rows: g.items.filter(topLevel).map(navRow) }))
      : [];

  // Your own history, only while the box is empty: the pages you opened last, then the ones you open most.
  const visited: RowGroup[] = [];
  if (!q && active === ALL_LABEL) {
    const byHref = new Map(allItems.map((i) => [i.href, i]));
    const pick = (hrefs: string[], skip: Set<string>): Row[] =>
      hrefs
        .filter((h) => byHref.has(h) && !skip.has(h))
        .slice(0, VISIT_ROWS)
        .map((h) => byHref.get(h))
        .filter((i): i is NavItem => !!i)
        .map(navRow);
    // The page you are on is not a place to go back to.
    const here = new Set(allItems.filter(onPath).map((i) => i.href));
    const recent = pick(visits.recent, here);
    const shown = new Set([...here, ...recent.map((r) => r.href)]);
    visited.push(
      { label: RECENT_LABEL, level: ALL_LABEL, rows: recent },
      { label: FREQUENT_LABEL, level: ALL_LABEL, rows: pick(visits.frequent, shown) },
    );
  }

  // A page listed in your history is not repeated in its menu section below.
  const inHistory = new Set(visited.flatMap((v) => v.rows.map((r) => r.href)));
  const unlisted = pages.map((p) => ({ ...p, rows: p.rows.filter((r) => !inHistory.has(r.href)) }));

  const capScoped = active === ALL_LABEL ? ALL_LEVEL_SCOPE_ROWS : Infinity;
  const matched = (g: RowGroup, max = Infinity): RowGroup => ({ ...g, rows: filter(g.rows).slice(0, max) });
  return [...visited.map((g) => matched(g)), ...scoped.map((g) => matched(g, capScoped)), ...unlisted.map((g) => matched(g))].filter(nonEmpty);
}
