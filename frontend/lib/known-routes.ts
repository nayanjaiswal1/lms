export const APP_TOP_SEGMENTS: ReadonlySet<string> = new Set([
  "achievements", "actions", "admin", "admissions", "agent-setup.md", "algo-visualizer", "api", "assessments", "auth", "billing",
  "board", "bundles", "calendar", "captures", "certificates", "contact", "contests", "courses", "dashboard", "demo", "dev", "earnings",
  "focus-wall", "forgot-password", "gitlab", "groups", "habits", "healthz", "hire", "interview",
  "interview-exp", "interview-prep", "invitations", "invoices", "join", "journal", "labs", "last-visited", "leaderboard",
  "learn", "learning", "legal", "library", "llms.txt", "login", "mentoring", "mentors", "now", "onboarding", "org",
  "org-select", "orgs", "paths", "plan", "platform", "practice", "question-bank", "r", "redeem", "register", "reset-password",
  "sessions", "settings", "showcase", "support", "teach", "tickets", "u", "unavailable", "users", "verify-email", "wiki",
  "homework",
  "my-classes",
  "students",
  "workspaces",
]);

export function isKnownAppPath(pathname: string): boolean {
  const first = pathname.split("/")[1] ?? "";
  return first === "" || APP_TOP_SEGMENTS.has(first);
}
