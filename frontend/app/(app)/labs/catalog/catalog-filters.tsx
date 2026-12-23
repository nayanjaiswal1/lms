"use client"

import { useTransition } from "react"
import { useQueryStates } from "nuqs"
import { Button } from "@nayanjaiswal1/kit/ui/button"
import { FilterSelect } from "@/components/labs/filter-select"
import { ListSearch } from "@/components/shared/list-search"
import { CATALOG_ALL, labCatalogParsers } from "@/lib/labs/catalog-params"
import { CATALOG_DIFFICULTIES, type CatalogOption } from "@/lib/labs/kinds/catalog"

interface CatalogFiltersProps {
  count: number
  stackOptions: CatalogOption[]
  categoryOptions: CatalogOption[]
}

export function CatalogFilters({ count, stackOptions, categoryOptions }: CatalogFiltersProps) {
  const [isPending, startTransition] = useTransition()
  const [filters, setFilters] = useQueryStates(labCatalogParsers, {
    shallow: false,
    startTransition,
  })
  const isFiltered = [filters.stack, filters.category, filters.difficulty].some((v) => v !== CATALOG_ALL)

  return (
    <div
      aria-busy={isPending}
      aria-label="Catalog filters"
      className="flex flex-col gap-3 sm:flex-row sm:flex-wrap sm:items-end"
      // eslint-disable-next-line jsx-a11y/prefer-tag-over-role -- mixed selects + reset button + live count, named by aria-label, not a fieldset form group
      role="group"
    >
      <ListSearch label="Search labs by title or skill" />
      <FilterSelect
        allLabel="All stacks"
        allValue={CATALOG_ALL}
        label="Stack"
        options={stackOptions}
        value={filters.stack}
        onChange={(stack) => void setFilters({ stack })}
      />
      <FilterSelect
        allLabel="All categories"
        allValue={CATALOG_ALL}
        label="Category"
        options={categoryOptions}
        value={filters.category}
        onChange={(category) => void setFilters({ category })}
      />
      <FilterSelect
        allLabel="All difficulties"
        allValue={CATALOG_ALL}
        label="Difficulty"
        options={CATALOG_DIFFICULTIES}
        value={filters.difficulty}
        onChange={(difficulty) => void setFilters({ difficulty })}
      />
      {isFiltered && (
        <Button
          size="sm"
          variant="ghost"
          onClick={() => void setFilters({ stack: null, category: null, difficulty: null })}
        >
          Reset filters
        </Button>
      )}
      <p aria-live="polite" className="text-sm text-muted-foreground sm:ml-auto">
        {count} {count === 1 ? "lab" : "labs"}
      </p>
    </div>
  )
}
