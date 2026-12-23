"use server";

import ROUTES from "@/lib/routes";
import { pathRowId } from "@/lib/paths/row-id";
import { apiGet, type ActionResult } from "@/lib/server/api";
import { getCourseDetailBySlug, getCourses, getEnrollments, type Course } from "@/lib/server/courses";
import { LIST_SEARCH_MAX } from "@/lib/constants";
import { displayTitle } from "@/lib/labs/catalog-params";
import { humanizeWords } from "@/lib/breadcrumb-labels";
import type { LabCatalogEntry } from "@/lib/labs";
import { getPathItems, getUserPaths } from "@/lib/server/paths";

export type FinderObjectKind = "course" | "path" | "labs" | "labs-stack";

export interface FinderEntry {
  label: string;
  description?: string;
  href: string;
  kind: FinderObjectKind | "item" | "module" | "lab";
  current?: boolean;
  parent?: string;
  object?: { kind: FinderObjectKind; slug: string };
}

export interface FinderGroup {
  label: string;
  entries: FinderEntry[];
  browse?: boolean;
}

const PATH_PAGE = /^\/paths\/([^/]+)$/;
const COURSE_PAGE = /^\/courses\/([^/]+)/;
const NOT_A_PATH = new Set(["discover", "join", "lists", "new", "roadmaps"]);
const NOT_A_COURSE = new Set(["browse", "new"]);
const COURSES_LABEL = "Courses";
const PATHS_LABEL = "Paths";
const THIS_PATH_LABEL = "This path";
const THIS_COURSE_LABEL = "This course";
const LOAD_ERROR = "Could not load the finder";
const CATALOG_SEARCH_LIMIT = 20;

const courseEntry = (course: Course, onCourse?: string): FinderEntry => ({
  label: course.title,
  description: course.description ?? undefined,
  href: ROUTES.course(course.slug),
  kind: "course",
  parent: ROUTES.COURSES,
  current: course.slug === onCourse,
  object: { kind: "course", slug: course.slug },
});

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
        entries: enrollments.map((e) => courseEntry(e.course, onCourse)),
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

export async function searchFinderCoursesAction(query: string): Promise<ActionResult<FinderGroup>> {
  const q = query.trim().slice(0, LIST_SEARCH_MAX);
  if (!q) return { ok: true, data: { label: COURSES_LABEL, entries: [] } };
  try {
    const courses = await getCourses(`?q=${encodeURIComponent(q)}&limit=${CATALOG_SEARCH_LIMIT}`);
    return { ok: true, data: { label: COURSES_LABEL, entries: courses.map((c) => courseEntry(c)) } };
  } catch (err) {
    return { ok: false, error: err instanceof Error ? err.message : LOAD_ERROR };
  }
}

const catalog = () => apiGet<LabCatalogEntry[]>("/api/labs/catalog");

const labStackEntries = async (): Promise<FinderEntry[]> => {
  const counts = new Map<string, number>();
  for (const l of await catalog()) counts.set(l.stack, (counts.get(l.stack) ?? 0) + 1);
  return [...counts.entries()].map(([stack, n]) => ({
    label: humanizeWords(stack),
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
      description: `${humanizeWords(l.category)} · ${humanizeWords(l.difficulty)}`,
      href: ROUTES.lab(l.lab_id),
      kind: "lab" as const,
    }));

const OBJECT_ENTRIES: Record<FinderObjectKind, (slug: string) => Promise<FinderEntry[]>> = {
  path: pathItemEntries,
  course: courseModuleEntries,
  labs: labStackEntries,
  "labs-stack": labEntries,
};

export async function getFinderObjectAction(kind: FinderObjectKind, slug: string): Promise<ActionResult<FinderEntry[]>> {
  try {
    const entries = await OBJECT_ENTRIES[kind](slug);
    return { ok: true, data: entries };
  } catch (err) {
    return { ok: false, error: err instanceof Error ? err.message : LOAD_ERROR };
  }
}
