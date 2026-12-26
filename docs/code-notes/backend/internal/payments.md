# backend/internal/payments

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## external_test.go

### `const hangTimeout, paise499`

₹499.00

### `func hangServer`

hangServer blocks until the client gives up (or the test ends).

### `func newRazorpay`

SDK takes whole seconds

### `func TestProvidersReturnErrorWhenUpstreamHangs`

The razorpay SDK's timeout is whole seconds (1s minimum), so the hang is
bounded by the client timeout itself; the assertion is on the error kind, not wall-clock time.

## handler.go

### `type PublicConfig`

PublicConfig is what a client needs before it can render a single price:
which currency every *_cents amount this deployment returns is denominated
in. PAYMENTS_CURRENCY is the one authority for that (course prices, coupon
amounts, and checkout totals are all in it), so it is served rather than
duplicated into the frontend's build — a second copy is a second thing to
get wrong, and it silently mislabels real money when it drifts.

### `func RegisterPublicRoutes`

RegisterPublicRoutes mounts the payments config endpoint. Public because the
anonymous course catalog (/api/public/courses) shows prices too, so the
formatting contract has to be readable without a session.

## provider.go

### `package`

Package payments defines the seam every payment gateway (Stripe, Razorpay,
or the local stub) implements, without the checkout/webhook orchestration
in the mentoring package ever needing to know which one is in use.

### `type CheckoutParams`

CheckoutParams describes a single purchase checkout request. The
caller has already computed AmountCents as the final, post-discount price
— providers never see or apply a discount themselves.

our purchases.id — carried through as gateway metadata/receipt so a webhook can be matched back to this purchase even before ProviderRef is known

### `type Checkout`

Checkout is what a provider hands back after creating a checkout session.
Exactly one of RedirectURL (a hosted checkout page, e.g. Stripe) or
ClientParams (fields a client-side SDK needs to open its own checkout UI,
e.g. Razorpay's Checkout.js) is populated, depending on the provider.

the gateway's own session/order id

hosted checkout URL; empty when the provider uses a client-side modal instead

client-side checkout params; nil when the provider redirects instead

### `type EventStatus`

EventStatus is the outcome ParseWebhook derived from a single gateway
event, normalized across providers.

### `const StatusIgnored, StatusSucceeded, StatusFailed, ...`

StatusIgnored means the event is real and correctly authenticated but
irrelevant to purchase confirmation (e.g. a subscription event on a
gateway also used for other products) — callers ack it and do nothing.

StatusRefunded means money went back to the buyer (refund or dispute
opened) — access granted by the purchase must be revoked.
Event.PaymentRef identifies the charge; Event.AmountCents is the amount
refunded, or 0 for a dispute (always treated as a full reversal).

### `type Event`

Event is a single normalized webhook delivery. ProviderRef matches the
Checkout.ProviderRef returned by CreateCheckout, letting the caller look up
the pending purchases row this event confirms or fails.

the gateway's own event id — the caller's dedup key (see payment_events.event_id)

the underlying charge/payment id (refund handle), distinct from ProviderRef (the session/order id)

### `type Provider`

Provider is implemented by every payment gateway integration. All methods
must be safe for concurrent use.

Name identifies the provider ("stripe", "razorpay", "stub") — this is
what's persisted in purchases.provider and payment_events.provider,
and what a checkout request's Provider field selects by.

CreateCheckout starts a real checkout with the gateway. It must be
idempotent per CheckoutParams.PurchaseID — retried calls with the same
PurchaseID must not create a second charge-able session.

ParseWebhook authenticates rawBody against h using the provider's own
signature scheme and returns the normalized Event it describes.
Implementations must verify the signature against rawBody exactly as
received — before any JSON decoding — since re-serializing a decoded
body does not reproduce the exact bytes the signature was computed
over. Returns ErrInvalidSignature if authentication fails.

Refund reverses a completed payment identified by paymentRef (the
Event.PaymentRef captured at confirmation, not the checkout
session/order id). amountCents is the full original amount — always a
full refund, never partial, since admin-triggered refunds only ever
undo a whole purchase (see mentoring.Service.Refund).

### `var ErrUnknownProvider, ErrInvalidSignature`

ErrUnknownProvider is returned by Registry.Get for a name with no
registered Provider.

ErrInvalidSignature is returned by ParseWebhook when the request's
signature does not authenticate against the provider's configured
secret — the caller must reject the request (401), never process it.

### `type Replayer`

Replayer is implemented by providers that can re-normalize a delivery they
authenticated earlier, from the body persisted in payment_events.payload.
It is how a platform operator re-runs an event that failed: signatures and
freshness windows were checked at receipt and cannot be checked again, so
this must only ever be fed a stored payload, never a request body.

ParseStored returns the normalized Event for rawBody; eventID is the
stored row's event_id.

## razorpay.go

### `type RazorpayProvider`

RazorpayProvider implements Provider against Razorpay Orders + Checkout.js
(a client-side modal, not a hosted redirect) confirmed via webhook.

### `func NewRazorpayProvider`

NewRazorpayProvider builds a RazorpayProvider. webhookSecret must be
non-empty — config.Load enforces this at startup whenever a Razorpay key
id is set.

### `func (RazorpayProvider) CreateCheckout`

Razorpay order amounts/currency are int/string via a generic map (the
Go SDK has no typed request struct); "receipt" is capped at 40 chars
by the API, so it carries a shortened id rather than the full UUID.

Razorpay's Create endpoint has no idempotency-key header in the Go
SDK, so double-submission protection for retries on our side comes
from mentoring.Service reusing a live pending purchase row, not from
gateway-side dedup here.

### `func (RazorpayProvider) Refund`

Refund reverses paymentRef (a Razorpay payment id, "pay_...") in full. The
Go SDK always sends "amount" in the refund request body (there is no
"omit for full refund" option like Stripe's), so amountCents — the
purchase's original AmountCents — must be passed through explicitly for
a full refund to actually be a full refund rather than a zero-amount one.

### `const razorpayWebhookTolerance`

razorpayWebhookTolerance bounds how old a signed webhook delivery may be
before it's rejected — mirrors Stripe's own DefaultTolerance (5 minutes).
A validly-signed payload has no expiry of its own otherwise, so without
this a captured payload+signature (leaked logs, a compromised
intermediary, anything short of the webhook secret itself) could be
replayed indefinitely; payment_events' UNIQUE(provider, event_id) already
makes a replay of an event we've SEEN a no-op, but this closes the gap for
any path that doesn't go through that dedup check first.

### `type razorpayWebhookPayload`

razorpayWebhookPayload covers only the fields this integration needs from
payment.captured / payment.failed deliveries — Razorpay's webhook bodies
carry many more fields depending on event type.

### `func (RazorpayProvider) ParseWebhook`

The #1 Razorpay integration bug: verifying against a body that's
already been through a JSON decoder upstream, which does not
reproduce the exact bytes the HMAC was computed over. rawBody here is
the untouched request body (see mentoring/handler_webhook.go) and this
verification happens before any json.Unmarshal call in this function.

A valid signature only proves the delivery is authentically from
Razorpay, not that it's fresh — reject anything outside the tolerance
window rather than trust a signature with no expiry of its own.

Razorpay sends X-Razorpay-Event-Id on most deliveries, but it is not
universally guaranteed across every webhook configuration — fall back
to a deterministic composite key so payment_events dedup still works
even when the header is absent, instead of silently losing dedup.

### `func (RazorpayProvider) ParseStored`

ParseStored re-normalizes a delivery payload already authenticated and
persisted at receipt (payment_events.payload), for an operator replay. There
is no signature or freshness check: the body never leaves our database, and
eventID is the stored row's own id.

### `func verifyRazorpaySignature`

verifyRazorpaySignature implements Razorpay's documented webhook signature
scheme: hex(HMAC-SHA256(rawBody, webhookSecret)), constant-time compared
against X-Razorpay-Signature.

## razorpay_test.go

### `func TestRazorpayParseWebhook_StaleTimestampRejected`

TestRazorpayParseWebhook_StaleTimestampRejected proves a validly-signed
but old payload is rejected — a signature has no expiry of its own, so a
captured payload+signature (leaked logs, a compromised intermediary — not
the webhook secret itself) must not be replayable indefinitely.

older than razorpayWebhookTolerance (5m)

### `func TestRazorpayParseWebhook_EventIDFallsBackToCompositeKey`

No X-Razorpay-Event-Id header — must fall back to a deterministic key.

## registry.go

### `type Registry`

Registry holds every Provider the running instance has credentials for,
keyed by name. This is the whole "plugin system" for adding a gateway
later: implement Provider, register it in FromConfig behind its own
optional env vars, done — no interface indirection beyond Provider itself.

### `func NewRegistry`

NewRegistry builds a Registry from an explicit provider list — used
directly by tests; production wiring goes through FromConfig.

### `func (Registry) Get`

Get returns the named provider, or the registry's default when name is
empty. Returns ErrUnknownProvider if name doesn't match any registered
provider (including when the registry is empty and name is "").

### `func (Registry) Names`

Names returns every registered provider name, for logging/diagnostics.

### `func FromConfig`

FromConfig registers Stripe when cfg.StripeSecretKey is set, Razorpay when
cfg.RazorpayKeyID is set, and the local StubProvider only when nothing else
is configured and cfg.Env is not "production" — a half-configured
production deployment must never silently fall back to a provider that
takes no real money. config.Load already enforces (fatally, at startup)
that a configured gateway also has its webhook secret set, so any provider
registered here is safe to receive real webhook traffic.

## stripe.go

`Refund` sends the idempotency key `refund-<payment intent>`, so a webhook retry that re-runs a refund (for example after the refund went through but the follow-up DB write failed) gets back the first refund, not a `charge_already_refunded` error that would retry forever. Stripe keeps keys for 24 hours, longer than the webhook retry window.

### `type StripeProvider`

StripeProvider implements Provider against Stripe Checkout (hosted page,
Mode: payment) confirmed via webhook. No card data ever reaches this
process — Checkout collects it directly on Stripe's page — only Stripe's
own session/payment-intent ids are persisted.

### `func NewStripeProvider`

NewStripeProvider builds a StripeProvider. webhookSecret must be non-empty
— config.Load enforces this at startup whenever a Stripe secret key is set.

### `func (StripeProvider) CreateCheckout`

Stripe rejects an explicitly-empty string for an optional param
("You passed an empty string for 'customer_email'…"), so this is set
only when the caller actually knows the address — otherwise Checkout
collects it on its own hosted page.

Our own retries (network timeout, redeploy mid-request) must not
create a second Stripe session for the same purchase — PurchaseID is
stable per pending purchases row, so it's a correct idempotency
key for this call specifically.

### `func (StripeProvider) ParseStored`

ParseStored re-normalizes a delivery payload already authenticated and
persisted at receipt (payment_events.payload), for an operator replay. There
is no signature check: the body never leaves our database.

### `func normalizeStripe`

Mode: payment with a card can complete with payment_status still
"unpaid" only in edge cases Checkout itself blocks: gate on it
explicitly rather than trusting the event type name alone —
async payment methods (bank debits) fire *completed* before funds
clear and only become "paid" on the separate async_payment_succeeded
event, so this check is what actually distinguishes the two.

### `func parseStripeReversal`

parseStripeReversal normalizes charge.refunded and charge.dispute.created.
A partial refund is ignored (access is only revoked for a full reversal).

### `func (StripeProvider) Refund`

Refund reverses paymentRef (a PaymentIntent id) in full. amountCents is
unused — Stripe refunds the PaymentIntent's whole captured amount when
Amount is left nil, which is exactly what an admin-triggered refund means.

### `func decodeCheckoutSession`

decodeCheckoutSession re-marshals the generic event.Data.Object map into a
typed CheckoutSession — stripe-go's Event type deliberately keeps this
field untyped since its shape depends on event.Type.

## stripe_test.go

### `func TestStripeParseWebhook_UnpaidSessionIsIgnored`

TestStripeParseWebhook_UnpaidSessionIsIgnored proves an async payment
method's "completed" event (session exists, but payment_status isn't
"paid" yet) is not mistaken for a confirmed purchase — the separate
async_payment_succeeded event is what actually confirms those.

### `func TestStripeParseWebhook_BadSignatureRejected`

The signature covers the original bytes, so flipping one must fail.

### `func TestStripeParseWebhook_DisputeIsFullReversal`

AmountCents 0 is the contract for "dispute, always a full reversal".

## stub_provider.go

### `type StubProvider`

StubProvider simulates a checkout with no external call and no signature
requirement — it exists so the whole checkout/webhook flow is curl-testable
offline (see docs verification section) and so CI never needs gateway
credentials. FromConfig never registers it when cfg.Env == "production".
The webhook body accepts an optional `payer_country`, mapped to
`Event.PayerCountry`, so the regional-pricing billing-country check can be tested.

### `func NewStubProvider`

NewStubProvider constructs a StubProvider.

### `func (StubProvider) CreateCheckout`

CreateCheckout returns SuccessURL as RedirectURL — there is no real
checkout page to visit, so a local dev client following the redirect lands
immediately on the return page (whose poll then waits for a webhook
delivery, exactly like the real flow, just triggered by hand via curl).

### `type stubWebhookBody`

stubWebhookBody is the plain, unsigned JSON body a local test posts to
/api/payments/webhooks/stub to simulate a gateway confirming or failing a
checkout — see the migration/verification docs for a curl example.

"succeeded" | "failed"

### `func (StubProvider) Refund`

Refund is a no-op — there is no external gateway to call, matching how
CreateCheckout/ParseWebhook simulate the flow without a real charge.

### `func (StubProvider) ParseStored`

ParseStored re-normalizes a persisted delivery for an operator replay; the
stub has no signature, so it is the same decode as ParseWebhook.

## routing.go

### `func (Registry) Candidates`

Returns the gateways to try, best first. Without rules the default gateway comes first and the other configured ones are its backup. A gateway asked for by name is tried first, but only if the rules allow it.

### `func TryCheckout`

Any error moves on to the next gateway. A gateway that timed out may still have created a checkout, but the buyer never sees it, so it cannot be paid.

## stripe_subscription.go

### `func (StripeProvider) ChangeSubscription`

An upgrade uses `error_if_incomplete`: if the card is declined, nothing changes.

### `func parseStripeInvoice`

A trial starts with a paid invoice of 0, which must not count as paying. A failed invoice for a plan change must not make the running plan past due. The subscription id moved to `parent.subscription_details` in Stripe's 2025 API; webhook endpoints can still send the older shape, so both are read. The same goes for the period on the subscription.

## razorpay_subscription.go

### `const razorpayMonthlyCycles, razorpayYearlyCycles`

Razorpay needs a fixed number of charges. Both mean 10 years.

### `func (RazorpayProvider) CancelSubscription`

There is no cycle to wait for during a trial, so a trial is cancelled at once.
