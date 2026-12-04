# frontend/lib/mentoring

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `export async function startCheckoutAction(`

Starts a paid-course checkout. Does NOT grant access by itself — the
caller follows redirect_url or opens client_params, then the checkout
return page polls purchaseStatusAction until a webhook confirms it.

### `export async function purchaseStatusAction(courseId: string): Promise<ActionResult<Purc...`

Polled by the checkout return page. Revalidates course/enrollment pages
only once the purchase is actually confirmed — a still-pending poll must
not make the UI look like anything succeeded yet.

### `export async function refundPurchaseAction(courseId: string, purchaseId: string): Promi...`

Admin-triggered only (payments.manage_refunds) — never self-serve, so a
human always reviews the request before money moves back out.

### `export async function createOrGetConversationAction(`

Starts (or resumes) a ticket-independent DM thread with a mentor. Returns
the conversation so the caller can route to its chat page.

### `export async function issueCertificateAction(`

A mentor may only issue for their own assigned student (enforced
server-side); instructor/admin may issue for any enrolled student.

## format.ts

### `export const CHANGE_REQUEST_STATUS_VARIANT: Record<MentorChangeRequestStatus, BadgeVari...`

Ticket status/priority/escalation formatting moved to lib/tickets/format.ts
(shared with support tickets). This file keeps only what's genuinely
mentor-specific: change-request/report status and mentor-profile stats.

### `export function formatResponseTime(minutes: number | null): string | null {`

"38m" under an hour, "2.5h" otherwise — matches the profile insights panel.

### `export function formatMentorHeadline(role: string | null, years: number | null): string...`

"Staff Engineer · 8 yrs experience" — either half may be missing; null when both are.

### `export function formatLastActive(iso: string | null): string | null {`

"Last active 15 mins ago" — null when the platform has never recorded
activity for this user (e.g. an account created before last_active_at
tracking shipped, and never logged in since).
