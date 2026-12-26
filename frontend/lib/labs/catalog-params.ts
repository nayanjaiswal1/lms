import { parseAsString } from "nuqs/server"
import { humanizeKey } from "@/lib/humanize"

export const CATALOG_ALL = "all"

export const labCatalogParsers = {
  kind: parseAsString.withDefault(CATALOG_ALL),
  stack: parseAsString.withDefault(CATALOG_ALL),
  category: parseAsString.withDefault(CATALOG_ALL),
  difficulty: parseAsString.withDefault(CATALOG_ALL),
  q: parseAsString.withDefault(""),
}

const isActive = (value: string) => value !== CATALOG_ALL && value !== ""

type LabCatalogFilters = {
  [K in keyof typeof labCatalogParsers]: string
}

export function hasActiveCatalogFilters(filters: LabCatalogFilters): boolean {
  return Object.values(filters).some(isActive)
}

export function catalogQuery(filters: LabCatalogFilters): string {
  const params = new URLSearchParams()
  for (const [key, value] of Object.entries(filters)) {
    if (isActive(value)) params.set(key, value)
  }
  const qs = params.toString()
  return qs ? `?${qs}` : ""
}

const GENERIC_SKILLS = new Set([
  "debugging", "verification", "data", "integrations", "resilience", "celery", "drf",
  "postgres", "vite", "vitest", "hooks", "http", "cookies", "cors", "react", "django", "fastapi",
])

const MAX_DISPLAY_SKILLS = 2

export function distinctSkills(skills: string[]): string[] {
  return skills.filter((s) => !GENERIC_SKILLS.has(s)).slice(0, MAX_DISPLAY_SKILLS).map(humanizeKey)
}

export function displayTitle(title: string): string {
  const plain = title.replace(/^(Expert )?Lab:\s*/i, "")
  return plain.split("“").length > plain.split("”").length ? `${plain}”` : plain
}
