# frontend/app/(app)/courses/[slug]

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## enroll-button.tsx

### `export function EnrollButton({ courseId, title }: EnrollButtonProps) {`

Free enrollment, after the "add one more?" check when the learner already has several in progress.

## page.tsx

### `isEnrolled ? Promise.resolve([]) : getCourseFAQs(courseId).catch(() => []),`

visitors read the FAQ on this page; enrolled learners have it as a tab

### `isEnrolled ? getMyCertificateForCourse(courseId).then((cert) => cert ?? checkThresholdC...`

best-effort auto-issue, only while there is no certificate yet

## public-overview.tsx

### `export function PublicOverview({ course, currency, faqs }: PublicOverviewProps) {`

What a visitor who has not enrolled sees: the curriculum with its free previews, and how to enroll or buy.

## purchase-course-button.tsx

### `title: string;`

Course title, named in the "add one more?" check.

### `export function PurchaseCourseButton({ courseId, courseSlug, priceCents, title }: Purch...`

Starting a checkout never grants access by itself — a real gateway
confirms asynchronously (3DS, redirect, bank debit clearing). Stripe hands
back a redirect_url (this component just navigates there); Razorpay hands
back client_params for its own Checkout.js modal (RazorpayCheckout).
Either way, the actual "you're in" signal only ever comes from the
checkout return page polling purchase-status once a webhook confirms it —
see lib/mentoring/actions.ts's purchaseStatusAction and app/(app)/courses/
[slug]/checkout/return/page.tsx.
The purchase action lives in lib/mentoring/actions.ts, not
lib/courses/actions.ts, since it is owned by the mentoring domain (paid
courses auto-open a mentor ticket). This file is colocated in the route
folder (not components/courses/) so it sits outside the
remove-member-button.tsx pattern for route-local cross-feature composition.

### `const result = await startCheckoutAction(courseId, {`

Any code left in the box is sent, applied or not — dropping an unapplied
one would silently charge full price for a code the student did enter.
The server re-validates it regardless of what Apply previewed.
