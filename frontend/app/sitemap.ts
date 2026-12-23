import type { MetadataRoute } from "next";

import ROUTES from "@/lib/routes";
import { getPublicCourseTree, getPublicCourses } from "@/lib/server/courses";
import { listPublicListsAnon, listDiscoverPathsAnon } from "@/lib/server/paths-public";
import { ANON_READABLE_TYPES } from "@/lib/courses/module-types";
import { absoluteUrl } from "@/lib/site";

const STATIC_ROUTES = [
  ROUTES.HOME, ROUTES.ORG_LANDING, ROUTES.DEMO, ROUTES.COURSES, ROUTES.COURSES_BROWSE, ROUTES.PATHS, ROUTES.CONTACT, ROUTES.LOGIN, ROUTES.REGISTER,
  ROUTES.LEGAL_TERMS, ROUTES.LEGAL_PRIVACY, ROUTES.LEGAL_REFUND_POLICY, ROUTES.LEGAL_GRIEVANCE,
  ROUTES.LEGAL_SECURITY, ROUTES.LEGAL_COOKIES, ROUTES.LEGAL_ACCEPTABLE_USE, ROUTES.LEGAL_DPA,
];
const MAX_COURSES = 100;

export const dynamic = "force-dynamic";

export default async function sitemap(): Promise<MetadataRoute.Sitemap> {
  const [roadmaps, lists, { courses }] = await Promise.all([listDiscoverPathsAnon(), listPublicListsAnon(), getPublicCourses(MAX_COURSES)]);
  const paths = [...roadmaps, ...lists].map((p) => ({ url: absoluteUrl(ROUTES.learningPath(p.slug)), lastModified: p.updated_at }));
  const trees = await Promise.all(courses.map((c) => getPublicCourseTree(c.slug)));
  const learn = trees.flatMap((tree) =>
    (tree?.sections ?? []).flatMap((s) => s.modules).filter((m) => ANON_READABLE_TYPES.has(m.type)).map((m) => ({ url: absoluteUrl(ROUTES.courseLearnModule(tree?.slug ?? "", m.id)) })),
  );
  const coursePages = courses.map((c) => ({ url: absoluteUrl(ROUTES.course(c.slug)) }));
  return [...STATIC_ROUTES.map((r) => ({ url: absoluteUrl(r) })), ...coursePages, ...paths, ...learn];
}
