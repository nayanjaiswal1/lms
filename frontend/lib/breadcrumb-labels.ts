import { humanizeKey } from "@/lib/humanize";

const ID_SEGMENT = /^(\d+|[0-9a-f]{8}-[0-9a-f-]{27}|[0-9a-f]{20,})$/i;

const NO_PAGE = [
  "/admin",
  "/admin/labs",
  "/admin/rbac",
  "/assessments/[^/]+",
  "/assessments/attempts",
  "/assessments/attempts/[^/]+",
  "/assessments/result",
  "/bundles",
  "/calendar/invite",
  "/certificates",
  "/courses/[^/]+/checkout",
  "/courses/[^/]+/checkout/receipt",
  "/courses/[^/]+/solve",
  "/demo/tour",
  "/gitlab",
  "/groups/[^/]+/projects/[^/]+",
  "/groups/projects/[^/]+",
  "/invitations",
  "/join",
  "/labs/sessions",
  "/legal",
  "/mentoring/conversations/[^/]+",
  "/mentoring/labs/watch",
  "/mentoring/mentees",
  "/org/reports/courses",
  "/orgs",
  "/paths/join",
  "/platform/payments/purchases",
  "/platform/queues",
  "/sessions",
  "/settings/profile",
  "/teach/code-similarity/flag",
  "/u",
  "/users/[^/]+",
  "/wiki/[^/]+/edit",
  "/workspaces/[^/]+/items",
  "/workspaces/[^/]+/members/[^/]+",
].map((pattern) => new RegExp(`^${pattern}$`));

const SECTION_SUFFIX = / · (Settings|सेटिंग्स|Platform|Organization settings)$/;

const VERBATIM_UNDER = ["/learning/subjects/"];

export function humanizeSegment(segment: string, href = ""): string {
  if (ID_SEGMENT.test(segment)) return "Details";
  const decoded = decodeURIComponent(segment);
  return VERBATIM_UNDER.some((p) => href.startsWith(p)) ? decoded : humanizeKey(decoded);
}

export function pageTitleLabel(title: string, brand: string): string | null {
  const suffix = ` | ${brand}`;
  return title.endsWith(suffix) && title.length > suffix.length ? title.slice(0, -suffix.length).replace(SECTION_SUFFIX, "") : null;
}

export function hasOwnPage(href: string): boolean {
  return !NO_PAGE.some((pattern) => pattern.test(href));
}
