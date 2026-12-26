import { requireAnyPermission } from "@/lib/server/permissions"
import { ACCESS } from "@/lib/auth/permission-codes"
import type { Metadata } from "next"
import { createLoader, type SearchParams } from "nuqs/server"
import { CatalogCard } from "@/app/(app)/labs/catalog/catalog-card"
import { CatalogFilters } from "@/app/(app)/labs/catalog/catalog-filters"
import { apiGet } from "@/lib/server/api"
import {
  catalogQuery,
  hasActiveCatalogFilters,
  labCatalogParsers,
} from "@/lib/labs/catalog-params"
import { catalogOptions, groupCatalog } from "@/lib/labs/kinds/catalog"
import type { LabCatalogEntry } from "@/lib/labs"

export const metadata: Metadata = {
  title: "Labs",
  robots: { index: false, follow: false },
}

const loadFilters = createLoader(labCatalogParsers)

interface PageProps {
  searchParams: Promise<SearchParams>
}

export default async function LabCatalogPage({ searchParams }: PageProps) {
  await requireAnyPermission(ACCESS.LABS)
  const filters = await loadFilters(searchParams)
  const query = catalogQuery(filters)
  const [entries, allEntries] = await Promise.all([
    apiGet<LabCatalogEntry[]>(`/api/labs/catalog${query}`),
    query ? apiGet<LabCatalogEntry[]>("/api/labs/catalog") : null,
  ])
  const optionSource = allEntries ?? entries
  const groups = groupCatalog(entries)

  return (
    <div className="page-container flex flex-col gap-6">
      <header className="flex flex-col gap-1">
        <h1 className="page-title">Labs</h1>
        <p className="page-description">
          Debug realistic broken apps in a browser IDE, level by level or by topic.
        </p>
      </header>

      <CatalogFilters
        categoryOptions={catalogOptions(optionSource, "category")}
        count={entries.length}
        stackOptions={catalogOptions(optionSource, "stack")}
      />

      {groups.length === 0 ? (
        <div className="empty-state">
          <p className="text-sm text-muted-foreground">
            {hasActiveCatalogFilters(filters)
              ? "No labs match these filters."
              : "No labs are available yet. New labs appear here once they finish building and verification."}
          </p>
        </div>
      ) : (
        groups.map(({ group, entries: groupEntries }) => (
          <section
            aria-labelledby={`group-${group.id}`}
            className="flex flex-col gap-3"
            key={`${groupEntries[0].lab_type}-${group.id}`}
          >
            <div className="flex flex-col gap-0.5">
              <h2 className="subsection-title" id={`group-${group.id}`}>
                {group.label}{" "}
                <span className="ms-2 text-sm font-normal text-muted-foreground">
                  {groupEntries.filter((e) => e.status === "completed").length} of{" "}
                  {groupEntries.length} passed
                </span>
              </h2>
              {group.description && (
                <p className="text-sm text-muted-foreground">{group.description}</p>
              )}
            </div>
            <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3 2xl:grid-cols-4">
              {groupEntries.map((entry) => (
                <CatalogCard entry={entry} key={entry.lab_id} />
              ))}
            </div>
          </section>
        ))
      )}
    </div>
  )
}
