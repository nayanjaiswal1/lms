# backend/internal/platformstaff

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## staff.go

### `package`

Package platformstaff lets the platform owner (users.platform_role =
'super_admin') appoint and remove platform admins: limited staff who review
orgs and approve org change requests but hold no tenant content access.

### `type Member`

Member is one platform staff row.

### `func (Router) RegisterPlatformRoutes`

RegisterPlatformRoutes mounts the owner-only staff management endpoints.
Caller must already be inside an authenticated group (RequireAuth + RequireCSRF).

### `func (Router) lookup`

lookup resolves one exact (case-insensitive) email to an account, so the
owner can pick a person to appoint without copying a user ID. Exact match
only: it must not turn into a way to browse accounts.

### `func (Router) SetRole`

SetRole moves targetID between 'user' and 'platform_admin'. The row is
locked, the change and its audit record commit together, and session_version
is bumped so live sessions drop: a demoted admin loses access at once, and a
promoted one signs in again and is held to mandatory MFA.
