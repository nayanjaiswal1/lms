# frontend/components/change-requests

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## change-request-history.tsx

### `requests: ChangeRequest[];`

Already-decided requests, newest first.

### `showOrg?: boolean;`

Prefix each row with the organisation (platform inbox).

### `heading?: string | null;`

Section heading; null for a page that already has one.

### `export function ChangeRequestHistory({ requests, showOrg = false, heading = "Recent dec...`

Recent decisions, including the platform team's note on a rejection.

## org-change-requests.tsx

### `kinds: ChangeRequestKind[];`

Only requests of these kinds (the page's own settings).

### `export async function OrgChangeRequests({ orgId, kinds }: OrgChangeRequestsProps) {`

Pending approvals plus recent decisions for one settings page.

## pending-approval-banner.tsx

### `export function PendingApprovalBanner({ orgId, requests }: PendingApprovalBannerProps) {`

Lists the org's requests that are waiting on the platform team, each cancellable.
