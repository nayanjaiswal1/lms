export const RUNNABLE_LANGUAGES: Record<string, string> = {
  javascript: "JavaScript",
  python: "Python",
  python3: "Python",
  typescript: "TypeScript",
  go: "Go",
  java: "Java",
};

export function isRunnableLanguage(language: string): boolean {
  return language.trim().toLowerCase() in RUNNABLE_LANGUAGES;
}
