"use server";

import ROUTES from "@/lib/routes";
import { pathRowId } from "@/lib/paths/row-id";
import { apiGet, type ActionResult } from "@/lib/server/api";
import { getCourseDetailBySlug, getEnrollments } from "@/lib/server/courses";
import { displayTitle, humanizeSlug } from "@/lib/labs/catalog-params";
import type { LabCatalogEntry } from "@/lib/labs";
import { getPathItems, getUserPaths } from "@/lib/server/paths";

/** Something Tab can open: a course or path, the labs catalog, or one stack of it (labs > Django). */
export type FinderObjectKind = "course" | "path" | "labs" | "labs-stack";

export interface FinderEntry {
  label: string;
  description?: string;
  href: string;
  kind: FinderObjectKind | "item" | "module" | "lab";
  /** The object you are on. */
  current?: boolean;
  /** The breadcrumb step this sits under (/paths for a path), so that step's › can offer it as a switch. */
  parent?: string;
  /** Set on a course or path: Tab on its row opens what is inside it. */
  object?: { kind: FinderObjectKind; slug: string };
}

export interface FinderGroup {
  label: string;
  entries: FinderEntry[];
  /** Listed even while the box is empty (the object you are on); other groups only show once searched or picked. */
  browse?: boolean;
}

const PATH_PAGE = /^\/paths\/([^/]+)$/;
const COURSE_PAGE = /^\/courses\/([^/]+)/;
// Fixed /paths/<word> and /courses/<word> pages that are not an object.
const NOT_A_PATH = new Set(["discover", "join", "lists", "new", "roadmaps"]);
const NOT_A_COURSE = new Set(["browse", "new"]);
// Also the filter chips in the finder, so keep them short.
const COURSES_LABEL = "Courses";
const PATHS_LABEL = "Paths";
const THIS_PATH_LABEL = "This path";
const THIS_COURSE_LABEL = "This course";
const LOAD_ERROR = "Could not load the finder";

const pathItemEntries = async (slug: string): Promise<FinderEntry[]> => {
  const detail = await getPathItems(slug);
  return detail.items.map((i) => ({
    label: i.title,
    description: i.category ?? i.group_path?.join(" › "),
    href: `${ROUTES.learningPath(slug)}#${pathRowId(i.id)}`,
    kind: "item",
    parent: ROUTES.learningPath(slug),
  }));
};

const courseModuleEntries = async (slug: string): Promise<FinderEntry[]> => {
  const tree = await getCourseDetailBySlug(slug);
  return tree.sections.flatMap((s) =>
    s.modules.map((m) => ({
      label: m.title,
      description: s.title,
      href: ROUTES.courseLearnModule(slug, m.id),
      kind: "module" as const,
      parent: `${ROUTES.course(slug)}/learn`,
    })),
  );
};

/**
 * What the page finder offers beyond the app's pages: your courses and paths (each can be opened with Tab), and,
 * when you are on a course or a path, what is inside it. Each source fails on its own, so one outage keeps the rest.
 */
export async function getFinderScopeAction(pathname: string): Promise<ActionResult<FinderGroup[]>> {
  try {
    const pathSlug = PATH_PAGE.exec(pathname)?.[1];
    const courseSlug = COURSE_PAGE.exec(pathname)?.[1];
    const onPath = pathSlug && !NOT_A_PATH.has(pathSlug) ? decodeURIComponent(pathSlug) : undefined;
    const onCourse = courseSlug && !NOT_A_COURSE.has(courseSlug) ? decodeURIComponent(courseSlug) : undefined;

    const [enrollments, paths, pathItems, courseModules] = await Promise.all([
      getEnrollments().catch(() => []),
      getUserPaths().catch(() => []),
      onPath ? pathItemEntries(onPath).catch(() => []) : [],
      onCourse ? courseModuleEntries(onCourse).catch(() => []) : [],
    ]);

    const groups: FinderGroup[] = [
      { label: THIS_PATH_LABEL, entries: pathItems, browse: true },
      { label: THIS_COURSE_LABEL, entries: courseModules, browse: true },
      {
        label: COURSES_LABEL,
        entries: enrollments.map((e) => ({
          label: e.course.title,
          description: e.course.description ?? undefined,
          href: ROUTES.course(e.course.slug),
          kind: "course",
          parent: ROUTES.COURSES,
          current: e.course.slug === onCourse,
          object: { kind: "course", slug: e.course.slug },
        })),
      },
      {
        label: PATHS_LABEL,
        entries: paths.map((p) => ({
          label: p.name,
          description: p.description ?? undefined,
          href: ROUTES.learningPath(p.slug),
          kind: "path",
          parent: ROUTES.PATHS,
          current: p.slug === onPath,
          object: { kind: "path", slug: p.slug },
        })),
        browse: !!onPath,
      },
    ];
    return { ok: true, data: groups.filter((g) => g.entries.length > 0) };
  } catch (err) {
    return { ok: false, error: err instanceof Error ? err.message : LOAD_ERROR };
  }
}

const catalog = () => apiGet<LabCatalogEntry[]>("/api/labs/catalog");

const labStackEntries = async (): Promise<FinderEntry[]> => {
  const counts = new Map<string, number>();
  for (const l of await catalog()) counts.set(l.stack, (counts.get(l.stack) ?? 0) + 1);
  return [...counts.entries()].map(([stack, n]) => ({
    label: humanizeSlug(stack),
    description: `${n} ${n === 1 ? "lab" : "labs"}`,
    href: `${ROUTES.LABS_CATALOG}?stack=${encodeURIComponent(stack)}`,
    kind: "labs-stack" as const,
    object: { kind: "labs-stack" as const, slug: stack },
  }));
};

const labEntries = async (stack: string): Promise<FinderEntry[]> =>
  (await catalog())
    .filter((l) => l.stack === stack)
    .map((l) => ({
      label: displayTitle(l.title),
      description: `${humanizeSlug(l.category)} · ${humanizeSlug(l.difficulty)}`,
      href: ROUTES.lab(l.lab_id),
      kind: "lab" as const,
    }));

const OBJECT_ENTRIES: Record<FinderObjectKind, (slug: string) => Promise<FinderEntry[]>> = {
  path: pathItemEntries,
  course: courseModuleEntries,
  labs: labStackEntries,
  "labs-stack": labEntries,
};

/** What is inside one object, for the finder's Tab-to-open: path items, course modules, lab stacks, a stack's labs. */
export async function getFinderObjectAction(kind: FinderObjectKind, slug: string): Promise<ActionResult<FinderEntry[]>> {
  try {
    const entries = await OBJECT_ENTRIES[kind](slug);
    return { ok: true, data: entries };
  } catch (err) {
    return { ok: false, error: err instanceof Error ? err.message : LOAD_ERROR };
  }
}
