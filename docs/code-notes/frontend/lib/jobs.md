# frontend/lib/jobs

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## jobs-page.ts

### `export const JOBS_PAGE_SIZE = 50;`

Rows per page for both job lists (platform + org).

### `interface JobListEnvelope {`

The jobs endpoints answer { jobs, next_cursor } with "" on the last page.

### `export function jobsToPage(envelope: JobListEnvelope): Page<Job> {`

Puts a jobs envelope in the standard Page shape (lib/pagination.ts).

### `export async function apiActionJobsPage(path: string): Promise<ActionResult<Page<Job>>> {`

Server-action page fetch for a jobs list (lib/use-infinite-page.ts): never throws.

## types.ts

### `payload: Record<string, unknown> | null;`

Scheduled (cron) jobs are enqueued without a payload, which the API returns as `null`. Reading a field off it
crashed the whole Platform Jobs page.
