# frontend/app/(app)/admin/coupons

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `export async function updateCouponAction(couponId: string, input: UpdateCouponInput): P...`

discount_type/discount_value are deliberately absent — the discount itself
is never mutated on a coupon that may already have redemptions (see
coupons.Repo.Update's own comment); only scope/caps/description change.

## coupon-table.tsx

### `function formatDiscount(`

money is the deployment-currency formatter from useMoney() — a coupon's
fixed discount_value and max_discount_cents are minor units of the same
currency course prices are in, not dollars.

## create-coupon-dialog.tsx

### `export function CreateCouponDialog({ courseOptions }: CreateCouponDialogProps) {`

Expiry is left to a direct API call for now — course scope, discount
value/cap, and redemption cap cover the common case; add a starts_at/
expires_at field pair here if a time-boxed coupon becomes a real need.

### `const currency = useCurrency();`

Amounts are stored in the deployment currency's smallest unit, so both the
label and the worked example have to follow PAYMENTS_CURRENCY rather than
assume dollars and cents.

## edit-coupon-dialog.tsx

### `export function EditCouponDialog({ coupon, courseOptions }: EditCouponDialogProps) {`

Discount type/value are never editable here — see updateCouponAction's own
comment. is_active and expires_at are passed through unchanged (toggling
active is the existing standalone Deactivate button's job; expiry has no
UI surface yet at all, same gap the create dialog already has).
