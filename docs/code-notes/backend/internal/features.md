# backend/internal/features

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## groups.go

### `var previewableKeys`

Feature groups (preview cohorts): a feature assigned to a group is available
only to that group's members until it is removed from every group.

previewableKeys are the keys a group can hold. A key belongs here only when
everything that reaches the feature checks it: its REST routes mount
RequireFeature, its pages call requireAccess, and its MCP tools map to it
(mcpconnect scopeFeature or mcpTool.Feature). Any other key would only hide
links, which is not a restriction. Each must also be in alwaysOrgEnabled and
alwaysEntitled.

### `var groupSlugPattern`

groupSlugPattern mirrors the feature_groups.slug CHECK constraint.

### `type Group`

Group is one feature group with the keys it has in preview.

### `type GroupMember`

GroupMember is one account in a feature group.

### `func (Repo) ListGroups`

ListGroups returns every group. The set is curated by platform staff, so it is not paginated.

### `func (Repo) ListGroupMembers`

ListGroupMembers pages through a group's members, newest first.

### `func (Repo) writeAudited`

writeAudited runs one group write and its platform audit row in a
transaction. A statement that changes nothing (a repeat) is not audited and
reports changed = false.

### `func (Service) ListGroups`

ListGroups returns every group and the keys any group can hold.

### `func ValidateGroup`

ValidateGroup trims the input and returns the field errors, empty when valid.

### `func (Service) CreateGroup`

CreateGroup adds an empty group; the caller has run ValidateGroup.

### `func (Service) SetGroupFeature`

SetGroupFeature adds key to the group's preview, or removes it. Removing it
from its last group releases the feature to everyone.

Removal skips the key check, so a key retired from the code can still be cleared.

### `func (Service) ListGroupMembers`

ListGroupMembers pages through the members of an existing group.

### `func (Service) AddGroupMember`

AddGroupMember adds the active account with exactly this email. The email must
be verified, so signing up with someone else's address gains nothing.

### `func (Service) RemoveGroupMember`

RemoveGroupMember takes userID out of the group.

### `func (Service) SetGroupRollout`

Refuses a feature that is not in the group (`ErrNotInGroup`, 404) instead of creating the row, because adding a
feature to preview takes it away from everyone else and has its own confirm step. The UPDATE skips an unchanged
value, so a re-save writes no audit row. The bucket lives in SQL (`feature_rollout_bucket`, migration 097) so
every query path agrees; md5 is used, not `hashtext`, because its output is fixed across Postgres versions.

## groups_db_test.go

### `func TestFeatureGroupPreview`

TestFeatureGroupPreview: a grouped feature reaches only members (beating a
default-off key, losing to an org "off"), in both the request resolver and the
background-job SQL, and releasing it opens it to everyone.

Unreachable Redis: every call resolves from the database.

The two reads behind the platform page.

wiki is default-off

## groups_handler.go

### `func (Handler) ListGroups`

ListGroups returns every feature group and the keys a group can hold.

### `func (Handler) CreateGroup`

CreateGroup adds an empty feature group.

### `func (Handler) AddGroupFeature`

AddGroupFeature puts a feature into the group's preview.

### `func (Handler) RemoveGroupFeature`

RemoveGroupFeature takes a feature out of the group's preview.

### `func (Handler) ListGroupMembers`

ListGroupMembers returns one page of a group's members.

### `func (Handler) AddGroupMember`

AddGroupMember adds an existing account to a group by email.

### `func (Handler) RemoveGroupMember`

RemoveGroupMember takes an account out of a group.

## handler.go

### `func (Handler) GetMyFeatures`

GetMyFeatures resolves and returns the current user's feature config.

### `func (Handler) AdminListOrgFeatureFlags`

─── Platform admin (super_admin): per-org feature flags ─────────────────────

AdminListOrgFeatureFlags returns every org-toggleable feature's resolved
state for the org in the {id} URL param.

### `func (Handler) AdminSetOrgFeatureFlag`

AdminSetOrgFeatureFlag turns a feature on/off for the org in the {id} URL param.

### `func (Handler) AdminClearOrgFeatureFlag`

AdminClearOrgFeatureFlag reverts a feature back to its code default for the
org in the {id} URL param.

### `func (Handler) ListMemberFeatureFlags`

─── Org admin (admin.manage_org): per-member feature flags ──────────────

ListMemberFeatureFlags returns every user-toggleable feature the org has
enabled, resolved for the member in the {memberID} URL param.

The {memberID} URL segment carries the target user's ID (not an
org_members row ID) — see routes.go's RegisterOrgAdminRoutes doc comment.

### `func (Handler) SetMemberFeatureFlag`

SetMemberFeatureFlag turns a feature on/off for the member in the
{memberID} URL param.

The {memberID} URL segment carries the target user's ID (not an
org_members row ID) — see routes.go's RegisterOrgAdminRoutes doc comment.

### `func (Handler) ClearMemberFeatureFlag`

ClearMemberFeatureFlag reverts a feature back to the org's default
entitlement for the member in the {memberID} URL param.

The {memberID} URL segment carries the target user's ID (not an
org_members row ID) — see routes.go's RegisterOrgAdminRoutes doc comment.

## middleware.go

### `type resolveFunc`

resolveFunc is Service.Resolve's shape, so the gate can be tested without a DB.

### `func (Service) RequireFeature`

RequireFeature rejects the request with 403 unless the caller is entitled to
key. Mount it on a route group after auth middleware so a feature that is
hidden or locked in the UI cannot be reached by calling the API directly.
Resolve serves the config from cache, so a gated route costs one version read.

## models.go

### `type FeatureConfig`

FeatureConfig mirrors the frontend's FeatureConfig contract
(frontend/lib/server/features.ts) exactly — field names and casing must
match so the frontend can decode the response with no translation layer.

### `type LockedFeatureInfo`

LockedFeatureInfo mirrors frontend/lib/features.ts's LockedFeatureInfo.

### `type OrgFeatureFlag`

OrgFeatureFlag is one org-toggleable feature's resolved state, for the
platform admin's per-org feature-flags page. Overridden is false when no
row exists in org_feature_flags yet — Enabled then reflects the code
default (see alwaysOrgEnabled in service.go), not an explicit admin choice.

Default is the state with no override (code default or the org's tier), what Reset returns to.

### `type UserFeatureFlag`

UserFeatureFlag is one user-toggleable feature's resolved state for a
single member, for the org admin's per-user feature-flags page. Only
features the org itself currently has enabled are ever returned — see
Service.ListUserFeatureFlags.

### `type EntitledUser`

EntitledUser is one user holding a features.<key> permission grant, plus
the contact/preference fields a batch job needs to act on that grant
without a second round-trip per user — used by fan-out jobs (e.g. the
nightly revision digest, internal/jobs/handlers/digest_nightly.go) that
iterate every entitled user rather than resolve one user's FeatureConfig
at a time via Service.Resolve.

## org_flag_audit_db_test.go

### `func TestOrgFeatureFlagChangesAreAudited`

A platform admin's org flag change is audited with the old and new state;
clearing a flag that was never set writes nothing.

nothing to clear

## recap.go

### `const recapFeatureKey, weeklyRecapKey`

Feature/notification keys behind the enrollment prompt. The nightly recap is
a per-user grant (recapFeatureKey); the weekly recap is on for everyone and
only needs its opt-out stored (weeklyRecapKey). Each is "answered" once its
key exists in user_profiles.notifications, the same keys the send jobs honour.

### `type RecapAsk`

RecapAsk says which recap emails the student should be asked about: those
they have not answered yet, once they have enrolled in a course or subscribed
to a path. The nightly question also needs the org to have the feature on and
the student not to hold it already.

### `func (Service) RecapAsk`

RecapAsk resolves the prompt for one student.

### `func (Service) SetRecap`

SetRecap records the student's answers; a nil field is left untouched.
Accepting the nightly recap grants the feature and clears any opt-out;
declining stores the opt-out so they are never asked again. One transaction.

### `type RecapState`

RecapState is what the prompt needs to know about one student.

### `func (Repo) RecapState`

RecapState reads enrollment and which recap questions already have an answer.

### `func (Repo) SetRecap`

SetRecap stores the answers and, when the nightly recap is accepted, its grant.

### `func (Handler) GetRecapPrompt`

GetRecapPrompt handles GET /api/me/recap-prompt.

### `func (Handler) SetRecap`

SetRecap handles PUT /api/me/recap.

## repo.go

### `type configVersions`

configVersions are the feature_config_versions counters a cached FeatureConfig is keyed by.

### `func (Repo) ConfigVersions`

ConfigVersions reads the global, org and user counters in one query; 0 for a scope never bumped.

### `func (Repo) GrantedFeatureKeys`

GrantedFeatureKeys returns every feature_key granted to userID via permissions.
Feature grants are now stored as permission codes (e.g., "features.what_now") in
user_permission_overrides. This queries them directly.

Strip "features." prefix to get the feature key

len("features.") == 9

### `func (Repo) EntitledUserIDs`

EntitledUserIDs returns every active user holding a "features.<featureKey>"
permission grant, for batch jobs that need to fan out over an entitled
cohort rather than resolve one user's config at a time (see EntitledUser's
doc comment). One row per user: when a user has been granted the same key
more than once (re-grant after a revoke), DISTINCT ON keeps only their most
recent grant, which is also where OrgID comes from — user_permission_overrides
carries org_id per grant, same as GrantedFeatureKeys reads from it, just
without that query's per-user WHERE filter.

### `func (Repo) PreviewKeys`

PreviewKeys returns every feature key assigned to a feature group, mapped to
whether userID belongs to one of those groups. A key absent from the map is
released: groups do not affect it.

### `func previewMemberSQL`

previewMemberSQL is true when userExpr belongs to a group that has keyExpr.

### `func previewAllowsSQL`

previewAllowsSQL is true when keyExpr is released or userExpr is in its preview.

### `func (Repo) OrgFeatureOverrides`

OrgFeatureOverrides returns every org_feature_flags row for orgID as a
key->enabled map. A key absent from the map has never been toggled by a
platform admin — callers fall back to the code default (alwaysOrgEnabled).

### `func (Repo) SetOrgFeatureFlag`

SetOrgFeatureFlag upserts a platform admin's org-level on/off decision for
featureKey. Validating featureKey against the toggleable domain is the
caller's job (Service.SetOrgFeatureFlag).

### `func (Repo) ClearOrgFeatureFlag`

ClearOrgFeatureFlag removes an explicit org-level override, reverting the
feature back to its code default. Clearing a flag that is not set audits nothing.

### `func (Repo) requireOrg`

requireOrg returns ErrOrgNotFound unless orgID names an existing org.

### `func (Repo) UserFeatureOverrides`

UserFeatureOverrides returns every user_feature_flags row for (orgID,
userID) as a key->enabled map, same absent-means-default contract as
OrgFeatureOverrides.

### `func (Repo) SetUserFeatureFlag`

SetUserFeatureFlag upserts an org admin's per-member on/off decision for
featureKey. Validating featureKey and that the org has the feature enabled
is the caller's job (Service.SetUserFeatureFlag).

### `func (Repo) ClearUserFeatureFlag`

ClearUserFeatureFlag removes an explicit per-member override, reverting the
member back to the org's default entitlement for that feature.

### `func (Repo) IsActiveOrgMember`

IsActiveOrgMember reports whether userID is an active (non-removed) member
of orgID — the IDOR guard before an org admin can toggle a feature for
someone outside their own org.

### `func (Repo) OrgAIConnectorEnabled`

OrgAIConnectorEnabled reports whether orgID has the AI Connector (MCP)
feature turned on. No row (never toggled, or orgID doesn't exist) defaults
to true — the connector shipped enabled for every org, and toggling it off
is an explicit admin opt-out, not an opt-in.

### `func (Repo) OrgSessionBookingEnabled`

OrgSessionBookingEnabled reports whether orgID has mentor session booking
turned on. Like the AI connector above, no row means "never toggled" and
defaults to true — ad-hoc session scheduling already worked for every org
before the booking domain existed, so shipping it off would silently
withdraw a capability people are already using. The org admin turns it off
explicitly. Mirrors sessions.DefaultConfig().Enabled.

### `func (Repo) UserHasFeature`

UserHasFeature reports whether key is on for userID in any org they belong to,
for background writers that run without a request org (jobs, hooks, digest).
Only valid for keys that no pricing tier gates: it reads the org and member
overrides over the code default, exactly like resolve does for those keys.

### `func UserFeatureSQL`

UserFeatureSQL is UserHasFeature as a boolean SQL expression, for queries that
must gate a join on the flag; userExpr is the SQL holding the user id (e.g. "$1").
key must be a code constant, never user input.

## routes.go

### `type Router`

Router wires the features domain into the main chi router.

### `func New`

New builds the features Router with its full dependency graph.
entitlementsSvc resolves which pricing tier gates the keys in
entitlements.OrgGateKeys/IndividualGateKeys — see Service.Resolve.

### `func (Router) Service`

Service exposes the resolver so non-HTTP surfaces (the MCP server) honour the same flags.

### `func (Router) RequireFeature`

RequireFeature returns middleware that 403s callers not entitled to key.

### `func (Router) RegisterRoutes`

RegisterRoutes mounts feature endpoints under the caller's authenticated group.
The caller must have already applied requireAuth + requireCSRF middleware.

### `func (Router) RegisterOrgAdminRoutes`

RegisterOrgAdminRoutes mounts the org admin's per-member feature-flags
surface: a holder of admin.manage_org in the {id} org grants or revokes a feature for one
member, scoped to features the org itself already has enabled. Distinct
path segment ("user-features") from internal/orgs's own "/members/..."
routes so this package needs no dependency on internal/orgs.

### `func (Router) RegisterPlatformRoutes`

RegisterPlatformRoutes mounts the platform admin's (super_admin) per-org
feature-flags surface and the feature groups (preview cohorts).

## service.go

### `var alwaysOrgEnabled`

alwaysOrgEnabled lists every feature key a platform admin can toggle on/off
per org via org_feature_flags (Service.SetOrgFeatureFlag). A key with no
row in org_feature_flags for a given org defaults to enabled — every org
behaves exactly as before an admin ever touches this table. The keys in
entitlements.OrgGateKeys/IndividualGateKeys are the exception: their
default now comes from the account's pricing tier (see Resolve), and
org_feature_flags/user_feature_flags still override that default exactly
as before.

ai_connector and session_booking are deliberately absent: they keep their
own dedicated org_settings columns (see OrgAIConnectorEnabled/
OrgSessionBookingEnabled) because "enabled" there lives alongside other
policy fields in the same settings blob — folding just the flag into this
generic table would fork that state into two sources of truth. social_auth,
magic_link, ai_features, quizzes, payments, anonymous_tests, multi_org,
profile, and batch_chat are also absent: Resolve never gates on them today,
so there is nothing for a toggle to control yet.

### `var defaultOffKeys`

defaultOffKeys are the alwaysOrgEnabled keys that start disabled: an org has them only after a platform admin
turns them on (an org_feature_flags row with enabled = true).

The Interview hub is default-off for every org: `interview_prep` (mock interview plans, /interview-prep and its
API, the interview-prep MCP tools) and `interview_exp` (Interview Experiences, /interview-exp and its API).
`interview_prep` is its own key, not `practice_ai`, because `practice_ai` also runs /practice and AI question
generation, which stay on. The interview-prep API and page need both keys. `interview_board` has no page yet
and is default-off too, so it does not appear on its own once built.

`role_switch` (pick one of your roles to act as) is default-off and org-only: it is in `alwaysEntitled` but not `userToggleable`, because the `acting_permissions` view checks the org row alone. See `docs/rbac.md`, "Role switching".

### `func defaultEnabled`

defaultEnabled is a key's state for an org with no override row.

### `var alwaysEntitled`

alwaysEntitled is alwaysOrgEnabled minus "what_now" and "revision_digest":
once an org has one of these on, every member is entitled by default (no
plan/add-on to gate behind), unless an org admin explicitly revokes it for
that member via user_feature_flags (Service.SetUserFeatureFlag).

### `var userToggleable`

userToggleable is alwaysEntitled minus "ai_connector" and "session_booking"
— the set of feature keys an org admin can grant/revoke per member via
user_feature_flags. ai_connector/session_booking stay org-gated-only by
design (see their doc comments in repo.go): what a member may do with them
is bounded by other domain-specific limits, not a per-user entitlement, so
exposing a redundant per-user toggle here would just be a second, weaker
copy of a limit already enforced elsewhere.

### `func orgDefault`

orgDefault is key's org-wide state with no override: the org's tier for
OrgGateKeys (gates is empty for individual accounts), else the code default.

### `func orgEnabled`

orgEnabled is one key for one viewer: the org override over fallback. A key in
a feature group (preview, see Repo.PreviewKeys) is off for non-members
whatever the override says; for members it defaults to on, and an org
override can still turn it off.

### `var ErrUnknownFeatureKey, ErrFeatureNotOrgEnabled, ErrNotOrgMember, ...`

Sentinel errors returned by the admin-facing Set/List methods below.

### `const configCachePrefix, configCacheTTL`

configCacheTTL only bounds memory: invalidation is by version (see Resolve).

### `func NewService`

NewService builds the features service; rdb caches resolved configs (see Resolve).

### `func (Service) Resolve`

Resolve returns the user's feature config (see resolve), cached in Redis
under the global/org/user versions the feature_config_versions triggers
bump on every write to an input table: a changed input moves the key, so a
cached config is never served stale. Redis being unreachable only costs the
cache — the config is then resolved from the database.

### `func (Service) resolve`

resolve builds the full feature config for a user. Every key in
alwaysOrgEnabled/alwaysEntitled defaults to on, same as before
org_feature_flags/user_feature_flags existed, EXCEPT the keys in
entitlements.OrgGateKeys/IndividualGateKeys — those default to whatever
the account's pricing tier says (see entitlements.Service.ResolveAccount
for the individual-vs-org axis split), with org_feature_flags/
user_feature_flags still able to override that default same as always. An
explicit override row flips the default for one org or one member.
what_now/revision_digest also stay on the permission-grant mechanism
(GrantedFeatureKeys) for entitlement, gated additionally by the org-level
toggle so a platform admin can still kill either org-wide.

The reads are independent, so they run concurrently — sequentially
they dominated /api/me/features (hit by every page render via bootstrap).

A preview member gets the feature whatever their tier says.

### `func (Service) ListOrgFeatureFlags`

ListOrgFeatureFlags returns the resolved state of every org-toggleable
feature for orgID, for the platform admin's per-org feature-flags page.

### `func (Service) SetOrgFeatureFlag`

SetOrgFeatureFlag records a platform admin's on/off decision for
featureKey within orgID, with a platform audit row.

### `func (Service) ClearOrgFeatureFlag`

ClearOrgFeatureFlag reverts featureKey to its default for orgID, with a platform audit row.

### `func (Service) ListUserFeatureFlags`

ListUserFeatureFlags returns the resolved state of every user-toggleable
feature the org currently has enabled, for one member — for the org
admin's per-user feature-flags dialog. Features the org itself doesn't
have are omitted entirely: there is nothing for the org admin to grant.

### `func (Service) SetUserFeatureFlag`

SetUserFeatureFlag records an org admin's on/off decision for featureKey
for one member. Rejects keys the org hasn't enabled — granting a feature
the org itself doesn't have would create a dangling override that never
takes effect and is confusing to audit later.

### `func (Service) ClearUserFeatureFlag`

ClearUserFeatureFlag reverts featureKey back to the org's default
entitlement for one member.

## service_test.go

### `func newTestService`

newTestService builds a features.Service backed by a real entitlements.Service
over the same pool — defaultOrgID "" means every test org here resolves to
the org axis (never the individual/DefaultOrgID axis), matching what these
tests actually exercise (org_feature_flags/user_feature_flags/grants).

An unreachable Redis exercises the uncached path: every Resolve reads the database.

### `func createTestOrg`

createTestOrg inserts a minimal org and registers cleanup. Returns the org UUID.

### `func createTestUser`

createTestUser inserts a minimal user and registers cleanup. Returns the user UUID.

### `func grantFeature`

grantFeature inserts a "features.<key>" permission override for userID,
mirroring what the RBAC admin UI does for what_now/revision_digest grants.

### `func TestListOrgFeatureFlags_ReportsDefaultAndRejectsUnknownOrg`

The admin list reports each key's no-override state, so Reset shows what the org really falls back to.

## versions_db_test.go

### `func TestConfigVersionsBumpOnInputWrites`

TestConfigVersionsBumpOnInputWrites: each kind of write Resolve depends on moves
the counter of the scope it affects (and only that one), so a cached config
keyed by the counters can never outlive the data it was built from.

`knowledge_memory` is on by default for every org (it left `defaultOffKeys`): it drives the notebook explorer in My learning, so a fresh org sees it without a platform admin. An org row with enabled = false still turns it off, and users can switch it off themselves (`userToggleable`).
