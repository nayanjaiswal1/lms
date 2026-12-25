# backend/internal/platformorgs

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## routes.go

### `var validStatuses`

validStatuses are the org statuses the list may filter on.

### `type Router`

Router mounts the owner-only org management endpoints.

### `func (Router) RegisterPlatformRoutes`

RegisterPlatformRoutes mounts the endpoints. Caller must already be inside an
authenticated group (RequireAuth + RequireCSRF).

### `func target`

target validates the {orgID} path segment and the caller's claims.

### `func reasonBody`

reasonBody decodes {"reason": "..."} and enforces the length cap.

## service.go

### `package`

Package platformorgs is the platform owner's cross-tenant view of
organizations: list, detail and the lifecycle actions no single org can do
for itself (suspend/restore, transfer ownership, soft-delete with a grace
period).

Every mutation is super_admin-only and writes its platform_audit_logs row in
the same transaction as the change (platformaudit.Record). Suspending or
deleting an org never removes data: members, courses and progress stay and
the org is only blocked at the request gate (middleware.RequireActiveOrg,
RequireOrgMember) until it is restored.

### `const actionSuspended, actionRestored, actionTransferred, ...`

DeletionGrace is how long a deleted org stays restorable.

The detail page's member list is a support view, not an export.

ActiveWindow is the look-back for "active learners" in the usage summary.

### `const statusActive, statusSuspended, statusArchived`

Org statuses this package reads and writes (mirrors orgs.Status*).

### `type Service`

Service holds the dependencies of every action.

### `type ListFilter`

ListFilter narrows the org list. Zero values mean "any".

name, slug or exact id

### `type Summary`

Summary is one row of the org list.

### `func (Service) List`

List pages orgs newest first.

### `type Detail`

Detail is everything the org page shows.

### `type Usage`

Usage is the summary block: counts only, no per-learner data.

### `type Member`

Member is a read-only membership row.

### `func (Service) Get`

Get loads one org's detail.

### `func lockOrg`

lockOrg locks the org row for the rest of the transaction.

### `func (Service) inTx`

inTx runs fn in a transaction with the org locked; the audit row fn writes
commits or rolls back with the change.

### `func hold`

hold moves the org to status (suspended or archived), remembering what to
restore to. A suspended org that is then deleted keeps its original
restore target.

### `func (Service) Suspend`

Suspend blocks every member of the org. Re-suspending is a no-op.

### `func (Service) Restore`

Restore lifts a suspension or cancels a pending deletion, returning the org
to the status it had before. Restoring an active org is a no-op.

### `func (Service) ScheduleDeletion`

ScheduleDeletion soft-deletes the org: it is archived (blocked, data kept)
and stays restorable until the returned time. Re-deleting is a no-op that
keeps the original deadline.

Its subscription ends in the same transaction (`ending.AccountTx`), because a
blocked organization has nobody who could cancel it. Suspend leaves billing
alone, since it is temporary.

This locks the org row, then the subscription; a webhook locks them the other
way round. If both run at once Postgres rolls one back: the gateway resends the
webhook, and deleting again is safe.

ponytail: nothing purges the rows when the grace ends; the org stays
archived and restorable. Ceiling: add a sweep over idx_organizations_delete_after
once a data-erasure policy for tenant content exists.

### `func (Service) TransferOwnership`

TransferOwnership makes newOwnerID the owner and demotes every other owner
to admin, so the org keeps exactly one owner and never zero (the last-owner
trigger would refuse that). The new owner must be an active member.

Promote first so the org is never ownerless mid-transaction.

The org's own audit trail shows the change to its admins too.

## service_db_test.go

### `func TestLifecycle`

Suspend, restore and delete move the org between statuses without touching
members, remember what to restore to, and each real change writes one audit row.

Onboarding org: suspend remembers it, restore returns to it; a repeat suspend is a no-op.

active already: no-op

Delete from a suspended org keeps the original restore target and a fixed deadline.

### `func TestTransferOwnership`

A held org cannot change hands.

### `func TestSuspendedOrgIsolation`

A suspended or deleted org is blocked for its members on both gates, while
the same user in another org and members of other orgs are untouched.
