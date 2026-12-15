# backend/internal/orgs

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## audit.go

### `func writeAuditLog`

writeAuditLog is best-effort; db may be a pool or the caller's transaction.

## changerequest.go

### `const kindAuthConfig, kindAIConnector, kindDomainAdd, ...`

Org change requests: an org owner's security change (sign-in config, AI
connector, domains, activation) is applied immediately only by platform
staff; for everyone else it is queued as a request that staff approve. Both
paths run the same apply* function, so behaviour cannot drift.

Change request kinds, mirrored from the org_change_requests.kind CHECK.

### `const crPending, crApproved, crRejected, ...`

Change request statuses, mirrored from the org_change_requests.status CHECK.

### `const maxDecisionNoteLen, platformChangeRequestsPath, orgSettingsPath`

Frontend paths for the e-mail links; mirror frontend/lib/routes.ts.

### `type dbx`

dbx is the query surface shared by *pgxpool.Pool and pgx.Tx, so one apply
function serves the direct path and the transactional approval path.

### `type authConfigPayload`

─── payloads + apply ────────────────────────────────────────────────────────

### `type domainAddPayload`

domainAddPayload carries Target (the lower-cased domain) only so the
pending-uniqueness index can tell two different domains apart.

### `type domainAutoJoinPayload`

domain id

### `type domainRemovePayload`

domain id

### `func applyAuthConfig`

Re-checked here so a request queued before the provider was withdrawn cannot apply.

### `func (Handler) applyStored`

applyStored replays a stored request through the same apply functions the
direct handlers use.

### `type gatedChange`

─── gate: direct apply for staff, request for everyone else ─────────────────

boundary check run before queueing; nil when the body has none

### `type personRef`

─── repo ────────────────────────────────────────────────────────────────────

### `type ChangeRequest`

ChangeRequest is the API shape of one org_change_requests row.

### `type changeRequestFilter`

"" = every org

"" = every status

### `func (Handler) decideChangeRequest`

decideChangeRequest approves (applying the change) or rejects a pending
request in one transaction. The row is locked first, so two staff members
deciding at once cannot both win and the change is applied exactly once.

### `func (Handler) notifyStaffOfRequest`

─── notifications ───────────────────────────────────────────────────────────

E-mail jobs queued in the caller's transaction, keyed per request and
recipient so a retry never mails twice (same pattern as accessrequests).

### `var changeRequestStatuses`

─── HTTP: org side ──────────────────────────────────────────────────────────

### `func (Handler) handleOrgListChangeRequests`

GET /api/orgs/{id}/change-requests?status=

### `func (Handler) handleOrgCancelChangeRequest`

DELETE /api/orgs/{id}/change-requests/{rid}

### `func (Handler) handleAdminListChangeRequests`

─── HTTP: platform staff side ───────────────────────────────────────────────

GET /api/admin/change-requests?status=pending|all|approved|rejected|cancelled&org_id=

### `func (Handler) handleDecideChangeRequest`

POST /api/admin/change-requests/{id}/approve | /reject  body {note}

## changerequest_db_test.go

### `func newCRFixture`

Unreachable Redis: the permission cache misses and every check reads the database.

### `func (crFixture) ssoEnabled`

no row yet means never applied

### `func TestChangeRequest_StateMachine`

Duplicate pending request of the same kind and target is refused.

The requester cannot approve their own request.

Approve applies once and records the decider; a second approval is refused
and must not re-apply (flip the setting back first to prove it).

Reject leaves the org untouched.

Both decisions are in the platform audit log (the refused ones are not).

Cancel frees the slot for a new identical request; cancelling twice is refused.

An approval whose precondition fails rolls back and stays pending.

### `func TestGatedRoute_OwnerQueuesStaffApplies`

The platform owner who also owns the org applies immediately.

## domain.go

### `const DNSVerificationLabel, DNSVerificationValuePrefix, verificationMethodDNS, ...`

DNSVerificationLabel is prepended to the domain to form the TXT record
name an org must publish: _mindforge-verification.<domain>.

DNSVerificationValuePrefix precedes the token in the TXT record value.

### `type DomainService`

DomainService manages org email domain entries.

lookupTXT resolves TXT records; a field so tests can stub DNS.

### `func (DomainService) dnsProvesOwnership`

dnsProvesOwnership reports whether the domain publishes this org's token at
_mindforge-verification.<domain>.

### `func validateAddDomain`

validateAddDomain is the boundary check shared by the direct add and the
change-request path, so a request is never queued for an input Add rejects.

### `func (DomainService) Add`

Add creates a new domain entry with a verification token.
Rejects domains in the public email domain blocklist.

### `func (DomainService) List`

List returns all domain entries configured for orgID, most recently added first.

### `func (DomainService) Verify`

Verify marks a domain as verified once its DNS TXT record carries the org's
verification token. The token is never accepted from the caller: it is
returned by Add, so echoing it back would prove nothing.

idempotent

### `func (DomainService) SetAutoJoin`

SetAutoJoin enables or disables auto-join on a verified domain.

Either the domain doesn't exist or it's not verified.

### `func (DomainService) Remove`

Remove deletes a domain entry.

## handler.go

### `type Handler`

Handler wires all org-related HTTP handlers.

### `func (Handler) RegisterRoutes`

RegisterRoutes mounts all org routes. Callers must have already applied
RequireAuth and RequireCSRF on the parent router.

Idempotency-Key only on the resource-creating POSTs.

Every check runs against the {id} org (RequireOrgMember's OrgCtx),
which is the org these handlers act on, not the JWT org.

Domains, sign-in and the AI connector decide who can get into the org
and how, so they are owner-only (the org_owner system role), not
every tenant_admin.

Listing members is read-only: view_members (mentors, instructors) is enough; edits stay manage_members.

### `func (Handler) handleCreate`

─── org CRUD ─────────────────────────────────────────────────────────────────

### `func (Handler) handleAdminListOrgs`

handleAdminListOrgs is the platform admin's cross-tenant org picker —
?search= filters by name/slug substring; ?limit=&cursor= paginate.

### `func (Handler) handleSwitch`

The target org's IP allowlist and MFA requirement apply before anyone
moves into it; otherwise the first request there would be refused.

### `func (Handler) handleJoin`

Join may re-activate a membership and change its label, so a cached
permission set for (user, org) would be stale.

### `func (Handler) handleGetOnboarding`

─── onboarding ───────────────────────────────────────────────────────────────

### `func (Handler) handleGetAuthConfig`

─── auth config ─────────────────────────────────────────────────────────────

### `func (Handler) handleGetAIConnectorConfig`

─── AI connector config ───────────────────────────────────────────────────

handleGetAIConnectorConfig reads the org's AI Connector (MCP) on/off
switch. Unlike auth config, no row is seeded at org creation, so a missing
row means "never toggled" — defaults to enabled, matching
features.Repo.OrgAIConnectorEnabled's same default.

### `func (Handler) handleListDomains`

─── domains ──────────────────────────────────────────────────────────────────

### `func (Handler) handleCreateInvite`

─── invites ──────────────────────────────────────────────────────────────────

### `func (Handler) handleBatchCreateInvites`

Deduplicate and validate emails.

Batch-check already-members.

Chunk valid emails into groups of 50 and enqueue one job per chunk.

### `func (Handler) handleListMembers`

─── members ──────────────────────────────────────────────────────────────────

handleListMembers returns the full member rows to manage_members holders; a
view_members-only caller (mentor, instructor) gets the directory view with
no email, status or join date.

### `func (Handler) mapOrgError`

─── error mapping ────────────────────────────────────────────────────────────

### `func (Handler) handleGetContentApproval`

handleGetContentApproval reads whether tenant course releases need approval before being served.

### `func (Handler) handlePutContentApproval`

handlePutContentApproval switches the gate. It only gates new activations,
pins and track-latest picks; content already served keeps being served.

## invite.go

### `const emailSendHandler, emailPriorityHigh, inviteEmailType`

emailSendHandler / emailPriorityHigh / inviteEmailType mirror
handlers.HandlerEmailSend, jobs.PriorityHigh and the EmailHandler "org_invite"
case; duplicated as constants because internal/jobs/handlers imports this
package (same reason as internal/auth's emailSendHandler).

### `type InviteService`

InviteService manages org invites.

### `func (InviteService) Create`

Create validates and issues an invite for email with the given role.
The returned Invite does not expose token_hash; the raw token must be
fetched separately or embedded in the creation response (not stored here).

Check if target email is already an active member.

Insert with a placeholder hash first to obtain the invite ID, then update with the
real hash (which includes the invite ID in the payload for uniqueness).

Generate raw token and compute hash including the now-known invite ID.

Best-effort cleanup; leave the row with placeholder hash, which is effectively unusable.

### `func (InviteService) Resend`

Resend regenerates the token and resets expires_at for an existing pending invite.

Fetch existing invite to verify ownership and state.

The token rotation and the job that mails the new link commit together:
a rotated token whose email was never queued would leave the old link
dead and the new one undelivered.

### `func (InviteService) SendEmail`

SendEmail queues the email that delivers a freshly created invite. Create
leaves delivery to its caller because the invite.bulk job sends through its
own paced sender; the single-invite endpoint uses this instead.

### `func enqueueInviteEmail`

enqueueInviteEmail queues the "org_invite" email.send job that delivers a
(re)issued invite link. Resend used to rotate the token and return it to a
caller that discarded it, so no email ever went out. Keyed on the token hash
so a retried request cannot queue the same link twice.

### `func (InviteService) List`

List returns a cursor-paginated list of invites for an org, optionally filtered by status.
status values: "pending" (default), "accepted", "revoked", "expired", "all".

### `func inviteStatusFilter`

inviteStatusFilter returns the SQL WHERE fragment (starting with AND) for a given invite
status filter. The returned string is safe to concatenate directly into a query because
all possible outputs are statically defined — no user input is ever injected.

"pending" or empty

### `func (InviteService) Revoke`

Revoke sets revoked_at=now() on a pending invite.

### `func (InviteService) BatchRevoke`

BatchRevoke revokes multiple pending invites atomically (single UPDATE).
Returns the count of actually revoked rows; rows already accepted or revoked are silently skipped.

### `func (InviteService) BatchResend`

BatchResend regenerates tokens and resets expires_at for multiple pending invites.
Returns per-invite results for successfully resent invites only.
ErrNotFound and ErrInvalidStatus are non-fatal and logged with a warning.

### `func (InviteService) Join`

Join accepts an invite token, validates it fully, and upserts the user as a member.

Token format: "invite_id:raw_hex"

Claim the invite inside the tx: the pre-checks above ran without a lock,
so two concurrent Joins on one token could both pass them. Only the
UPDATE that flips accepted_at from NULL wins.

Every invite is bound to the invited email: a forwarded or leaked link
must not let a different account take the seat. Login requires a
verified email, but check the flag anyway so an unverified account can
never claim an address it has not proven.

Inviter authority is re-checked at redemption: a demoted, suspended or
removed inviter's outstanding links must not still grant their old reach.

Project-linked invites additionally carry project interests to join.

The label before this join (if any membership row exists), so a
re-activated member who takes the invite's role loses the system role
mapped from their old label. Locked so the upsert below reads the same row.

Never demote: an already-active member keeps their current role (an
admin clicking a learner invite stays admin). Only a new or inactive
membership takes the invite's role.

### `func generateRawToken`

─── token helpers ─────────────────────────────────────────────────────────────

generateRawToken produces 32 random bytes encoded as a hex string.
The caller constructs the full token payload as "invite_id:rawHex" before hashing.

### `func hashInviteToken`

hashInviteToken returns the hex-encoded SHA-256 of the full token payload (invite_id:raw_hex).

## invite_project.go

### `const projectInviteRole`

Project-workspace invites (docs/project-workspace-plan/02-auth-security.md
§4.6). An accepted interest on a workspace becomes an org invite with role
learner, linked back via project_interests.invite_id. The accept runs in the
workspace's own transaction (seat lock → invite → interest update), so the
invite row is written on that tx; the token is issued later by the email
job, so a plaintext credential never sits in a job payload.

projectInviteRole is fixed: an interest never grants more than learner.

### `const projectInviteTTL`

projectInviteTTL matches Create/Resend.

### `const pendingTokenHash`

pendingTokenHash marks an invite row whose token hasn't been issued yet.
No hashInviteToken output can equal it, so the row is unusable until
IssueProjectInviteToken runs.

### `func (InviteService) CreateForProject`

CreateForProject issues (or reuses) the pending org invite for email on
tx. It skips CanGrantRole: the caller is authorized by the workspace's
RequireProjectRole(manager) gate, and the role is fixed to learner.
Returns ErrAlreadyMember when email already belongs to an active org
member — the caller adds them to the project directly instead.

One pending invite per org+email (uq_org_invite_pending): reuse it so a
person accepted onto two projects gets one invite that joins both.

### `func (InviteService) IssueProjectInviteToken`

IssueProjectInviteToken mints a fresh deliverable token for a pending
invite and resets its expiry — called by the invite-email job right before
sending. Any previously issued link for the invite stops working.

### `func inviteHasProjectInterests`

inviteHasProjectInterests reports whether any workspace interest points at
this invite.

### `func joinLinkedProjects`

joinLinkedProjects adds the joining user to every workspace that accepted
them through this invite, inside Join's transaction. Lock order matches the
workspace package: project row first, then member/interest rows. Projects
no longer recruiting/active are skipped and their titles returned so the
user sees "project no longer active".

## member.go

### `func normalizeTitle`

Trims the title; blank becomes NULL so "clear" needs no second field. Length is counted in runes to match the
`char_length` check in migration 096, so a 100-character title in a non-Latin script is accepted by both.
`TestNormalizeTitle` covers the edges; `TestMemberTitleIsLabelOnly` (DB) checks that a title change leaves roles
and `session_version` untouched.

### `type MemberService`

MemberService manages org membership records.

invalidatePerms drops the cached RBAC permission set for (user, org).
Wired from authz.Service.InvalidateUser when routes are registered; nil
in tests that don't exercise RBAC.

### `func (MemberService) invalidateSession`

invalidateSession drops the cached session_version for a user so a role or
status change is picked up on the next request rather than up to the cache
TTL later.

### `func (MemberService) invalidatePermissions`

invalidatePermissions flushes the user's cached permissions in orgID so a
role/status change or removal is enforced immediately, not after the 5-minute
RBAC cache TTL.

### `func outranks`

outranks reports whether the actor may manage a member of targetRole: owners
manage anyone, everyone else only strictly lower ranks, so an admin cannot
demote, suspend or remove a peer admin. Acting on oneself is always allowed.

### `func (MemberService) List`

List returns cursor-paginated members with user info joined.
Excludes members with status='removed'.

treat bad cursor as no cursor

### `func (MemberService) Update`

Update changes role or status of a member. Enforces role hierarchy and last-owner guard.

Fetch and lock the target member: target.Role is the previous label the
RBAC sync below revokes, so it must not change under us.

Owners can only be managed by other owners; peers cannot manage each other.

Role change authorization.

Cannot assign the same or higher role than own (except owner assigns owner).

Only owners may suspend/remove owners.

A role or status change alters what the member may do, but every access
token they already hold still carries the old org_role claim and whatever
the frontend gated on it. Bumping session_version retires those tokens on
the next request instead of letting them run out the clock.

Permission checks read live grants from the database, so this is not what
keeps the API safe — it is what stops the member from seeing a UI built
for privileges they no longer have, and what makes a suspension take
effect immediately rather than at token expiry.

Re-fetch with user info for full response.

### `func (MemberService) Remove`

Remove soft-deletes a member by setting status='removed'.

Same transaction: leave every Project Workspace this user belongs to
in the org (docs/project-workspace-plan/02-auth-security.md §2 "org
removal runs the same routine for every workspace in that org").

Revoke every RBAC role and direct permission grant in this org, not just
the label-mapped system role: a future re-add (e.g. as a plain learner)
must not silently inherit custom-role or override permissions that
predate the removal.

Retire the removed member's sessions in the same transaction: access
tokens still assert an org_role and refresh tokens would mint new ones.

### `func removeFromOrgWorkspaces`

removeFromOrgWorkspaces marks userID `removed` (left_at = now()) on every
project_members row they hold across orgID's Project Workspaces, and drops
their project_track_members rows, inside the caller's transaction (same
tx as the org-level removal). Raw SQL against the workspace package's own
tables rather than an import of that package: workspace already imports
orgs (for InviteService), so the reverse import would cycle, and this is
the only workspace state an org removal needs to touch.

Rows where the user is 'owner' are left untouched — an org-level action
has no policy for who becomes the new owner of a project, so leaving the
project ownerless would silently orphan it. This is a deliberate gap: an
admin must transfer ownership by hand (or the project stays owned by a
user who is no longer an org member, which RequireProjectRole's own live
org-membership check already turns into effective read-only access for
them). Surfaced as a warning log so it isn't invisible.

Project Workspace Phase 4 (docs/project-workspace-plan/contract-phase4.md
4c): the same open-item unassign + leaderless-track cascade
workspace.Service.RemoveMember runs for a single project-level removal,
applied here across every workspace this org member touches at once.
Raw SQL for the same reason as the block above (no workspace import,
see this function's own doc comment) — an unassign is still logged as a
real event (source='system', actor NULL: there is no per-project actor
for an org-wide action), just without workspace's own notify-managers
step: this path has no notifications.Service in hand (MemberService
isn't constructed with one), so the resulting unassigned-owner/
leaderless-track state is surfaced to managers passively, the next time
they open the affected project's dashboard (NeedsAttention already
lists leaderless tracks and — once an owner-less item stops making
progress — it will show up there too), rather than actively pushed.
Documented as this decision's own follow-up rather than wiring a new
dependency into MemberService for one cross-cutting admin action.

## onboarding.go

### `type OrgOnboardingService`

OrgOnboardingService handles step-by-step onboarding progress.

### `func (OrgOnboardingService) GetState`

GetState returns the current onboarding state (org data + auth config + step).

### `func (OrgOnboardingService) SaveStep`

SaveStep upserts data for the given step number and advances onboarding_step if needed.
Step 4 completion sets onboarding_completed_at.

### `func (OrgOnboardingService) saveStep2`

Upsert auth config.

Advance org status and step.

### `func (OrgOnboardingService) fetchAuthConfig`

Bootstrap may not have run yet — return a zero config rather than an error.

## policy.go

### `const auditPolicyUpdated, codeIPLockout`

Org security policies (required MFA, session limits, IP allowlist). Unlike
the sign-in config next to it, these are applied directly by the holder of
manage_security and audit-logged, not queued for platform approval: they only
tighten access, and the lock-out guard protects the admin who sets them.

### `type authPolicyView`

MembersWithoutMFA is how many active members have no MFA enabled, so an
admin can see what switching the requirement on will affect.

MFADeadline is when members without MFA are locked out, nil if MFA is not required.

YourIP is the address the admin is connected from, for the allowlist form.

### `type authPolicyRequest`

ConfirmLockout accepts an allowlist that excludes the admin's own address.

## policy_db_test.go

### `func TestAuthPolicy_SaveRules`

TestAuthPolicy_SaveRules: the lock-out guard, the MFA grace clock and the
audit trail of saving an org's security policy.

An allowlist that excludes the admin needs confirmation, and saves nothing until given.

The grace clock starts when MFA is switched on, survives a grace edit, and resets when it is switched off.

### `func TestSwitchOrg_AppliesTargetPolicy`

TestSwitchOrg_AppliesTargetPolicy: a user in several orgs cannot switch into
one whose policy refuses them, and stays in the org they were in.

## rbac_membership_db_test.go

### `func createJoinToken`

createJoinToken inserts an invite for email/role and returns its raw token.

### `func TestMembershipRBAC_CreateJoinUpdateRemove`

Invite acceptance by a new member grants the invite's mapped role.

A removed admin re-activated through a learner invite takes the
invite's label, so tenant_admin is swapped for member.

Label change swaps the mapped role and keeps roles added via RBAC.

owner -> admin keeps tenant_admin (needs a second owner for the last-owner guard).

Removal clears every role in the org.

### `func TestInviteJoin_Hardening`

An invite cannot reactivate a suspended member, be redeemed by another
account, or outlive its inviter's authority.

## repo.go

### `type Repo`

Repo is the data-access layer for org configuration.
All methods read/write the org_settings JSONB table and handle encryption where needed.

### `func NewRepo`

NewRepo constructs a Repo over the shared connection pool and secrets vault.

### `type AuthSettings`

─── org_settings namespace structs ───────────────────────────────────────

AuthSettings represents org_settings.auth namespace.
Unmarshalled from JSONB with sensible zero-value defaults when empty.

### `type AIConnectorSettings`

AIConnectorSettings represents org_settings.ai_connector namespace.

### `type JobsSettings`

JobsSettings represents org_settings.jobs namespace.

Per-org overrides of EMAIL_ORG_MAX_PER_MINUTE / EMAIL_ORG_MAX_PER_DAY.

### `type GitlabSettings`

GitlabSettings represents org_settings.gitlab namespace.

### `type LabsSettings`

LabsSettings represents org_settings.labs namespace.

### `type SessionBookingSettings`

SessionBookingSettings represents org_settings.session_booking namespace.

### `func (Repo) GetAuthSettings`

─── AuthSettings accessors ───────────────────────────────────────────────

GetAuthSettings reads the auth namespace from org_settings, returning
zero-value AuthSettings when the row or column is empty.

### `func (Repo) UpsertAuthSettings`

UpsertAuthSettings writes the auth namespace, creating org_settings row if needed.

### `func (Repo) GetOIDCSecret`

─── OIDC secret encryption (in org_auth_config table) ────────────────────

GetOIDCSecret reads the OIDC client secret for an org, decrypting from
oidc_client_secret_enc (bytea) if available, with a fallback to the
deprecated plaintext oidc_client_secret column. Returns ("", nil) when
no secret is configured.

Prefer encrypted, fallback to plaintext.

### `func (Repo) SetOIDCSecret`

SetOIDCSecret encrypts and writes the OIDC client secret to oidc_client_secret_enc.
Creates org_auth_config row if needed. Clears the plaintext column to encourage
backfill (though backfill is async).

### `func (Repo) BackfillOIDCSecrets`

BackfillOIDCSecrets is a one-time migration job that reads plaintext OIDC secrets
from org_auth_config.oidc_client_secret and encrypts them into oidc_client_secret_enc.
Idempotent — skips rows already encrypted. Returns the number of rows backfilled.

Find rows with plaintext secret but no encrypted version.

Write encrypted version; don't touch plaintext yet.

### `func (Repo) GetAIConnectorSettings`

─── AIConnectorSettings accessors ─────────────────────────────────────────

GetAIConnectorSettings reads the ai_connector namespace from org_settings.

### `func upsertAIConnectorSettings`

upsertAIConnectorSettings writes the ai_connector namespace.

### `func (Repo) GetJobsSettings`

─── JobsSettings accessors ───────────────────────────────────────────────

GetJobsSettings reads the jobs namespace from org_settings.

### `func (Repo) UpsertJobsSettings`

UpsertJobsSettings writes the jobs namespace.

### `func (Repo) GetGitlabSettings`

─── GitlabSettings accessors ──────────────────────────────────────────────

GetGitlabSettings reads the gitlab namespace from org_settings.

### `func (Repo) UpsertGitlabSettings`

UpsertGitlabSettings writes the gitlab namespace.

### `func (Repo) GetLabsSettings`

─── LabsSettings accessors ───────────────────────────────────────────────

GetLabsSettings reads the labs namespace from org_settings.

### `func (Repo) UpsertLabsSettings`

UpsertLabsSettings writes the labs namespace.

### `func (Repo) GetSessionBookingSettings`

─── SessionBookingSettings accessors ──────────────────────────────────────

GetSessionBookingSettings reads the session_booking namespace from org_settings.

### `func (Repo) UpsertSessionBookingSettings`

UpsertSessionBookingSettings writes the session_booking namespace.

### `func (Repo) GetContentApproval`

─── content approval ─────────────────────────────────────────────────────

GetContentApproval reads org_settings.content_approval; an org without a
settings row has the column default, contentrelease.ApprovalRequired.

### `func (Repo) UpsertContentApproval`

UpsertContentApproval writes org_settings.content_approval.

## service.go

### `type OrgService`

OrgService handles org CRUD and lifecycle operations.

### `var ErrSlugTaken, ErrNotFound, ErrForbidden, ...`

Sentinel errors returned by OrgService methods.

ErrSSOProviderUnavailable: the provider is a known value but has no
login flow behind it, so enabling it would only pretend SSO is on.

### `func (OrgService) Create`

Create validates and inserts a new org, bootstraps default records, and writes an audit log.

The org was created in this tx, so no permission cache entry can exist
for it yet — nothing to invalidate after commit.

Bootstrap is idempotent — runs outside tx.

### `func (OrgService) Bootstrap`

Bootstrap creates default records for an org. Safe to call multiple times (ON CONFLICT DO NOTHING).

### `func (OrgService) GetByID`

GetByID returns an org by its ID. If userID is non-empty, the org must have an
active membership for that user.

### `func (OrgService) GetMyOrgs`

GetMyOrgs returns all orgs the user is an active member of.

### `func (OrgService) ListAllOrgs`

ListAllOrgs returns one keyset page of platform orgs ordered by (name, id),
optionally filtered by a case-insensitive name/slug substring — the picker
behind the platform admin's (super_admin) cross-tenant tooling. afterID is
the last id of the previous page ("" for the first). It fetches limit+1 rows
so the caller can tell whether a next page exists.

### `func (OrgService) Update`

Update patches allowed fields on an org. The route guard requires
admin.manage_org in orgID.

### `func (OrgService) Activate`

Activate transitions an org from onboarding → active. Requires owner role and onboarding_step >= 4.

Fetch current state first for validation and audit.

### `func (OrgService) SwitchOrg`

SwitchOrg validates the user is an active member of the target org and returns the summary.

### `func (OrgService) SaveActiveOrg`

SaveActiveOrg remembers the org the user switched to so the next refresh or
sign-in restores it instead of resetting to the default org.

### `var ssoProviderUnavailable`

ssoProviderUnavailable lists providers the DB constraint allows but that no
login flow implements yet. SAML: org_auth_config.saml_metadata_xml is kept
for the future SP flow, but nothing reads it, so it cannot be selected.

### `func validateSSOProvider`

validateSSOProvider rejects a provider that has no working login flow.
nil (leave unchanged) and unknown values pass: the DB check constraint owns
the allowed set.

## sso_provider_test.go

### `func TestUpdateAuthConfig_RejectsSAML`

SAML must be refused before the change gate, so nothing is stored or queued.

## types.go

### `const RoleOwner, RoleAdmin, RoleMentor, ...`

Role constants

### `const StatusPendingVerification, StatusOnboarding, StatusActive, ...`

Org status constants

### `const MemberActive, MemberSuspended, MemberRemoved`

Member status constants

### `const OrgTypeSchool, OrgTypeCollege, OrgTypeUniversity, ...`

Org type constants — drive the frontend terminology map (Teacher vs
Mentor, Class vs Batch, etc). A nil OrgType keeps the app's generic wording.

### `func CanGrantRole`

CanGrantRole returns true if actorRole can assign granteeRole.
Owner can assign any role. Others can only assign roles strictly below their own.

### `var reservedSlugs`

reservedSlugs is enforced at application layer before DB insert.

### `var publicEmailDomains`

publicEmailDomains is a blocklist for org domain verification.

### `type Org`

Domain types

### `type AdminOrgSummary`

AdminOrgSummary is one row of the platform admin's cross-tenant org
picker (GET /api/admin/orgs) — no membership role, since the caller isn't
necessarily a member of the org they're looking up.

### `type MemberBrief`

MemberBrief is the directory view of a member for view_members-only callers:
no email, status or join date.

### `func (MemberPage) directory`

directory strips a full page down to the fields a view_members caller may see.

### `type Invite`

EmailStatus is the delivery result of the invite email: pending|sent|failed.

InactiveProjects lists project workspaces this invite was issued for
that were no longer recruiting/active at Join time: the user joined the
org but not those projects. Set only by Join.

### `type BatchCreateResult`

BatchCreateResult is returned by POST /api/orgs/{id}/invites/batch.

### `type SkippedInvite`

"invalid_email" | "duplicate" | "already_member"

### `type CreateOrgRequest`

Request types

### `type SaveOnboardingRequest`

Step 1 — Identity

Step 2 — Auth config

Step 3 — Plan

Step 4 — Invites (handled via POST /invites, not stored here)
