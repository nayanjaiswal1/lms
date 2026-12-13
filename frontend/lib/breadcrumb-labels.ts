const ID_SEGMENT = /^(\d+|[0-9a-f]{8}-[0-9a-f-]{27}|[0-9a-f]{20,})$/i;

const WORD_LABELS: Record<string, string> = {
  ai: "AI",
  api: "API",
  css: "CSS",
  devops: "DevOps",
  faq: "FAQ",
  html: "HTML",
  jd: "JD",
  k8s: "K8s",
  llm: "LLM",
  mcp: "MCP",
  qa: "QA",
  rbac: "RBAC",
  sql: "SQL",
  sso: "SSO",
  ui: "UI",
  ux: "UX",
  whats: "What's",
  xp: "XP",
};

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
  return decodeURIComponent(segment)
    .split(/[-_\s]+/)
    .filter(Boolean)
    .map((word, i) => WORD_LABELS[word.toLowerCase()] ?? (i === 0 ? word.charAt(0).toUpperCase() + word.slice(1) : word))
    .join(" ");
}

export function hasOwnPage(href: string): boolean {
  return !NO_PAGE.some((pattern) => pattern.test(href));
}
