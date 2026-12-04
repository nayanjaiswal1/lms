# frontend/app/platform/users

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `export async function setUserTierAction(userId: string, reason: string, tierId: string)...`

Moves one student onto a different individual pricing tier; the change is logged with the optional reason.

### `export async function bulkSetUserTierAction(`

Moves many students (max 200) onto one tier in a single transaction.

### `export async function setUserSessionLimitAction(userId: string, limit: number | null): ...`

Sets one student's own device limit; null returns them to their plan's.

### `export async function getUserTierHistoryAction(userId: string): Promise<ActionResult<{ ...`

Latest 20 tier changes for one student.

## add-staff-form.tsx

### `export function AddStaffForm() {`

Promotes an existing account to platform staff, after a confirmation.

## session-limit-input.tsx

### `export function SessionLimitInput({ userId, userName, override }: SessionLimitInputProp...`

Per-user device limit, saved on blur. Blank follows the plan.

## staff-actions.ts

### `export async function lookupStaffCandidateAction(email: string): Promise<ActionResult<S...`

Exact-email lookup of the account to appoint. Owner-only on the backend.

### `export async function setPlatformStaffRoleAction(userId: string, role: "platform_admin"...`

Promote ("platform_admin") or demote ("user") an existing account. Owner-only on the backend.

## staff-section.tsx

### `export async function StaffSection({ ownerId }: StaffSectionProps) {`

Owner-only: who has platform access, plus appoint/remove controls.

## tier-history-dialog.tsx

### `const load = () =>`

Fetched on click (not in an effect); the dialog is open while `items` is set.

## users-table.tsx

### `canOpenDetail: boolean;`

Only the platform owner may open the account page.
