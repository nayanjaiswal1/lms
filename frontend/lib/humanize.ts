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

export function humanizeKey(key: string): string {
  return key
    .split(/[-_.:\s]+/)
    .filter(Boolean)
    .map((word, i) => WORD_LABELS[word.toLowerCase()] ?? (i === 0 ? word.charAt(0).toUpperCase() + word.slice(1) : word))
    .join(" ");
}
