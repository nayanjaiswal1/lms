# frontend/app/(app)/labs/catalog

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## catalog-card.tsx

### `export function CatalogCard({ entry }: CatalogCardProps) {`

The title link stretches over the card, so the whole card is one click target; the action sits above it.

## catalog-filters.tsx

### `export function CatalogFilters({ count }: CatalogFiltersProps) {`

Stack / category / difficulty filters in the URL (server re-fetches on change), with result count and reset.
