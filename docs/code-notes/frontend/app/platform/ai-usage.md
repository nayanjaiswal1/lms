# frontend/app/platform/ai-usage

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `export async function setAiBudgetAction(orgId: string, monthlyBudgetUsd: number | null)...`

Sets an org's monthly AI budget in USD, or removes it (null) so the org is unlimited.

## budget-form.tsx

### `export function BudgetForm({ orgId, orgName, budgetUsd }: { orgId: string; orgName: str...`

Owner-only: set or clear one org's monthly AI budget (USD).

## (tabs)/page.tsx

The overview lists dead `llm.task` jobs (owner only, since /api/admin/jobs is
super-admin) with each job's last error and a Retry button, reusing the Jobs
table. A failing AI provider therefore shows up here with its reason, not only
as a "failed" count. Errors of synchronous AI calls (HTTP requests) are counted
but carry no reason: `llm.UsageEvent` in the shared kit has no error field yet.

## (tabs)/orgs/page.tsx

Shows a "Failed" column and a "No organization" row for calls recorded without
an org, so the per-org table adds up to the overview.

## slice-table.tsx

### `export function SliceTable({ label, rows }: { label: string; rows: AiUsageSlice[] }) {`

Spend grouped by one dimension (model or feature), biggest first.
