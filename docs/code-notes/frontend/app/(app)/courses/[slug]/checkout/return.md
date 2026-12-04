# frontend/app/(app)/courses/[slug]/checkout/return

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## checkout-status-poller.tsx

### `type Status = "polling" | "completed" | "pending_timeout" | "failed";`

~30s — comfortably past typical webhook delivery latency

### `export function CheckoutStatusPoller({ courseId, courseSlug, courseTitle }: Props) {`

The gateway redirect that lands here never grants access by itself — only
a webhook-confirmed purchase (courses.PurchaseStatus.status === "completed")
does, which can arrive slightly after the redirect. This polls until that
confirmation lands (or a well-past-typical-latency timeout), closing the
redirect-vs-webhook race a naive "redirect = success" page would have.
