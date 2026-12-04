# backend/internal/scim

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## admin.go

### `const Permission`

Permission is held by org owners only (see migration 011).

### `type AdminHandler`

AdminHandler lets an org owner manage the org's SCIM token from the app.

### `func NewAdminHandler`

NewAdminHandler builds it. baseURL is the public SCIM root shown to the owner.

### `func (AdminHandler) RegisterRoutes`

RegisterRoutes mounts the owner routes under /api/org/scim.

### `type tokenResponse`

Secret is the plaintext token, present only in the response that created it.

### `func (AdminHandler) issue`

issue creates the org's token, rotating (revoking) any existing one.

## audit.go

### `type execer`

execer is satisfied by a pool and by a transaction.

### `func writeAudit`

writeAudit records a SCIM action in the org's audit log (source "scim"). IdP
calls have no acting user, so actor is nil for them and the owner's id for
token management. It runs in the caller's transaction: a change that cannot
be recorded is not made.

## discovery.go

### `func principal`

principal is the authenticated token's org; authenticate guarantees it is set.

## filter.go

### `var filterEq`

filterEq is the one filter form SCIM clients use to look a resource up:
`<attr> eq "<value>"`. Anything else is rejected with invalidFilter, which the
ServiceProviderConfig advertises (filter.supported is true, but only eq).

### `type filter`

lower-cased

### `func parseFilter`

parseFilter returns nil for an empty filter. allowed lists the attributes the
resource can be filtered on.

A malformed id matches nothing; a sentinel keeps the SQL uuid cast valid.

## groups.go

### `type groupRow`

A SCIM Group is an org group (flat: the hierarchy is not exposed). Its members
are the group's students; mentors and leads are managed in the app and are
never added, removed or listed through SCIM. Groups created by the IdP are
roots; deleting one archives it, as the app does.

### `func (Service) ListGroups`

ListGroups pages the org's active groups. start is 1-based.

### `func (Service) GetGroup`

GetGroup returns one active group of the org with its students.

### `func resolveUsers`

resolveUsers maps org_members ids (SCIM user ids) to user ids, rejecting any
that are not members of this org.

### `type NewGroup`

NewGroup is a create request.

### `func (Service) CreateGroup`

CreateGroup creates a root group and adds its members as students.

groups.created_by is NOT NULL: the token's creator, else an active owner.

### `func (Service) UpdateGroup`

UpdateGroup applies changes: rename, externalId and student membership. The
order is clear, replace, add, then remove, so "remove all, add X" in one PATCH
leaves X as the members.

Removing someone who is not a member (or no longer exists) is a no-op, not an error.

### `func (Service) DeleteGroup`

DeleteGroup archives the group (and its subtree, as the app does). Members keep their accounts.

## handler.go

### `const Root, maxBodyBytes, requestsPerMinute`

Root is where the SCIM API is mounted. It is outside /api because IdPs are
given one base URL and append /Users, /Groups, ...

requestsPerMinute caps one org's token; IdP full syncs are bursty but bounded.

### `type Handler`

Handler serves the SCIM API. It authenticates with the org bearer token, not a session.

### `func NewHandler`

NewHandler builds the SCIM handler.

### `func (Handler) RegisterRoutes`

RegisterRoutes mounts the SCIM routes on the public router: authorisation is the
org's bearer token, resolved to exactly one org for every query.

### `func fail`

fail renders err: a *Error as itself, anything else as a logged 500 that does
not leak internals.

### `func decode`

decode reads a bounded JSON body into v.

### `func page`

page parses startIndex (1-based) and count per RFC 7644 §3.4.2.4.

### `type userBody`

--- users ---

### `type groupBody`

--- groups ---

### `func (Handler) listGroups`

excludedAttributes=members lets IdPs skip the (large) members arrays when listing.

## patch.go

### `type PatchRequest`

PatchRequest is an RFC 7644 PatchOp body.

### `type PatchOp`

PatchOp is one operation. Op is matched case-insensitively (Entra sends "Add").

### `type optString`

optString is a string that records whether it was supplied, and whether it was cleared.

### `type UserChanges`

UserChanges is what a PUT or PATCH asks to change on a user. Attributes the
server does not manage (roles, enterprise extension, phone numbers, ...) are
ignored rather than rejected: IdPs send them on every sync.

displayName or name.formatted

### `func (UserChanges) applyUserOp`

applyUserOp folds one patch operation into c.

### `func parseBool`

parseBool accepts true/false and the strings "true"/"false" (Entra sends "False").

### `type GroupChanges`

GroupChanges is what a PUT or PATCH asks to change on a group. Members are
org_members ids (the SCIM user ids). Replace swaps the whole student set.

## scim_db_test.go

### `func (world) call`

call sends a SCIM request and decodes the JSON body (nil for 204).

### `func TestBearerAuth`

Rotation revokes the old token at once; only a hash is stored.

### `func TestUserLifecycle`

Lookup by the filter IdPs use.

A domain the org has not verified is refused: a token cannot pull in arbitrary platform users.

Re-creating an existing member is a conflict (IdPs then look it up and PATCH).

Entra deactivates with a string "False" and a capitalised op.

Reactivate by PUT, then delete: deprovisioning suspends and never removes the row.

The owner cannot be deprovisioned away: an org must keep one.

### `func TestGroupMapsToOrgGroup`

A member id from another org is rejected, not silently linked.

### `func TestTenantIsolation`

A token sees and can change only its own org.

## tokens.go

### `const tokenPrefix, prefixShown, lastUsedEvery`

prefixShown is how much of a token is kept to identify it in the UI.

lastUsedEvery throttles last_used_at writes so a busy IdP does not write per request.

### `var ErrInvalidToken`

ErrInvalidToken covers an unknown, revoked or malformed bearer token and a token whose org is not active.

### `type Principal`

Principal is who a request authenticated as: one org's token.

### `type TokenInfo`

TokenInfo describes the org's live token without revealing it.

### `type Tokens`

Tokens manages SCIM bearer tokens.

### `func NewTokens`

NewTokens builds the token store.

### `func (Tokens) Issue`

Issue revokes the org's live token (if any) and creates a new one in one
transaction, so rotating never leaves two live tokens or none. The plaintext
is returned once; only its hash is stored.

### `func (Tokens) Revoke`

Revoke disables the org's live token. It reports whether there was one.

### `func (Tokens) Current`

Current returns the org's live token metadata, or nil when none exists.

### `func (Tokens) Authenticate`

Authenticate resolves a bearer token to its org. Revoked tokens and tokens of
an org that is not active are rejected.

Best effort: a failed stamp must not fail the request.

## types.go

### `package`

Package scim is a SCIM 2.0 (RFC 7643/7644) server that lets an org's identity
provider (Okta, Entra ID) provision and deprovision its members and map IdP
groups to org groups. Each org holds one bearer token (tokens.go); every query
is scoped to the org that token belongs to. Deprovisioning suspends the
membership and never deletes anything.

### `const SchemaUser, SchemaGroup, SchemaList, ...`

Schema URNs and the media type SCIM speaks.

MaxPageSize caps ?count=; DefaultPageSize applies when it is absent.

maxInlineMembers bounds the members array rendered on one Group.
ponytail: a group with more students than this shows its first
maxInlineMembers; the IdP's idempotent re-adds of the rest are harmless.

### `type Error`

Error is a SCIM protocol error; the handler renders it with Status and scimType.

### `func (Error) body`

errorBody is the wire form of an Error.

### `var errLastOwner`

errLastOwner is returned when a deactivation would leave the org without an owner.

### `type Meta`

Meta is the common resource metadata.

### `type Email`

Email is one SCIM email value.

### `type Name`

Name is the SCIM complex name attribute.

### `type User`

User is the SCIM User resource as served.

### `type MemberRef`

MemberRef is one entry of a Group's members array.

### `type Group`

Group is the SCIM Group resource as served.

### `type ListResponse`

ListResponse is a SCIM list envelope.

## users.go

### `const memberActive, memberSuspended, memberRemoved, ...`

pgRaise is a trigger's RAISE EXCEPTION (the last-owner guard on org_members).

### `type Service`

Service is the SCIM resource store. Every method takes the org id of the
authenticated token and scopes every query by it.

invalidatePerms drops the cached permission set for (user, org); wired
from authz.Service.InvalidateUser. May be nil in tests.

### `func NewService`

NewService builds the store. baseURL is the public SCIM root (no trailing
slash) used for meta.location.

### `type userRow`

userRow is one org membership joined to its user.

### `func splitName`

splitName splits a display name at its first space; users.name is one field.

### `func (Service) ListUsers`

ListUsers pages the org's non-removed members. start is 1-based.

### `func (Service) GetUser`

GetUser returns one member of the org.

### `type NewUser`

NewUser is a create request.

### `func normalizeEmail`

normalizeEmail validates userName as a bare email address and returns it.

### `func requireVerifiedDomain`

requireVerifiedDomain rejects an email whose domain the org has not proven it owns.
Without it a token could pull any platform user into the org by email.

### `func seatAvailable`

seatAvailable locks the org row (serialising concurrent activations) and
reports whether one more active member fits under seat_limit.

### `func (Service) CreateUser`

CreateUser provisions a member. An existing platform user with that email is
linked rather than duplicated; a previously removed member is reinstated as a learner.

A reinstated member may have held a role whose cached permissions are now stale.

### `func wrap`

wrap leaves protocol errors alone and wraps everything else.

### `func (Service) afterStatusChange`

afterStatusChange drops the member's cached session version and permissions so
a suspension or reinstatement applies on their next request.

### `func (Service) UpdateUser`

UpdateUser applies changes to a member. Absent attributes are left as they are.

users.name / users.email belong to the person, not to this org: only
change them while this is the person's sole membership.

Retire tokens the member already holds so a suspension is immediate.

### `func (UserChanges) newName`

newName resolves the name the changes ask for, given the current one.

### `func (Service) DeactivateUser`

DeactivateUser suspends the membership. Nothing is deleted; a repeat call is a no-op.
