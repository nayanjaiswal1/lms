# frontend/app/platform/orgs

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `export async function loadMorePlatformOrgsAction(`

Next page of the org list under the same filters (infinite scroll).

## org-filters.tsx

### `export function OrgFilters({ tiers }: OrgFiltersProps) {`

Search, status and plan filters; each lives in the URL so a refresh keeps the list.

## orgs-table.tsx

### `query: string;`

The filter query string, so later pages match the first.
