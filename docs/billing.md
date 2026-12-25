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
