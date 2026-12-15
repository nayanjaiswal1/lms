# internal/ppp

Feature doc: [docs/regional-pricing.md](../../../regional-pricing.md).

## ppp.go

- `DiscountPct` returns 0 for any factor of 1.0 or more, *before* the min/max clamp. The spec's own example (US at factor 1.0) would otherwise be pushed up to the minimum discount. `TestDiscountPct` pins this.
- `QuoteCourse` returns a full-price quote, with no error, for a course outside the org or one that has opted out. Callers can always charge `AmountCents`.
- `Best` breaks ties towards PPP so a coupon redemption is not used up when it would not lower the price.
- `Normalize` rounds override factors to 2 decimals to match `ppp_factors.factor numeric(4,2)`, so the admin table and checkout agree.

- `SaveSettings` upserts `org_settings.ppp` and writes the `regional_pricing.update` audit row in one statement (CTE), so a settings change never lands without its audit trail. `before_state` is the previous JSON (null on first save).
