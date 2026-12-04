# frontend/app/platform/ai-usage

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `export async function setAiBudgetAction(orgId: string, monthlyBudgetUsd: number | null)...`

Sets an org's monthly AI budget in USD, or removes it (null) so the org is unlimited.

## budget-form.tsx

### `export function BudgetForm({ orgId, orgName, budgetUsd }: { orgId: string; orgName: str...`

Owner-only: set or clear one org's monthly AI budget (USD).

## slice-table.tsx

### `export function SliceTable({ label, rows }: { label: string; rows: AiUsageSlice[] }) {`

Spend grouped by one dimension (model or feature), biggest first.
