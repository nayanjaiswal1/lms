import type { MetadataRoute } from "next";

import ROUTES from "@/lib/routes";
import { getPublicCourseTree, getPublicCourses } from "@/lib/server/courses";
import { listPublicListsAnon, listPublicRoadmapsAnon } from "@/lib/server/paths-public";
import { ANON_READABLE_TYPES } from "@/lib/courses/module-types";
import { absoluteUrl } from "@/lib/site";

const STATIC_ROUTES = [
  ROUTES.HOME, ROUTES.ORG_LANDING, ROUTES.DEMO, ROUTES.PATHS, ROUTES.CONTACT, ROUTES.REGISTER,
  ROUTES.LEGAL_TERMS, ROUTES.LEGAL_PRIVACY, ROUTES.LEGAL_REFUND_POLICY, ROUTES.LEGAL_GRIEVANCE,
  ROUTES.LEGAL_SECURITY, ROUTES.LEGAL_COOKIES, ROUTES.LEGAL_ACCEPTABLE_USE, ROUTES.LEGAL_DPA,
];
const MAX_COURSES = 100;

// Read per request (the backend fetches are cached 60 s): a build-time sitemap would freeze whatever the API
// returned during the image build, usually nothing.
export const dynamic = "force-dynamic";

export default async function sitemap(): Promise<MetadataRoute.Sitemap> {
  const [roadmaps, lists, { courses }] = await Promise.all([listPublicRoadmapsAnon(), listPublicListsAnon(), getPublicCourses(MAX_COURSES)]);
  const paths = [...roadmaps, ...lists].map((p) => ({ url: absoluteUrl(ROUTES.learningPath(p.slug)), lastModified: p.updated_at }));
  // /courses/<slug>/learn only redirects, so list the lessons themselves; a course that is not is_public has no tree.
  const trees = await Promise.all(courses.map((c) => getPublicCourseTree(c.slug)));
  const learn = trees.flatMap((tree) =>
    (tree?.sections ?? []).flatMap((s) => s.modules).filter((m) => ANON_READABLE_TYPES.has(m.type)).map((m) => ({ url: absoluteUrl(ROUTES.courseLearnModule(tree?.slug ?? "", m.id)) })),
  );
  return [...STATIC_ROUTES.map((r) => ({ url: absoluteUrl(r) })), ...paths, ...learn];
}
