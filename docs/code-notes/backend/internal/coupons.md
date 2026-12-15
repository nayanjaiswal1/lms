# backend/internal/coupons

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## discount.go

### `func DiscountCents`

DiscountCents computes how much a coupon takes off amountCents. This is
the only place discount math happens — never trust a client-sent discount
amount; callers always pass the server's own price and recompute here,
both at checkout-time preview and again at webhook confirmation.

Floors in the customer's favor — a coupon never rounds up against
them, and this keeps a 100%-off coupon exactly zero, not off by a
cent from any rounding direction.

Caps the absolute discount a percent-off coupon can give — "30% off"
on an expensive course can otherwise discount far more than intended.
A no-op for a fixed-amount coupon: its DiscountValue already IS the
cap, so MaxDiscountCents (if set on one anyway) never binds tighter.

## discount_test.go

### `func TestDiscountCentsStaysInPaise`

Amounts are the smallest currency unit (paise for INR). A ₹499 course is
49900; discount math must stay in that unit and never scale to rupees.

₹499.00

## models.go

### `package`

Package coupons implements discount codes for paid course purchases. It is
a leaf package (imports only authz/auth/httputil and stdlib/chi/pgx) so
both mentoring and courses can depend on it without any import cycle.

### `const PermissionManageCoupons`

PermissionManageCoupons gates the admin CRUD routes — see
backend/db/migrations/004_payments_coupons.sql for the seed grant.

### `var ErrNotFound, ErrInvalid, ErrExhausted, ...`

ErrExhausted is returned by Repo.ConsumeTx when max_redemptions has
already been reached — the guarded UPDATE that detects this is the
TOCTOU fix (see repo.go), not an application-level check-then-write.

Each refusal has its own error and API code (#309, mapped in
courses.writeCouponError): ErrInactive `coupon_inactive`, ErrNotStarted
`coupon_not_started`, ErrExpired `coupon_expired`, ErrExhausted `coupon_exhausted`,
ErrUserLimit `coupon_user_limit`, ErrBelowMinimum `coupon_below_minimum`,
ErrNotFound `coupon_not_found` (also for a course outside the coupon's scope).

ErrUserLimit: the learner already holds max_per_user redemptions. ConsumeTx counts them
under the coupon row lock (SELECT ... FOR UPDATE), so two concurrent consumes for one
learner cannot both pass; migration 090 dropped the UNIQUE(coupon_id,user_id) that used to
fix the limit at one. A purchase consumed twice (UNIQUE(purchase_id)) also returns it.

### `func checkUsable`

checkUsable holds the time window, redemption cap and min_purchase_cents rules, in that
order, so Validate (preview and checkout) reports the first reason a coupon cannot be used.

### `type Coupon`

Coupon mirrors the coupons table plus its coupon_courses association.

caps the absolute discount a percent-off coupon can give; nil = uncapped

CourseIDs is populated from the coupon_courses join table, not a
column on coupons itself. Empty = valid for any paid course in the
org; one or more entries = restricted to exactly those courses.

### `type Preview`

Preview is the read-only, checkout-time view of applying a coupon —
advisory only, the actual discount is always recomputed server-side again
at webhook confirmation (see mentoring.Service.HandleWebhook).

## repo.go

### `func (Repo) tx`

tx runs fn inside a transaction, committing on success and rolling back on
any error fn returns. Mirrors mentoring.Repo's tx helper.

### `func (Repo) courseIDsFor`

courseIDsFor returns the coupon_courses association for a single coupon —
empty slice means org-wide (valid for any paid course).

### `func (Repo) courseIDsForMany`

courseIDsForMany batch-loads coupon_courses for a set of coupons — used by
List so it doesn't issue one query per row.

### `func setCourseIDsTx`

setCourseIDsTx replaces couponID's course scope within tx — a full
delete-then-insert since callers always supply the complete desired set,
never a delta. Empty courseIDs leaves the coupon org-wide.

orgID is required and checked against every courseID before anything is
written: coupon_courses.course_id only has a bare FK to courses(id), with
no org column of its own to constrain at the database level, so an org
admin could otherwise scope their own coupon to another org's course_id
(never itself exploitable — the checkout path independently org-scopes
its own course lookup before ever consulting a coupon — but it's a
tenant-isolation gap worth closing at the boundary rather than leaving
for the DB to allow silently).

### `func (Repo) getByCode`

getByCode fetches a coupon by org+code with no eligibility filtering — the
caller (Validate) applies each rule individually so it can return a
specific error (expired vs exhausted vs already-used) instead of one
generic "not eligible".

### `func (Repo) Validate`

Validate is a read-only, advisory eligibility check for checkout-time
preview — it is re-checked atomically by ConsumeTx at webhook
confirmation, which is what actually prevents a race between two
concurrent uses of the same coupon.

### `func (Repo) ConsumeTx`

ConsumeTx atomically consumes one redemption of couponID within tx — must
be called only after payment is confirmed (never at checkout-creation), so
an abandoned checkout never burns a redemption for nothing.

The guarded UPDATE...RETURNING is the actual concurrency fix: a naive
"SELECT to check remaining redemptions, then INSERT" has a TOCTOU race
that lets a capped coupon be redeemed more times than max_redemptions
under concurrent requests. Here, zero rows updated means Postgres itself
decided the coupon was already exhausted by the time this row lock was
acquired — not a check Go performed and then hoped stayed true.

ON CONFLICT, not a caught unique violation: an error would abort tx, and the
payment-confirm caller carries on in it to enroll a student who has paid.

### `func ReleaseTx`

ReleaseTx undoes ConsumeTx for a purchase that was refunded or disputed:
deletes the redemption (so the user may reuse the coupon) and returns the
slot to the cap. Idempotent — no redemption row means nothing to release.

### `func (Repo) Create`

Create inserts a new coupon plus its course scope (if any), atomically.
Callers (service.go) have already normalized Code and validated
DiscountType/DiscountValue.

### `func (Repo) List`

List returns one page of orgID's coupons, newest first, with CourseIDs
populated. includeInactive controls whether deactivated coupons are
included.

### `func (Repo) Get`

Get fetches a single coupon by id, scoped to orgID, with CourseIDs populated.

### `func (Repo) Update`

Update changes description/is_active/expires_at/max_redemptions/
max_discount_cents/course scope only — the discount itself
(discount_type/discount_value) is never mutated on a coupon that may
already have redemptions, since that would silently change the terms of a
purchase already made under the original discount.

coupons_redeemed_count_check (lowering max_redemptions below what
has already been redeemed) and coupons_window_check (expires_at
moved to or before starts_at) both land here — named explicitly
so the client is told which rule it actually broke.

### `func (Repo) Deactivate`

Deactivate soft-deletes a coupon (is_active = false) — a coupon with
redemptions is never hard-deleted, since coupon_redemptions and
purchases both reference it for audit/refund purposes.

## repo_test.go

### `func TestConsumeTx_ConcurrentRedemptionRespectsMaxRedemptions`

TestConsumeTx_ConcurrentRedemptionRespectsMaxRedemptions proves the guarded
UPDATE ... WHERE redeemed_count < max_redemptions RETURNING closes the
TOCTOU race a naive "SELECT to check, then INSERT" would have: firing N
concurrent ConsumeTx calls (different users, so UNIQUE(coupon_id,user_id)
isn't what's being tested) against a coupon capped at 1 redemption must
yield exactly one success no matter how many goroutines race for it.

### `func TestConsumeTx_SameUserTwiceIsRejected`

TestConsumeTx_SameUserTwiceIsRejected proves UNIQUE(coupon_id, user_id)
stops a second redemption by the same user even when max_redemptions
would otherwise allow it.

unlimited redemptions

A second completed course purchase for the same course would hit
idx_purchases_user_course_completed, so the retry uses another course.

### `func TestValidate_CourseScope`

TestValidate_CourseScope proves a coupon restricted to specific courses
(coupon_courses has rows) is rejected for any course not in that set, and
that an org-wide coupon (no coupon_courses rows) is valid for any of them.

### `func TestCreate_RejectsCrossOrgCourseID`

TestCreate_RejectsCrossOrgCourseID proves an org cannot scope its coupon to
another org's course_id — coupon_courses.course_id only has a bare FK to
courses(id), with no org column of its own, so this has to be enforced at
the repo boundary rather than left to the database to silently allow.

The whole Create call must roll back on the invalid course scope — no
orphaned coupon row left behind either.

## routes.go

### `type Router`

Router mounts the coupons admin API. Service is exported so other packages
(mentoring, courses) can be handed the concrete *Service at construction
time in backend/internal/api/router.go, the same wiring shape
mentoring.Router uses for its own Service.

### `func (Router) RegisterRoutes`

RegisterRoutes mounts the coupon admin CRUD API. Caller has already
applied RequireAuth + RequireCSRF middleware. Every route requires the
payments.manage_coupons permission (default: tenant_admin only — see
backend/db/migrations/004_payments_coupons.sql).

## service.go

### `func NormalizeCode`

NormalizeCode uppercases and trims a user-supplied coupon code — coupons
are matched case-insensitively (coupons_org_code_key is a unique index on
upper(code)), so callers must normalize before comparing or storing.

### `func (Service) Validate`

Validate is a thin passthrough to Repo.Validate — exposed on Service (the
package's public surface) so mentoring.Service can call into coupons
without depending on its unexported repo internals directly.

### `func (Service) ConsumeTx`

ConsumeTx is a thin passthrough to Repo.ConsumeTx — see that method for
the atomic-redemption guarantee. tx must be a transaction already owned by
the caller (mentoring.Service.confirmPurchase), since consuming a coupon
redemption must commit or roll back atomically with marking the purchase
completed and creating the enrollment.

### `func (Service) Preview`

Preview validates code against courseID and returns the discount it would
apply to amountCents — advisory only, re-validated and recomputed again at
webhook confirmation (see mentoring.Service.HandleWebhook).

### `func (Service) Create`

Create validates and inserts a new coupon. courseIDs is the coupon's
course scope — empty means valid for any paid course in the org, one or
more restricts it to exactly those courses.

### `func (Service) Update`

Update changes description/is_active/expiry/redemption-cap/discount-cap/
course scope — never the discount itself (see Repo.Update's own comment).
