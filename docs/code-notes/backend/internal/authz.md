# backend/internal/authz

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## admin_rbac_db_test.go

### `func TestAdminService_RBACWritesOutrankAndLastOwner`

An org admin must not strip the owner's RBAC role, and the last owner cannot
lose tenant_admin even by their own hand.

### `func TestAdminService_AdminGrantsAreOwnerOnly`

An admin must not mint another admin through RBAC: assigning tenant_admin,
a custom role carrying owner-only permissions, or org_owner needs an owner.

### `func TestAdminService_GrantRequiresHeldPermission`

A grantor must hold every permission it hands out.

owner here holds only the member role, not admin.manage_members.

### `func TestRBACRead_ViewMembersSeesRoleNamesOnly`

A mentor (view_members only) may fetch role ids and names for the Users page
filter but not the permission catalogue or full role records; an admin gets both.

## admin_repo.go

### `type AdminRepo`

AdminRepo handles RBAC administration queries: permissions, roles, and
user-role assignments.

### `func NewAdminRepo`

NewAdminRepo constructs an AdminRepo backed by the given connection pool.

### `func (AdminRepo) ListPermissions`

─── Permission queries ───────────────────────────────────────────────────────

ListPermissions returns a filtered, paginated list of permissions and the
total count of matching rows.

### `func (AdminRepo) GetPermissionsByIDs`

GetPermissionsByIDs fetches permissions whose IDs are in the given slice.
Returns an error if any ID is not a valid UUID string.

### `func (AdminRepo) ListRoles`

─── Role queries ─────────────────────────────────────────────────────────────

ListRoles returns a filtered, paginated list of roles visible to the given
org (own org's roles + all system roles) plus the total matching count.

$1

### `func (AdminRepo) GetRole`

GetRole fetches a single role by ID. Returns nil, nil when not found.

### `func (AdminRepo) CreateRole`

CreateRole inserts a new org-scoped role and returns it.

### `func (AdminRepo) UpdateRole`

UpdateRole modifies the mutable fields of a non-system, editable role.
It uses SELECT FOR UPDATE inside a transaction to prevent races.

Build SET clause for only non-nil fields.

### `func (AdminRepo) DisableRole`

DisableRole sets is_active=false on an org-owned, non-system, editable role.

### `func (AdminRepo) EnableRole`

EnableRole sets is_active=true on an org-owned, non-system, editable role.

### `func (AdminRepo) GetRolePermissions`

GetRolePermissions returns all active permissions attached to roleID.

### `func (AdminRepo) SetRolePermissions`

SetRolePermissions replaces the full permission set for a role inside a
single transaction. The role must be non-system, editable, and belong to
orgID.

### `func (AdminRepo) ListUsers`

─── User queries ─────────────────────────────────────────────────────────────

ListUsers returns a filtered, paginated list of the org's members (from
org_members joined with users), each annotated with how many RBAC roles
they currently hold within the org, plus the total matching count.

$1

### `func (AdminRepo) GetUser`

GetUser returns a single tenant member by user ID, in the same shape as
ListUsers, for the user detail page. Returns pgx.ErrNoRows if the user
isn't a member of orgID.

### `func (AdminRepo) GetUserRoles`

─── User-role queries ────────────────────────────────────────────────────────

GetUserRoles returns all active roles held by userID within orgID.

### `type rowQuerier`

rowQuerier is the subset of *pgxpool.Pool and pgx.Tx that
requireOrgMembership needs, so the same check can run inside or outside an
existing transaction.

### `func requireOrgMembership`

requireOrgMembership returns a "not found"-style error unless userID is an
active member of orgID. Every admin write that scopes a mutation to a
tenant (assigning a role, granting a permission override, locking an
account) must call this before writing — otherwise a tenant admin could
target any platform user by ID, not just members of their own org, since
the underlying UPDATE/INSERT has no org-membership join of its own.

### `func (AdminRepo) AssignRole`

AssignRole grants roleID to userID within orgID. The role must be a
system role or belong to orgID. Duplicate assignments are silently ignored.

userID must already be an active member of orgID: without this check a
tenant admin could write a user_roles row — scoped to their own org — for
any platform user, including one who has never belonged to that org.

Verify the role is accessible to this org.

### `func (AdminRepo) RevokeRole`

RevokeRole removes roleID from userID within orgID. Returns a descriptive
error when the assignment does not exist.

### `func (AdminRepo) AnyOwnerOnly`

AnyOwnerOnly reports whether any of codes is flagged permissions.owner_only.

### `func (AdminRepo) CountOtherOwnersWithRole`

CountOtherOwnersWithRole counts active owners of orgID, other than
excludeUserID, who hold roleID.

### `func (AdminRepo) GetUserPermissionOverrides`

─── User-permission-override queries ──────────────────────────────────────────

GetUserPermissionOverrides returns permissions granted directly to userID
within orgID, bypassing roles.

### `func (AdminRepo) GrantUserPermission`

GrantUserPermission grants permissionID directly to userID within orgID,
bypassing roles. Duplicate grants are silently ignored.

userID must already be an active member of orgID — see requireOrgMembership.

### `func (AdminRepo) RevokeUserPermission`

RevokeUserPermission removes a direct permission grant from userID within
orgID. Returns a descriptive error when the grant does not exist.

### `func scanPermissions`

─── scan helpers ─────────────────────────────────────────────────────────────

### `func scanRole`

scanRole scans a single role from a pgx.Row (QueryRow result).

### `func scanRoleColumns`

scanRoleColumns scans a role from a row in a multi-row result set.

### `func (AdminRepo) SetUserStatus`

─── Account status ───────────────────────────────────────────────────────────

SetUserStatus locks or restores a platform account, returning the status it
held before the change.

The session_version bump is what makes a lock take effect immediately: every
access token the user holds asserts the old version, so RequireAuth rejects
them on their next request rather than at token expiry. Sign-in and refresh
read status directly and refuse a locked account, so no new token can be
minted either. Both writes are one statement so an account can never be left
locked with live sessions.

reason is stored only for a lock; restoring to active clears it.

orgID must be the caller's tenant, and userID must already be an active
member of it — see requireOrgMembership. Without this, a tenant admin
could suspend or restore any platform account by ID, including one that
has never belonged to their org.

### `func (AdminRepo) SetAccountStatus`

SetAccountStatus is SetUserStatus for platform staff: no org membership is
required. onChange, when set, runs inside the same transaction after the
status was written and its sessions were revoked, with the previous status,
so the caller can write its audit row atomically; an error rolls everything
back. It runs even when the status did not change.

### `var ErrOutranked`

ErrOutranked is returned when a tenant admin tries to act on a member who is
at or above their own org role.

### `func (AdminRepo) IsSuperAdmin`

IsSuperAdmin reports whether userID is a platform super_admin.

### `func (AdminRepo) SetMemberStatus`

SetMemberStatus suspends or restores userID's membership of orgID only: the
account itself, and every other org the user belongs to, are untouched. A
tenant admin may act only on members strictly below their own org role. The
user's session_version is bumped on a real change so live tokens re-check
membership on their next request. Returns the previous membership status
("active" or "suspended").

### `func (AdminRepo) setUserStatus`

setUserStatus holds the shared read-then-write transaction for
SetUserStatus. guard, when non-nil, runs inside
the transaction before the status is read/written and can abort the
whole operation by returning an error.

Read-then-write inside one transaction, rather than a single statement that
leans on PostgreSQL's rule that SET right-hand sides see pre-update values.
The one-liner works, but "did session_version go up?" then depends on
evaluation-order trivia; here it is answerable by reading the code. The
SELECT ... FOR UPDATE serialises two admins acting on the same account.

session_version only moves on a real change, so re-applying the status a
user already has does not sign them out for nothing.

Suspending must end refresh tokens too, otherwise restoring the account
would revive sessions from before the suspension.

## admin_service.go

### `var ErrNotHeld`

ErrNotHeld is returned when an actor tries to hand out a permission they do
not hold themselves.

### `var ErrLastOwner`

ErrLastOwner is returned when a revoke would strip tenant_admin from the
organization's only remaining owner.

### `var ErrOwnerOnly`

ErrOwnerOnly is returned when a non-owner tries to hand out administrative
power (any admin.manage_* permission, or the org_owner role). It mirrors the
member-label rule that only an owner can make another admin.

### `func (AdminService) requireOwnerForAdminGrant`

requireOwnerForAdminGrant refuses unless the actor is an owner when any of
codes is flagged permissions.owner_only. Without it an admin could assign
tenant_admin (or a custom role/override carrying those codes) to a lower
member and mint a peer admin, which the member-label path forbids.

### `func (AdminService) requireNotOwnerRole`

requireNotOwnerRole refuses RBAC writes on the org_owner system role: it
follows the member label (authz/sysrole) and nothing else.

### `func (AdminService) requireOutranks`

requireOutranks mirrors orgs.outranks for RBAC writes: owners may act on
anyone, everyone else only on members strictly below their own org role.
Acting on oneself is allowed (the grant checks below still bound it).

not an active member: the repo reports "user not found"

### `func outranks`

outranks reports whether an actor with actorRole may manage a member holding
targetRole: owners manage anyone, everyone else only strictly lower ranks.

### `func grantableOrgRoles`

grantableOrgRoles lists the org_members.role labels an actor may assign:
every label for an owner, otherwise only labels strictly below their own.

### `func (AdminService) requireHolds`

requireHolds refuses unless the actor's effective permissions include every
code, so nobody can mint access above their own.

### `type AdminService`

AdminService wraps AdminRepo with audit logging and cache invalidation.
Every mutation writes an audit entry and busts the permission cache for
affected users before returning.

### `func NewAdminService`

NewAdminService constructs an AdminService. sessions is used to drop a user's
cached session_version the moment their account status changes, so a lock
takes effect on the next request instead of at the end of the cache TTL.

### `func (AdminService) audit`

─── Role management ──────────────────────────────────────────────────────────

audit appends an audit row. The mutation it describes has already been
applied, so a failure is logged (never silently dropped) rather than failing
the request.

One retry rides out a transient pool or connection blip.

### `func (AdminService) CreateRole`

CreateRole creates a tenant-scoped role, writes an audit entry, and returns
the new role.

### `func (AdminService) UpdateRole`

UpdateRole modifies a tenant-owned role, writes an audit diff, and
invalidates the permission cache for every user holding the role.

### `func (AdminService) DisableRole`

DisableRole soft-deletes a role (sets is_active=false), writes an audit
entry, and invalidates the permission cache for affected users.

### `func (AdminService) EnableRole`

EnableRole re-activates a previously disabled role, writes an audit entry,
and invalidates the permission cache for affected users.

### `func (AdminService) SetRolePermissions`

SetRolePermissions replaces the full permission set for a role in one
atomic operation, writes an audit diff, and invalidates affected caches.

### `func (AdminService) AssignRole`

─── User-role management ─────────────────────────────────────────────────────

AssignRole grants a role to a user within the caller's tenant, audits the
action, and invalidates the user's permission cache.

### `func (AdminService) RevokeRole`

RevokeRole removes a role from a user, audits the action, and invalidates
the user's permission cache.

### `func (AdminService) GrantUserPermission`

─── User-permission-override management ──────────────────────────────────────

GrantUserPermission grants a permission directly to a user within the
caller's tenant, bypassing roles, audits the action, and invalidates the
user's permission cache.

### `func (AdminService) RevokeUserPermission`

RevokeUserPermission removes a direct permission grant from a user, audits
the action, and invalidates the user's permission cache.

### `func ValidUserStatus`

─── Account status ───────────────────────────────────────────────────────────

ValidUserStatus reports whether s is one of the statuses users.status accepts.

### `func (AdminService) SetUserStatus`

SetUserStatus changes a user's status, audits the change, and drops the
target's cached session_version so live tokens are rejected on the next
request rather than at the end of the cache TTL. A platform super_admin
locks or restores the global account; a tenant admin suspends or restores
only the user's membership of their own org, and only for members ranked
below them.

Refuses to act on the actor's own account: an admin locking themselves out
mid-session is never the intent, and undoing it needs another admin.

Only a platform super_admin may change the global account status; a
tenant admin's suspension is scoped to their own org's membership so it
cannot lock a user out of other orgs.

no-op; nothing to audit or invalidate

### `func (AdminService) logCacheFlush`

logCacheFlush records a failed permission-cache flush. The DB change has
already committed by the time it runs, so the request still succeeds; the
stale entry lives at most cacheTTL.

### `func (AdminService) requireNotLastOwnerAdmin`

requireNotLastOwnerAdmin refuses to strip the tenant_admin system role from
an owner when no other active owner would still hold it, which would leave
the organization without anyone able to administer RBAC.

## audit_repo.go

### `type AuditRepo`

AuditRepo handles all audit_logs persistence against PostgreSQL.

### `func NewAuditRepo`

NewAuditRepo constructs an AuditRepo backed by the given connection pool.

### `func (AuditRepo) Write`

Write inserts a single row into audit_logs. entityID is stored as target_id
when it is a valid UUID; otherwise target_id is left NULL and the original
value is preserved under "original_entity_id" in after_state (mirrors
002_merge_audit_logs.sql's handling of compound IDs like "userID/roleID").

### `func (AuditRepo) List`

List returns a page of audit_logs rows matching params plus the total count of
matching rows. Limit is clamped to [1, 100]; default is 20 when zero.

Build WHERE clause dynamically.
org_id filter is always applied (even if empty string the caller scopes it).

$1

Cast to text so non-UUID (compound) entity IDs still compare cleanly.

Membership changes are logged against org_members.id, not the user id.

### `func (AuditRepo) ListSecurityEvents`

ListSecurityEvents returns the newest auth_events rows for one user. The
table has no org column, so callers must first confirm the user belongs to
the org they are reading for.

### `func uuidToString`

uuidToString converts a pgtype.UUID to its string representation.

## audit_repo_db_test.go

### `func TestAuditRepoList_OrgNameAndIP`

List surfaces the org name and the recorded client IP (written by the orgs
domain's audit writer) for the unified audit page, and leaves ip_address
null for rows written without one.

### `func TestAuditRepoList_SubjectID`

SubjectID returns what was done to a user (directly or through their
membership row) and what they did, and nothing about other users.

## cache.go

### `type Cache`

Cache wraps Redis for permission-code caching and pub/sub invalidation.

### `func NewCache`

NewCache constructs a Cache backed by the given Redis client.

### `func cacheKey`

cacheKey returns the Redis key for a (tenantID, userID) pair.

### `func (Cache) Get`

Get returns the cached permission codes for the given user+tenant.
Returns nil, nil on a cache miss so callers can distinguish miss from error.

### `func (Cache) Set`

Set stores the permission codes for the given user+tenant with cacheTTL expiry.

### `func (Cache) Invalidate`

Invalidate deletes the cached entry for the given user+tenant and publishes
an invalidation message to invalidateChannel so other replicas can drop their
local state if applicable.

## effective_permissions_db_test.go

### `func TestOrgPermissionHolders`

TestOrgPermissionHolders covers the effective_permissions filters: only
active members, only active roles, and direct overrides count; other orgs
never leak in.

Per-user resolution reads the same view.

## handler.go

### `type Handler`

Handler holds all RBAC sub-services and exposes HTTP handlers.

### `func New`

New wires up the complete RBAC dependency graph from a pool and Redis client.

### `func (Handler) Service`

Service exposes the underlying permission-resolution Service so other
packages (e.g. mentoring, for its mentoring.assign_tickets /
mentoring.manage_reports guards) can wire authz.RequirePermission without
this package constructing their routers itself.

### `func (Handler) getClaims`

─── Shared helpers ───────────────────────────────────────────────────────────

## handler_admin.go

### `func (Handler) HandleListPermissions`

─── Permissions ──────────────────────────────────────────────────────────────

HandleListPermissions returns a paginated list of all platform permissions.

GET /api/admin/rbac/permissions?module=courses&active=true&limit=20&offset=0

### `type roleChoice`

─── Roles ────────────────────────────────────────────────────────────────────

roleChoice is what a view_members-only caller gets for a role: enough for
the Users page role filter, without descriptions or editability flags.

### `func (Handler) HandleListRoles`

HandleListRoles returns roles visible to the caller's tenant (own roles +
all system roles). Callers holding only admin.view_members get role ids and
names; the full role records need manage_roles or manage_permissions.

GET /api/admin/rbac/roles?search=admin&active=true&limit=20&offset=0

### `func (Handler) HandleCreateRole`

HandleCreateRole creates a new tenant-owned role.

POST /api/admin/rbac/roles

### `func (Handler) HandleGetRole`

HandleGetRole returns a single role by ID, provided it is accessible to the
caller's tenant (system role or owned by the tenant).

GET /api/admin/rbac/roles/{roleID}

Identical 404 regardless of whether the role exists — prevents probing.

### `func (Handler) HandleUpdateRole`

HandleUpdateRole updates the name/description of a tenant-owned role.

PUT /api/admin/rbac/roles/{roleID}

### `func (Handler) HandleDisableRole`

HandleDisableRole soft-deletes a role by setting is_active=false.

DELETE /api/admin/rbac/roles/{roleID}

### `func (Handler) HandleEnableRole`

HandleEnableRole re-activates a previously disabled role.

POST /api/admin/rbac/roles/{roleID}/enable

### `func (Handler) HandleGetRolePermissions`

HandleGetRolePermissions lists the permissions attached to a role.

GET /api/admin/rbac/roles/{roleID}/permissions

Verify accessibility before returning permission data.

### `func (Handler) HandleSetRolePermissions`

HandleSetRolePermissions replaces the full permission set for a role.

PUT /api/admin/rbac/roles/{roleID}/permissions

### `func (Handler) HandleListUsers`

─── Users ────────────────────────────────────────────────────────────────────

HandleListUsers returns the caller's tenant members, each annotated with
their assigned RBAC role count.

GET /api/admin/rbac/users?search=jane&limit=20&offset=0

### `func (Handler) HandleGetUser`

HandleGetUser returns a single tenant member for the user detail page.

GET /api/admin/rbac/users/{userID}

### `func (Handler) HandleGetUserRoles`

─── User-role management ─────────────────────────────────────────────────────

HandleGetUserRoles lists roles held by a user within the caller's tenant.

GET /api/admin/rbac/users/{userID}/roles

### `func (Handler) HandleAssignRole`

HandleAssignRole grants a role to a user within the caller's tenant.

POST /api/admin/rbac/users/{userID}/roles

Covers both "role not found or inactive" and "user not found
in this organization" — the error text already distinguishes
them for the caller.

### `func (Handler) HandleRevokeRole`

HandleRevokeRole removes a role from a user within the caller's tenant.

DELETE /api/admin/rbac/users/{userID}/roles/{roleID}

### `func (Handler) HandleGetUserPermissions`

HandleGetUserPermissions returns the effective permission codes for any user
within the caller's tenant. Used by the admin effective-permissions viewer.

GET /api/admin/rbac/users/{userID}/permissions

### `func (Handler) HandleGetUserPermissionOverrides`

─── User-permission-override management ──────────────────────────────────────

HandleGetUserPermissionOverrides lists permissions granted directly to a
user within the caller's tenant, bypassing roles.

GET /api/admin/rbac/users/{userID}/permission-overrides

### `func (Handler) HandleGrantUserPermission`

HandleGrantUserPermission grants a permission directly to a user within
the caller's tenant, bypassing roles.

POST /api/admin/rbac/users/{userID}/permission-overrides

Covers both "permission not found" and "user not found in
this organization" — the error text already distinguishes
them for the caller.

### `func (Handler) HandleRevokeUserPermission`

HandleRevokeUserPermission removes a direct permission grant from a user
within the caller's tenant.

DELETE /api/admin/rbac/users/{userID}/permission-overrides/{permissionID}

### `func (Handler) HandleSetUserStatus`

─── Account status ───────────────────────────────────────────────────────────

HandleSetUserStatus locks or restores a platform account.

This is the only writer of users.status, and the lock is real rather than
cosmetic: every sign-in path refuses a non-active account and the
session_version bump retires tokens already issued.

PATCH /api/admin/rbac/users/{userID}/status

### `func (Handler) HandleListAudit`

─── Audit log ────────────────────────────────────────────────────────────────

HandleListAudit returns a paginated audit log scoped to the caller's tenant.

GET /api/admin/rbac/audit?entity_type=role&entity_id=xxx&subject_id=<user>&limit=20&offset=0

### `func (Handler) HandleListUserSecurityEvents`

HandleListUserSecurityEvents returns a member's sign-in and account-security
trail (logins, failures, password/MFA/passkey changes, session revocations).

GET /api/admin/rbac/users/{userID}/security-events?limit=25

### `func roleAccessible`

─── Internal helpers ─────────────────────────────────────────────────────────

roleAccessible returns true if a role is visible to the given org:
system roles are always accessible; org-owned roles only if they match.

### `func isNotFound`

isNotFound checks whether an AdminService error describes a missing entity.

### `func isForbidden`

isForbidden checks whether an AdminService error describes an authorization failure.

### `func isValidationError`

isValidationError checks whether an error is a user-input validation failure.

## handler_me.go

### `func (Handler) HandleGetMyPermissions`

HandleGetMyPermissions returns the full set of permission codes for the
authenticated user within their current tenant.

GET /api/me/permissions

Wiki and Workspaces are invite-only: an active or invited project member
sees both even though their role does not carry the codes.

### `func withCodes`

withCodes returns codes plus any of extra it lacks, without mutating the
(possibly cached) input slice.

## middleware.go

### `type permCheck`

permCheck is HasAllPermissions or HasAnyPermission.

### `func RequirePermission`

RequirePermission returns middleware that allows the request only when the
authenticated user holds ALL of the given permission codes in their JWT org
and, when RequireOrgMember resolved a different org earlier in the chain,
in that org too.
Responds 401 if no claims are present, 403 if a required code is missing,
and 500 on an unexpected service error.

### `func RequireAnyPermission`

RequireAnyPermission is RequirePermission's at-least-one-of variant: each
checked org must grant at least one of codes.

### `func RequireOrgCtxPermission`

RequireOrgCtxPermission is for routes whose handlers act only on the org
RequireOrgMember resolved ({id} URL param or X-Org-Id), never on the JWT
org — e.g. /api/orgs/{id}/... settings. The caller must hold code in that
org; their JWT org is irrelevant. Must be chained after RequireOrgMember.

### `func guard`

When RequireOrgMember resolved a different org (URL {id} or
X-Org-Id), handlers may act on that org, so the permission must
hold there as well; otherwise an admin of org A could operate on
org B where they hold less.

## middleware_test.go

### `func TestPermissionMiddlewareUnauthenticatedIs401`

Unauthenticated requests must be rejected before the service (nil here) is
ever consulted.

### `func seedMember`

seedMember inserts userID into orgID with an org_members label and grants
the named system roles there.

### `func newDBService`

newDBService builds a Service over pool whose Redis is unreachable, so
every lookup reads the database.

### `func TestRequirePermission_CrossOrgCtx`

TestRequirePermission_CrossOrgCtx: when RequireOrgMember resolves an org
other than the JWT org (X-Org-Id), RequirePermission must find the code in
that org too, while RequireOrgCtxPermission checks only the resolved org.

### `func TestRequirePermission_AuditLogGate`

The unified audit log (GET /api/admin/rbac/audit) is the only audit
endpoint; its gate must stay admin.view_audit_log.

## repo.go

### `type Repo`

Repo handles all authz queries against PostgreSQL.

### `func NewRepo`

NewRepo constructs a Repo backed by the given connection pool.

### `func (Repo) GetEffectivePermissions`

GetEffectivePermissions returns all permission codes userID holds within
orgID, read from the effective_permissions view (migration 009): active role
grants unioned with direct user_permission_overrides (see docs/rbac.md §1),
limited to active roles, active permissions and an active org membership.
Returns an empty (non-nil) slice when the user holds no permissions.

### `func (Repo) OrgPermissionHolders`

OrgPermissionHolders returns the IDs of every user who holds code in orgID,
from the same effective_permissions view per-user checks use — the one
answer to "who should be notified / may act on this in the org".

### `func (Repo) GetAssignmentsForRole`

GetAssignmentsForRole returns every (user_id, org_id) pair that holds roleID.
Used during role invalidation to flush all affected users from the permission cache.

### `func (Repo) IsProjectMember`

IsProjectMember reports whether userID is an active or invited member of at
least one Project Workspace in orgID.

## role_matrix_db_test.go

### `func systemRoleMatrix`

systemRoleMatrix loads every system role's granted permission codes.

### `func TestSystemRoleMatrix_Golden`

TestSystemRoleMatrix_Golden pins the full system role -> permission matrix
of a fully migrated database. Any grant change in a migration must update
testdata/role_matrix.golden.json (UPDATE_GOLDEN=1 go test -run
TestSystemRoleMatrix_Golden ./internal/authz rewrites it) and docs/rbac.md §3.

## routes.go

### `func (Handler) RegisterRoutes`

RegisterRoutes mounts all RBAC routes onto the given router.
The router must already have RequireAuth + RequireCSRF applied by the caller.

Current user's own permissions — no extra permission guard; every
authenticated user is allowed to read their own permission set.

Admin RBAC management — all sub-routes are protected by at least one
of the admin permission codes via per-route RequirePermission/
RequireAnyPermission middleware.

Permission catalogue — read-only, visible to roles/permissions/audit
admins; view_members (mentor, instructor) does not expose it.

── Roles ────────────────────────────────────────────────────────────

Users page role filter: names/ids only, see HandleListRoles

── Users ──────────────────────────────────────────────────────────────

── User-role management ──────────────────────────────────────────────

── User-permission overrides ──────────────────────────────────────────
Direct per-user grants that bypass roles entirely — a stricter guard
than plain role assignment: granting skips the curation a role
provides, so both codes are required, not just admin.manage_members.

── Account status ────────────────────────────────────────────────────
Locking an account cuts off every sign-in path and kills live
sessions, so it is gated on manage_members rather than the softer
view_members that the read endpoints accept.

── Audit log ─────────────────────────────────────────────────────────

## service.go

### `type Service`

Service composes Repo and Cache to provide permission resolution with
a Redis read-through cache backed by PostgreSQL.

### `func NewService`

NewService constructs a Service.

### `func (Service) GetEffectivePermissions`

GetEffectivePermissions returns all permission codes held by userID within
tenantID. It checks Redis first; on a cache miss it queries the DB and
back-fills the cache. A Redis write failure is logged but does not fail the
call — the DB result is always authoritative.

### `func (Service) HasPermission`

HasPermission reports whether userID holds code within tenantID.

### `func (Service) HasAnyPermission`

HasAnyPermission reports whether userID holds at least one of the given codes
within tenantID.

### `func (Service) HasAllPermissions`

HasAllPermissions reports whether userID holds every one of the given codes
within tenantID.

### `func (Service) OrgPermissionHolders`

OrgPermissionHolders returns every user holding code in orgID. Uncached:
it serves recipient lists, not per-request guards.

### `func (Service) InvalidateUser`

InvalidateUser flushes the permission cache for a single (userID, tenantID) pair.

### `func (Service) InvalidateForRoleChange`

InvalidateForRoleChange flushes the permission cache for every user that holds
roleID. Partial failures are logged; the function continues invalidating
remaining assignments and returns the last error encountered.

## service_test.go

### `type stubRepo`

─── Stub repo ────────────────────────────────────────────────────────────────

(userID, tenantID) per GetEffectivePermissions call

### `type stubCache`

─── Stub cache ───────────────────────────────────────────────────────────────

### `type repoAdapter`

─── Service adapter for stub types ──────────────────────────────────────────

serviceWithStubs builds a Service using the stub types.
The real Service uses *Repo and *Cache, but for tests we use the same
interfaces via adapter structs that wrap the stubs.

### `func newTestService`

newTestService constructs a Service with injectable stubs.

### `type testService`

testService mirrors Service's public methods using stub implementations.
This avoids the need to extract interfaces from the production types.

### `func (testService) GetEffectivePermissions`

cache error → fall through to repo

### `func TestGetEffectivePermissions_CacheHit`

─── Tests ────────────────────────────────────────────────────────────────────

### `func TestGetEffectivePermissions_CacheMiss_FallsBackToRepo`

Should now be cached

### `func TestGetEffectivePermissions_CrossTenantIsolation`

tenant-1 is cached with courses.create; a tenant-2 lookup must miss that
entry, hit the repo with tenant-2, and cache under tenant-2 only.

### `func TestHasPermissions`

"one", "any", "all"

### `func TestInvalidateForRoleChange_InvalidatesAllHolders`

Both entries should be gone from cache

## trigger_db_test.go

### `func TestUserRoleTrigger_OrgScopeEnforced`

TestUserRoleTrigger_OrgScopeEnforced is the regression check for migration
014: fn_check_user_role_tenant_scope (001_baseline.sql) read roles.tenant_id
and user_roles.tenant_id, columns that don't exist on either table (both
use org_id), so trg_user_role_tenant_scope raised 42703 on every
INSERT INTO user_roles and no role could ever be assigned. This inserts
through the real trigger against a real database and asserts it now
succeeds when org_id matches, and still rejects a genuine cross-org
mismatch (proving the fix didn't just silently no-op the check).

Matching org_id must succeed — this is the exact statement shape that
used to fail with 42703 column "tenant_id" does not exist.

Mismatched org_id must still be rejected by the trigger's own logic
(proves the fix corrected the column names without disabling the check).

A NULL-scoped (system) role bypasses the check entirely, regardless of
the target org — same as before the fix.

## types.go

### `type Permission`

Permission is a fine-grained capability code stored in the permissions table.

### `type Role`

Role is a named set of permissions. org_id NULL means a system-wide role.

### `type AuditEntry`

AuditEntry is a single row from the audit_logs table.

IPAddress is the client IP recorded by writers that capture it
(the orgs domain's audit writer); nil for RBAC-admin writes, which do not.

### `type UserRoleAssignment`

UserRoleAssignment is a row from user_roles, scoped to an org.

### `type AuditDiff`

AuditDiff captures the before/after state, stored as audit_logs.before_state/after_state.

### `type CreateRoleRequest`

CreateRoleRequest is the body for POST /roles.

### `type UpdateRoleRequest`

UpdateRoleRequest is the body for PATCH /roles/{id}.

### `type SetPermissionsRequest`

SetPermissionsRequest replaces all permissions on a role.

### `type AssignRoleRequest`

AssignRoleRequest assigns a role to a user within the caller's tenant.

### `type GrantPermissionRequest`

GrantPermissionRequest grants a permission directly to a user, bypassing roles.

### `type SetUserStatusRequest`

SetUserStatusRequest locks or restores a platform account.
Status is one of "active", "suspended", "deactivated" (users.status).

### `type ListPermissionsParams`

ListPermissionsParams filters the permissions list.

### `type ListRolesParams`

ListRolesParams filters the roles list.

### `type ListUsersParams`

ListUsersParams filters the org's user list.

### `type UserSummary`

UserSummary is a row in the tenant's user list, joined from org_members +
users, with the names of RBAC roles currently assigned within the tenant.
MemberID is the org_members.id primary key — required for lifecycle
actions (suspend/activate/remove) which operate on the membership row,
not the user row.

Status is the caller's org-membership status (org_members.status) — scoped
to this organization. AccountStatus is the platform account status
(users.status), which governs whether they can sign in at all. The two are
independent: an active member of this org may still hold a locked account.

Manageable is set per request for the caller: true when they outrank this
member (never themselves), so the UI offers only actions that will pass.

GrantableOrgRoles is filled by the single-user endpoint only; the list
endpoint returns it once at the top level.

### `type SecurityEvent`

SecurityEvent is one row of the append-only auth_events trail (login,
failed login, password/MFA/passkey changes, session revocation, ...).

### `type ListAuditParams`

ListAuditParams filters the audit_logs list.

SubjectID is a user id: matches entries done to the user (as target or via
their org membership row) and entries done by them (as actor).

## uuid.go

### `func isValidUUID`

isValidUUID reports whether s is the canonical 8-4-4-4-12 UUID form. It is
the package's only UUID-format check: audit writes decide whether an entity
id lands in the uuid target_id column or in a text fallback, and permission
lookups reject non-uuid id lists before they reach the query — both must
agree on what "a UUID" means.
