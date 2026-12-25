import { Bug, CircleDot, GraduationCap, Layers, ListChecks, PlayCircle, type LucideIcon } from "lucide-react";
import type { FinderEntry, FinderGroup, FinderObjectKind } from "@/lib/finder/scope-actions";
import type { NavGroup } from "@/lib/nav";
import { fuzzyScore } from "@/lib/finder/fuzzy";
import { NO_VISITS, type VisitLists } from "@/lib/finder/visits";
import ROUTES from "@/lib/routes";

type NavItem = NavGroup["items"][number];

export interface Row {
  label: string;
  alias?: string;
  description?: string;
  href: string;
  icon: LucideIcon;
  current: boolean;
  object?: { kind: FinderObjectKind; slug: string };
}

export interface RowGroup {
  label?: string;
  level: string;
  rows: Row[];
}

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

const TITLE_WEIGHT = 2;
const rowScore = (row: Row, q: string) =>
  Math.max(
    fuzzyScore(q, row.label) * TITLE_WEIGHT,
    row.alias ? fuzzyScore(q, row.alias) * TITLE_WEIGHT : 0,
    row.description ? fuzzyScore(q, row.description) : 0,
  );
const search = (rows: Row[], q: string) =>
  rows
    .map((row) => ({ row, score: rowScore(row, q) }))
    .filter((r, i, all) => r.score > 0 && all.findIndex((o) => o.row.href === r.row.href) === i)
    .sort((a, b) => b.score - a.score)
    .map((r) => r.row);

export const mergeScope = (scope: FinderGroup[], extra: FinderGroup): FinderGroup[] => {
  if (extra.entries.length === 0) return scope;
  const at = scope.findIndex((g) => g.label === extra.label);
  if (at < 0) return [...scope, extra];
  const have = new Set(scope[at].entries.map((e) => e.href));
  const added = extra.entries.filter((e) => !have.has(e.href));
  return scope.map((g, i) => (i === at ? { ...g, entries: [...g.entries, ...added] } : g));
};

export const finderLevels = (scope: FinderGroup[]): string[] =>
  scope.length > 0 ? [ALL_LABEL, ...scope.map((g) => g.label), PAGES_LABEL] : [];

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
  text?: (english: string) => string;
}

const RECENT_LABEL = "Recent";
const FREQUENT_LABEL = "Most visited";
const VISIT_ROWS = 3;
const ALL_LEVEL_SCOPE_ROWS = 5;

export function buildGroups({ sections, allItems, onPath, scope, inside, query, level, visits = NO_VISITS, text = (english) => english }: BuildArgs): RowGroup[] {
  const q = query.trim();
  const filter = (rows: Row[]) => (q ? search(rows, q) : rows);
  const navRow = (i: NavItem): Row => ({
    label: text(i.label),
    alias: i.label,
    description: i.description && text(i.description),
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
  const parents = sections.flatMap((g) => g.items.map((i) => `${i.href}/`));
  const topLevel = (i: NavItem) => !parents.some((p) => i.href.startsWith(p));
  const pages: RowGroup[] =
    active === ALL_LABEL || active === PAGES_LABEL
      ? q
        ? [{ label: RESULTS_LABEL, level: PAGES_LABEL, rows: allItems.map(navRow) }]
        : sections.map((g) => ({ label: g.label, level: PAGES_LABEL, rows: g.items.filter(topLevel).map(navRow) }))
      : [];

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
    const here = new Set(allItems.filter(onPath).map((i) => i.href));
    const recent = pick(visits.recent, here);
    const shown = new Set([...here, ...recent.map((r) => r.href)]);
    visited.push(
      { label: RECENT_LABEL, level: ALL_LABEL, rows: recent },
      { label: FREQUENT_LABEL, level: ALL_LABEL, rows: pick(visits.frequent, shown) },
    );
  }

  const inHistory = new Set(visited.flatMap((v) => v.rows.map((r) => r.href)));
  const browsePages = q || active !== ALL_LABEL || inHistory.size === 0;
  const unlisted = browsePages ? pages.map((p) => ({ ...p, rows: p.rows.filter((r) => !inHistory.has(r.href)) })) : [];

  const capScoped = active === ALL_LABEL ? ALL_LEVEL_SCOPE_ROWS : Infinity;
  const matched = (g: RowGroup, max = Infinity): RowGroup => ({ ...g, rows: filter(g.rows).slice(0, max) });
  return [...visited.map((g) => matched(g)), ...scoped.map((g) => matched(g, capScoped)), ...unlisted.map((g) => matched(g))].filter(nonEmpty);
}
