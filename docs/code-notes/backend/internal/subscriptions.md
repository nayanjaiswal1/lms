# backend/internal/subscriptions

Keyed by file and declaration. Feature doc: [billing.md](../../../billing.md#subscriptions).

## state.go

### `func (*subscription) merge`

Status and snapshot (period, price, cancel flag) have separate clocks, because some events carry only one of them. An event is applied only if it is newer than the last one of its kind. Gateways use whole seconds, so on a tie the higher `rank` wins: `invoice.paid` and a `trialing` update often share a second. `canceled` is always applied, since a gateway never brings a cancelled subscription back.

An `incomplete` row does not become `past_due`: the first payment failed, so there is no access to protect.

### `func (*subscription) mergeSnapshot`

Stripe switches the price of a downgrade at once (without proration), long before the customer's paid period ends. While `pending_price_id` is set, the pending price is applied only when a snapshot starts at or after the end of the known period.

### `func changeTiming`

Yearly to monthly is refused: the gateways disagree on how to pay back the rest of the year.

## events.go

### `func (Service) ApplyEvent`

State, plan, emails and the `payment_events` mark commit together. Emails are `email.send` rows in `jobs`, so a mail failure cannot fail the webhook. An error returned here makes the gateway retry; a problem a retry cannot fix is stored on the event.

An event that shows a live subscription after the row has ended queues a gateway cancel. A Stripe checkout has no gateway reference until it is paid, so account erasure or an archived organization cannot cancel it earlier.

### `func linkPayment`

Stripe sends the payment intent of an invoice in a separate event, which can come before `invoice.paid`. For an hour an unknown invoice is an error, so Stripe retries. After that it is an invoice of another product on the same Stripe account.

### `func (Service) refresh`

The gateway's answer goes through the same path as a webhook, stamped with our clock. If our clock is ahead of the gateway, a webhook created in that gap is treated as old; the next event or sweep corrects it.

### `func (Service) Sweep`

Also confirms checkouts whose webhook was lost, when the gateway reference is known (Razorpay). Those get access, but no `subscription_payments` row.

`ponytail:` 200 rows of each kind per hour, oldest first. A row whose gateway call always fails keeps its access and its place. Page through them when there are more than 200 such rows.

## ending/ending.go

A small package without other imports from the app than `accounttier`, because `privacy` cannot import `subscriptions` or `jobs` (import cycle through the impersonation tests). For the same reason the job priority is the literal value of `jobs.PriorityHigh`.

### `func AccountTx`

Ends the live and unpaid subscriptions of one account. Used by account erasure and by archiving an organization. It sends no email: the account is erased, or its people are blocked.

## service.go

### `func (Service) Checkout`

The row exists before the gateway call and its id travels as metadata, so an event can be matched before the gateway reference is saved. Each gateway has its own price row; the row moves to the gateway being tried.

### `func (Service) Change`

A downgrade stores `pending_price_id` before the gateway call, because the webhook can arrive before the call returns.

## admin.go

### `func (Service) AddPrice`

The amount is read from the gateway, never typed, so the page cannot show a price the gateway does not charge. Two gateways must sell a plan at the same amount, or a fallback would change the price.
