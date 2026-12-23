import { humanizeKey } from "@/lib/humanize";

const ID_SEGMENT = /^(\d+|[0-9a-f]{8}-[0-9a-f-]{27}|[0-9a-f]{20,})$/i;

const NO_PAGE = [
  "/admin",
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
  "/groups/[^/]+/projects/[^/]+",
  "/groups/projects/[^/]+",
  "/invitations",
  "/join",
  "/labs/sessions",
  "/legal",
  "/mentoring/conversations/[^/]+",
  "/mentoring/mentees",
  "/org/reports/courses",
  "/orgs",
  "/paths/join",
  "/platform/payments/purchases",
  "/sessions",
  "/settings/profile",
  "/u",
  "/users/[^/]+",
  "/wiki/[^/]+/edit",
  "/workspaces/[^/]+/items",
  "/workspaces/[^/]+/members/[^/]+",
].map((pattern) => new RegExp(`^${pattern}$`));

export function humanizeSegment(segment: string): string {
  if (ID_SEGMENT.test(segment)) return "Details";
  return humanizeKey(decodeURIComponent(segment));
}

export function pageTitleLabel(title: string, brand: string): string | null {
  const suffix = ` | ${brand}`;
  return title.endsWith(suffix) && title.length > suffix.length ? title.slice(0, -suffix.length) : null;
}

export function hasOwnPage(href: string): boolean {
  return !NO_PAGE.some((pattern) => pattern.test(href));
}
