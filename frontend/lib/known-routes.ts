export const APP_TOP_SEGMENTS: ReadonlySet<string> = new Set([
  "achievements", "actions", "admin", "agent-setup.md", "algo-visualizer", "api", "assessments", "auth", "billing",
  "board", "bundles", "calendar", "captures", "certificates", "contact", "contests", "courses", "dashboard", "demo", "dev",
  "focus-wall", "forgot-password", "gitlab", "groups", "habits", "healthz", "hire", "interview",
  "interview-exp", "interview-prep", "invitations", "join", "journal", "labs", "last-visited", "leaderboard",
  "learn", "learning", "legal", "library", "llms.txt", "login", "mentoring", "mentors", "now", "onboarding", "org",
  "org-select", "orgs", "paths", "plan", "platform", "practice", "question-bank", "register", "reset-password",
  "sessions", "settings", "support", "teach", "tickets", "u", "unavailable", "users", "verify-email", "wiki",
  "workspaces",
]);

export function isKnownAppPath(pathname: string): boolean {
  const first = pathname.split("/")[1] ?? "";
  return first === "" || APP_TOP_SEGMENTS.has(first);
}
