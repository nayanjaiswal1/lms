# Tax, invoices, payouts, referrals and gifts

Code: `backend/internal/billing`, `frontend/lib/billing`, migration `021_billing.sql`.

- **Tax** is added on top of the price. `tax_rates` rows are seeded inactive, so nothing is charged until a super admin turns one on under Platform > Payments > Taxes. While any rate is active, checkout asks for a billing address. The rate, tax and address are frozen on the purchase when checkout starts, so a later rate change never alters it.
- **Invoices** are numbered without gaps per organization and year (`INV-2026-000001`); refunds write a credit note (`CN-…`). An invoice is a frozen copy of the seller, buyer and item. It is never edited.
- **Partial refunds** write a proportional credit note and keep access. Once the credit notes add up to the full amount, access is removed. Stripe reports a running total (`Event.AmountIsTotal`), Razorpay reports each refund. Every revenue report takes refunds from `billing.RefundedCentsSQL` or `CreditedCentsSQL` (they expect `purchases p`), never from the purchase status alone: a partial refund leaves the purchase completed.
- **Earnings** is one append-only ledger for instructors and referrers. A refund adds a negative row. Balances are always summed from the ledger, never stored.
- **Payouts** lock the person's rows, so two requests cannot pay the same money. Job `billing.payouts` runs on the 1st of each month. Sending the money is manual: the organization owner pays and then marks the payout as paid or failed under Organization > Revenue. A failed payout returns the money to the balance.
- **Referrals**: `/r/<code>` records the click and sets an HttpOnly cookie. The code is claimed at checkout. The first code wins, and nobody can refer themselves.
- **Gifts** are purchases with `product_type = 'gift'`. They ignore coupons and regional prices. Refunding an unused gift voids the code; a used gift cannot be refunded from the admin screen, but a gateway refund or dispute removes the recipient's access.

`ponytail:` payouts are settled by hand. Add a payout provider (Stripe Connect, RazorpayX) when the number of payouts makes that a chore.

## Subscriptions

Code: `backend/internal/subscriptions`, `backend/internal/payments/{subscription,routing,stripe_subscription,razorpay_subscription}.go`, `frontend/lib/subscriptions`, `frontend/components/subscriptions`, migration `025_subscriptions.sql`. Why-notes: [code-notes/backend/internal/subscriptions.md](code-notes/backend/internal/subscriptions.md).

**Everything is off by default.** A plan can be bought only when the platform setting `subscriptions` has `enabled: true` and the plan has an active row in `subscription_prices` for a configured gateway. While off, `/`, `/org`, `/billing` and Organization > Usage look as they did before and no toggle shows. Turning it off later stops new sales and plan changes; existing subscriptions keep renewing and can still be cancelled.

### Turn it on

1. Set the gateway keys and webhook secret ([ENV_VARS.md](../ENV_VARS.md), Payments).
2. In the gateway, point the webhook at `/api/payments/webhooks/stripe` or `/api/payments/webhooks/razorpay` and send these events:
   - Stripe: `checkout.session.completed`, `customer.subscription.created`, `.updated`, `.deleted`, `.paused`, `.resumed`, `.trial_will_end`, `invoice.paid`, `invoice.payment_failed`, `invoice_payment.paid`, `charge.refunded`, `charge.dispute.created` (plus the existing async checkout events). Also turn on the customer portal, and limit it to payment methods, invoices and cancellation.
   - Razorpay: all `subscription.*` events, plus the existing payment, refund and dispute events.
3. Create a monthly and/or yearly price (Stripe) or plan (Razorpay) for each paid plan.
4. Platform > Payments > Subscriptions: add each price id. The amount, currency and interval are read from the gateway. Set trial days if wanted. Then turn on **Sell subscriptions**.
5. Optional: gateway rules on the same page. Without rules the default gateway is used, and other configured gateways are its backup.
6. Update the plan text in Platform > Pricing and `SERVICE_NOTE` in `frontend/lib/legal-constants.ts`, which still says paid plans are not on sale. Check the Terms and Refund Policy for recurring charges.

### Lifecycle

`incomplete` → `trialing` → `active` ⇄ `past_due` → `canceled` or `expired`. The last two are final.

- Gateway events are the source of the state. They are deduplicated in `payment_events`; an older event never replaces a newer state.
- Access is the account's `tier_id`, changed only through `accounttier.ReplaceTx`, in the same transaction as the state. The plan before the subscription is remembered and restored at the end, unless an admin changed the plan in between.
- A failed payment keeps access for `grace_days` (default 7). Then job `subscriptions.sweep` (hourly) asks the gateway for the real state, and ends the subscription if it is still unpaid. If the gateway cannot be reached, access stays and the sweep tries again.
- One live subscription per user or organization (partial unique indexes). A second one is cancelled at the gateway and its event is flagged on the Webhooks tab, because its payment may need a refund. Refunds stay manual.
- One trial per user or organization, ever.
- Upgrades (higher plan, or monthly to yearly) apply now and charge the difference. Downgrades apply at renewal and can be undone. Yearly to monthly is not offered: cancel, then subscribe again.
- Erasing an account cancels its subscription at the gateway and keeps the financial rows.
- Deleting (archiving) an organization ends its subscription in the same transaction: job `subscriptions.cancel` stops it at the gateway, and the earlier plan comes back. No refund is made and no "plan ended" email is sent. Restoring the organization does not bring the subscription back; it must subscribe again, without a second trial.
- **Suspending an organization does not touch billing.** It is temporary, so the subscription keeps renewing and is still charged while members are blocked. For a long suspension, cancel or pause it in the gateway.
- A payment that arrives after the subscription ended here (for example a checkout page left open) gives no access. The gateway subscription is cancelled and the event is flagged for a refund.

### Gateway rules

Setting `payment_routing`: `{"rules":[{"countries":["IN"],"currencies":["INR"],"provider":"razorpay"}]}`. An empty list means any. The first matching rule with a configured gateway is used; later matching rules are backups when it is down. No match gives 422. The country is the billing profile country, else the country from the trusted proxy header, never client input. The rules cover courses, session packs and subscriptions.

### Metrics

`metricsSQL` in `backend/internal/subscriptions/admin.go` is the only definition, per currency, in minor units. MRR counts `active` and `past_due` rows (yearly / 12), not trials. Churn = customers paying 30 days ago who have since ended / customers paying 30 days ago. LTV = average MRR per customer / churn, empty while churn is 0. Revenue by plan is money received minus refunds.

### Limits

- `ponytail:` subscription prices are flat, also for organizations. Add a quantity when a plan is really sold per seat.
- `ponytail:` MindForge tax rates and invoices do not cover subscriptions; the gateway sends its own receipts, so its prices must include tax. Add them when a tax invoice is needed.
- Razorpay has no customer portal and cannot undo a cancellation, so those buttons do not show for it.
- No PayPal or Paddle adapter: neither can be tested without an account.
