# backend/internal/platformpayments

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## routes.go

### `type Router`

Router mounts the owner-only payments endpoints.

### `func (Router) RegisterPlatformRoutes`

RegisterPlatformRoutes mounts the endpoints. Caller must already be inside an
authenticated group (RequireAuth + RequireCSRF). Super-admin only: refunds
move money and replays re-run webhook side effects.

## service.go

### `package`

Package platformpayments is the platform owner's cross-tenant view of money:
purchase search with each purchase's webhook history, gateway events that
failed or were delivered twice (with a safe replay), refunds, and revenue by
day or week.

Amounts are the currency's minor unit (INR paise) in *_cents fields, exactly
as stored; nothing here converts them. Refund and replay reuse the existing
services (mentoring.Service.Refund, sessions.Service.RefundPack,
mentoring.Service.ReplayEvent), so their idempotency and guarded state
transitions are the ones the org-level flows already rely on. Every mutation
writes platform_audit_logs.

### `type Refunder`

Refunder is the org-scoped refund of one product, run for the purchase's own org.

### `type RefundFunc`

RefundFunc adapts a method with another name (sessions.Service.RefundPack) to Refunder.

### `type Replayer`

Replayer re-runs a stored gateway event and reports the error it was left
with ("" when applied).

### `type Service`

Service reads cross-org payment data and drives refunds and replays.

notReplayable reports whether a Replayer error means "nothing to replay".

### `func New`

New wires the service. notReplayable classifies the replayer's sentinel so
this package need not import mentoring.

### `type PurchaseFilter`

PurchaseFilter narrows the purchase list. Zero values mean "any".

user email, purchase id, user id, provider ref or payment ref

### `type Purchase`

Purchase is one row of the purchase list.

### `func (Service) ListPurchases`

ListPurchases pages purchases newest first. A search that parses as a uuid
matches the purchase or the user id; anything else matches the user's exact
email (stored lowercase) or the gateway's order/payment reference. Every
branch is an equality lookup on an indexed column.

### `type Event`

Event is one gateway delivery as the support view shows it.

Replayable is true while the event is unprocessed or ended with an error.

### `type PurchaseDetail`

PurchaseDetail is a purchase with its webhook history, oldest first.

### `func (Service) GetPurchase`

GetPurchase loads one purchase and every gateway event that touched it: those
already linked to it, and those carrying its checkout reference (a failed
event is not linked yet).

### `const EventsFailed, EventsDuplicate, EventsAll`

Event list filters.

### `const inFlight`

inFlight is how long a fresh, still-unprocessed delivery is left alone
before it counts as failed: the live handler is probably still running.

### `func (Service) ListEvents`

ListEvents pages gateway events newest first. "failed" is every event that
ended with an error or never finished; "duplicate" is every event the
gateway delivered more than once.

### `type RefundResult`

RefundResult is what a refund call reports.

AlreadyRefunded is true when the purchase was refunded before this call,
so no gateway call was made.

### `func (Service) Refund`

Refund reverses a completed purchase through the same service the org-level
refund route uses. It is idempotent: an already refunded purchase returns
without touching the gateway, and a 'refunding' one (a crash or gateway error
mid-way) is retried. The intent is audited before the gateway is called, the
outcome after, so a crash between them still leaves a trace.

### `type ReplayResult`

ReplayResult is the outcome of re-running a stored event.

Error is what the event is left with; empty means it applied.

### `func (Service) Replay`

Replay re-runs a failed or unfinished gateway event from its stored payload.
See mentoring.Service.ReplayEvent for why that cannot double-apply.

### `const ByDay, ByWeek`

Revenue granularities.

### `type RevenuePoint`

RevenuePoint is one bucket of revenue in one currency. Buckets are UTC
calendar days, or ISO weeks starting Monday.

### `func (Service) Revenue`

Revenue sums sales (purchases that reached 'completed', by when they did) and
refunds (by when they were refunded) for the last days days, newest first.
Each credit note counts on the day it was issued, so partial refunds are included.
What credit notes do not cover on a refunded purchase (sold before invoices
existed) counts on refunded_at.
A purchase refunded in a later bucket than it was sold in lowers that later
bucket's net, matching when the money actually moved.

## service_db_test.go

### `func (fakeRefunder) Refund`

Refund stands in for the org-level services: it moves the purchase to refunded like they do.

### `func (fixture) purchase`

purchase inserts a pack-less, course-less purchase (both are nullable).

### `func TestListPurchasesSearch`

Search finds a purchase by email, purchase id, provider order id or payment id, and nothing else.

### `func TestRefund`

A refund calls the gateway once, audits intent and outcome, and a repeat is a no-op.

A gateway failure leaves the purchase refundable and is reported, not swallowed.

### `func TestRevenue`

Sales count on the day they completed, refunds on the day they were refunded;
net is gross minus refunds, in paise.

Newest first: the refund day, then the sale day.

### `func TestListEvents`

Failed and duplicated events are listed; an event applied cleanly once is not.
