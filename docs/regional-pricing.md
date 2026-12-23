# Regional pricing (purchasing-power parity)

Issue #282. An organisation can sell paid courses at a lower price to learners in countries with lower purchasing power.

## Who sets it

`payments.manage_regional_pricing` (tenant_admin by default, migration 099) opens **Administration → Regional Pricing** (`/admin/regional-pricing`, `GET/PUT /api/org/regional-pricing`). Settings live in `org_settings.ppp`:

| Field | Default | Rule |
|---|---|---|
| `enabled` | off | Nothing changes for learners until an admin turns it on |
| `min_discount_pct` | 10 | A country whose discount is below this pays full price |
| `max_discount_pct` | 70 | Deeper discounts are capped here; at most 90 |
| `overrides` | none | `{ "IN": 0.4 }`: replaces the built-in factor for one country; factor in (0, 1] |

Each save writes a `regional_pricing.update` audit row with the before and after settings.

Each course can opt out with **Offer regional pricing** in the course editor (`courses.ppp_enabled`, default on).

## How the price is worked out

The country is the trusted edge header (`geo.Country`, the same one the geo rules use), never a value the browser sends. The factor comes from the org override, then the built-in `ppp_factors` table, else 1.0 (full price). Then:

```
pct = round((1 - factor) * 100)
pct < min      -> 0   (full price)
pct > max      -> max
price = round(base * (100 - pct) / 100)
```

A factor of 1.0 or above never gives a discount: the US, unknown countries and countries missing from the table pay the full price.

The admin table (`/admin/regional-pricing`) shows the raw factor next to the discount actually charged and what learners pay (`100 - pct`% of the price). When the max cap cut the discount, the row says "capped by maximum", so a factor of 0.20 next to "70% off" reads as the cap, not a mismatch.

## Coupons

Discounts never stack. Checkout computes both and charges the lower price: a coupon that saves less than the regional price is dropped, and the coupon preview says so. On a tie the regional price wins, so no coupon redemption is used up. The purchase row records `discount_type` (`ppp` or `coupon`), `applied_ppp_percent`, `original_amount_cents` and `country`.

## Abuse check

A VPN can fake the edge country, so a regionally discounted Stripe checkout asks for the billing address. When the payment webhook arrives, the billing country must match the country the price was quoted for. If it does not, the payment is refunded in full, the purchase gets `failure_reason = 'ppp_country_mismatch'` and no enrolment is granted; the checkout status page shows the reason so the learner can buy again at the full price.

Razorpay does not report the card's country, so Razorpay checkouts get no billing-country check. The discount still only applies to visitors whose edge country is in the table. Razorpay is the India gateway, where the price is the Indian one anyway.

## Learner view

The course page shows the regional price, struck through against the full price, with a note that the billing address must be in that country. Guests (signed out) and enrolled learners see the normal price.

## Not built

There is no stored per-country price list and no bulk generation step: the price is worked out at checkout from the current settings, so changing the settings affects new checkouts only. Purchases already made keep the amount they were charged.
