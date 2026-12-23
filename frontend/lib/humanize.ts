const WORD_LABELS: Record<string, string> = {
  ai: "AI",
  api: "API",
  cors: "CORS",
  css: "CSS",
  devops: "DevOps",
  drf: "DRF",
  faq: "FAQ",
  fastapi: "FastAPI",
  fullstack: "Full stack",
  html: "HTML",
  http: "HTTP",
  jd: "JD",
  jwt: "JWT",
  k8s: "K8s",
  llm: "LLM",
  mcp: "MCP",
  orm: "ORM",
  qa: "QA",
  rbac: "RBAC",
  sql: "SQL",
  sso: "SSO",
  ssr: "SSR",
  ui: "UI",
  ux: "UX",
  whats: "What's",
  xp: "XP",
};

export function humanizeKey(key: string): string {
  return key
    .split(/[-_.:\s]+/)
    .filter(Boolean)
    .map((word, i) => WORD_LABELS[word.toLowerCase()] ?? (i === 0 ? word.charAt(0).toUpperCase() + word.slice(1) : word))
    .join(" ");
}
