# frontend/app/(app)/labs/catalog

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## catalog-card.tsx

### `export function CatalogCard({ entry }: CatalogCardProps) {`

The title link stretches over the card, so the whole card is one click target; the action sits above it.

## catalog-filters.tsx

### `export function CatalogFilters({ count, stackOptions, categoryOptions }: CatalogFiltersProps) {`

Stack / category / difficulty filters in the URL (server re-fetches on change), with result count and reset.
Stack and category options come from the published catalog itself (`catalogOptions` over the unfiltered
list), so no option can return zero labs; a hardcoded list drifted from the block taxonomy (QA #794:
"React ssr", "Cross stack" matched nothing). Labels go through `humanizeKey` (`lib/humanize.ts`) for acronyms (SSR, API, CORS).

## page.tsx

The L1-L4 grouping in `lib/labs/kinds/debug.ts` lists the fault-block categories the content actually
uses (`content/lab-blocks/*/fault/*/block.yaml`); a new fault category lands in "Other" until it is
added there.
