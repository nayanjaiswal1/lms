# frontend/app/actions

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## account-actions.ts

### `export async function switchAccountAction(userId: string): Promise<ActionResult<SwitchR...`

Not apiAction: the switch response sets the new session cookies and the
destination (onboarding / org select / org auto-switch) comes from its body,
both handled by resolveLoginDestination, which needs the raw Response.

### `const jar = await cookies();`

Per-account landing state must not follow the user into the other account.

## assignment-actions.ts

### `export async function createAssignmentAction(input: AssignInput): Promise<ActionResult<...`

Assigns the content to every picked group or person and enrols them.

### `export async function updateAssignmentAction(`

Changes an assignment's due date (null clears it) and reminder lead time.

### `export async function deleteAssignmentAction(id: string): Promise<ActionResult> {`

Removes the requirement; recipients stay enrolled with their progress.

## logout-action.ts

### `}`

Best-effort: clear local cookies even if the backend call fails

## site-banner-action.ts

### `export async function dismissSiteBannerAction(version: string): Promise<void> {`

Hides the current banner version in this browser; saving the banner again brings it back.

## view-as-actions.ts

### `export async function startViewAsAction(userId: string, reason: string): Promise<Action...`

Starts a read-only view of a user (platform owner only) and opens their app.

### `export async function endViewAsAction(userId: string): Promise<ActionResult> {`

Ends the current view and returns to the user's support page.
