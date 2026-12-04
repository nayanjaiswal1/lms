# backend/internal/platformusers

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## erased.go

### `type ErasedAccount`

ErasedAccount is one account that asked for deletion. Erasure runs at once
(privacy.AnonymizeAndDeletePII), so there is no pending window: the name and
email are already scrubbed and only the id and the erasure time remain.

### `func (Service) ListErased`

ListErased pages the erased accounts, newest first.

## routes.go

### `type Router`

Router mounts the owner-only user support endpoints.

### `func (Router) RegisterPlatformRoutes`

RegisterPlatformRoutes mounts the endpoints. Caller must already be inside an
authenticated group (RequireAuth + RequireCSRF).

### `func target`

target validates the {userID} path segment and the caller's claims.

### `func (Router) act`

act adapts a body-less action to a handler.

## service.go

### `package`

Package platformusers is the platform owner's cross-org view of one account:
its memberships, MFA, passkeys, plan history and sign-in trail, plus the
support actions that cannot be done inside any single org (global suspend,
MFA reset, force sign-out, resend verification).

Every mutation is super_admin-only and writes its platform_audit_logs row in
the same transaction as the change (platformaudit.Record).

### `const actionSuspended, actionRestored, actionMFAReset, ...`

Lists on the detail page are bounded: it is a support view, not an export.

### `type Service`

Service holds the dependencies of every action.

### `func New`

New builds the service. cache may be nil (no live-session cache to flush).

### `type Detail`

Detail is everything the support page shows about one account.

### `func (Service) Get`

Get loads the detail of one account.

### `func lockTarget`

lockTarget locks the target row and refuses the actor's own account and any
platform owner: one owner must not be able to strip another's MFA or sessions.

### `func (Service) SetStatus`

SetStatus suspends or restores the account in every org: sessions end at
once and no new one can start. Re-applying the current status does nothing.

### `func (Service) ResetMFA`

ResetMFA removes the authenticator app and its recovery codes. Passkeys are
left in place: they are removed one by one (RemovePasskey).

recovery codes cascade

### `func (Service) RemovePasskey`

RemovePasskey deletes one passkey of the account.

### `func (Service) RevokeSessions`

RevokeSessions signs the account out everywhere.

### `func (Service) ResendVerification`

ResendVerification queues a fresh verification email for an unverified,
active account.

### `func (Service) inTx`

inTx runs fn in a transaction after locking the target; the audit row fn
writes commits or rolls back with the change.

## service_db_test.go

### `func TestSupportActions`

Self and other owners are off limits for every action.

Suspend ends sessions (version bump + refresh tokens), restore is audited; a repeat is a no-op.

MFA reset needs MFA, removes recovery codes with it, and leaves passkeys.

Verification is queued once as a job + token, only for unverified accounts.

### `func TestRoutesAreOwnerOnly`

Staff who are not the owner must not reach any of the support endpoints.
