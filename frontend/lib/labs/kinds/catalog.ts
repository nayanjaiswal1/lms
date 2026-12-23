import { DEBUG_CATALOG } from "@/lib/labs/kinds/debug"
import type { LabCatalogEntry, LabType } from "@/lib/labs"
import { humanizeWords } from "@/lib/breadcrumb-labels"

export interface CatalogOption {
  value: string
  label: string
}

interface CatalogGroup {
  id: string
  label: string
  description: string
  categories: string[]
}

export interface LabKindCatalogConfig {
  label: string
  groups: CatalogGroup[]
}

export const LAB_KIND_CATALOG: Partial<Record<LabType, LabKindCatalogConfig>> = {
  debug: DEBUG_CATALOG,
}

export const CATALOG_DIFFICULTIES: CatalogOption[] = [
  { value: "beginner", label: "Beginner" },
  { value: "intermediate", label: "Intermediate" },
  { value: "advanced", label: "Advanced" },
  { value: "expert", label: "Expert" },
]

const UNGROUPED: CatalogGroup = {
  id: "other",
  label: "Other",
  description: "",
  categories: [],
}

export function catalogOptions(entries: LabCatalogEntry[], key: "stack" | "category"): CatalogOption[] {
  return [...new Set(entries.map((e) => e[key]))]
    .map((value) => ({ value, label: humanizeWords(value) }))
    .sort((a, b) => a.label.localeCompare(b.label))
}

interface GroupedCatalog {
  group: CatalogGroup
  entries: LabCatalogEntry[]
}

export function groupCatalog(entries: LabCatalogEntry[]): GroupedCatalog[] {
  const buckets = new Map<string, GroupedCatalog>()
  for (const entry of entries) {
    const groups = LAB_KIND_CATALOG[entry.lab_type]?.groups ?? []
    const group = groups.find((g) => g.categories.includes(entry.category)) ?? UNGROUPED
    const key = `${entry.lab_type}:${group.id}`
    const bucket = buckets.get(key) ?? { group, entries: [] }
    bucket.entries.push(entry)
    buckets.set(key, bucket)
  }
  return [...buckets.entries()]
    .sort(([a], [b]) => a.localeCompare(b))
    .map(([, bucket]) => bucket)
}
