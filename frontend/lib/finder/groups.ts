import { Bug, CircleDot, GraduationCap, Layers, ListChecks, PlayCircle, type LucideIcon } from "lucide-react";
import type { FinderEntry, FinderGroup, FinderObjectKind } from "@/lib/finder/scope-actions";
import type { NavGroup } from "@/lib/nav";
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

export const ALL_LABEL = "All";
export const PAGES_LABEL = "Pages";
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

const inTitle = (row: Row, q: string) => row.label.toLowerCase().includes(q);
const matches = (row: Row, q: string) => inTitle(row, q) || (row.description?.toLowerCase().includes(q) ?? false);
// Title matches first, so "sql" opens SQL Mastery before a course that only mentions SQL in its description.
const search = (rows: Row[], q: string) =>
  rows.filter((r) => matches(r, q)).sort((a, b) => Number(inTitle(b, q)) - Number(inTitle(a, q)));

/** The levels Ctrl K steps through: everything, what the page's objects add (courses, paths, this path), then the pages. */
export const finderLevels = (scope: FinderGroup[]): string[] =>
  scope.length > 0 ? [ALL_LABEL, ...scope.map((g) => g.label), PAGES_LABEL] : [];

/**
 * What the › after a breadcrumb step offers: the menu pages directly under `parent` (/paths -> /paths/roadmaps) plus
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
}

/**
 * The finder's list. Inside an object: its entries. Otherwise, at "All": the object you are on, then the pages (menu
 * sections, or every page once typing); other objects (your courses and paths) join once there is a query. Picking a
 * level shows only that level.
 */
export function buildGroups({ sections, allItems, onPath, scope, inside, query, level }: BuildArgs): RowGroup[] {
  const q = query.trim().toLowerCase();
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
  const pages: RowGroup[] =
    active === ALL_LABEL || active === PAGES_LABEL
      ? q
        ? [{ label: RESULTS_LABEL, level: PAGES_LABEL, rows: allItems.map(navRow) }]
        : sections.map((g) => ({ label: g.label, level: PAGES_LABEL, rows: g.items.map(navRow) }))
      : [];

  return [...scoped, ...pages].map((g) => ({ ...g, rows: filter(g.rows) })).filter(nonEmpty);
}
