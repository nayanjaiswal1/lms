# backend/internal/entitlements

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## handler.go

### `func (Handler) GetMyUsage`

GetMyUsage returns the current account's quota standing for every
numeric, month-bucketed limit its tier has — concurrent-style limits
(lab_sessions_concurrent) are live state owned by the domain package
(labs) and not reported here; a tier with no limit for a key is simply
omitted (unlimited).

### `func (Handler) AdminListPlanLimits`

─── Platform admin (super_admin) ───────────────────────────────────────────

AdminListPlanLimits returns every editable plan_limits row (existing or
defaulted) for the tier in the {tierID} URL param.

### `func (Handler) AdminSetPlanLimit`

AdminSetPlanLimit writes one gate or quota row for {tierID}/{key}.

### `func (Handler) AdminSearchUsers`

AdminSearchUsers lists users matching ?search= (min 2 chars) with their tier.

### `func (Handler) AdminBulkSetUsersTier`

AdminBulkSetUsersTier moves many users to one individual tier atomically.

### `func (Handler) AdminUserTierHistory`

AdminUserTierHistory returns the latest tier changes of the user in {id}.

### `type setSessionLimitRequest`

Limit is the override; null returns the user to their plan's limit.

### `func (Handler) AdminSetUserSessionLimit`

AdminSetUserSessionLimit sets or clears the {id} user's sign-in session limit.

### `func (Handler) AdminSetUserTier`

AdminSetUserTier assigns a pricing tier to the individual account in the
{id} URL param.

### `func (Handler) AdminSetOrgTier`

AdminSetOrgTier assigns a pricing tier to the org in the {id} URL param.

## models.go

### `package`

Package entitlements links pricing_tiers (migration 004, marketing-only)
to real enforcement: which tier an account is on, and what that tier
allows. See docs/entitlements.md for the full design and what's
deliberately not built yet.

### `const PeriodDay, PeriodMonth, PeriodConcurrent, ...`

PeriodTotal is a running total that never resets (stored bytes).

### `const StorageQuotaKey`

StorageQuotaKey is the org-tier byte limit on course files; usage_counters
holds the bytes in use under the same key.

### `var OrgGateKeys, IndividualGateKeys, QuotaKeys, ...`

OrgGateKeys and IndividualGateKeys are the fixed, known feature_key
allowlists for kind=gate plan_limits rows — one key per axis (org tier vs
individual tier), matching which resolver actually reads it
(features.Service.Resolve, see its DefaultOrgID branch). Admin writes
reject any feature_key outside these lists: a row nothing reads is dead
config, not a feature.

what_now/revision_digest are deliberately excluded: they're per-user
opt-in beta grants (features.Service's GrantedFeatureKeys mechanism),
"no unlock path to advertise" per frontend/lib/features.ts's
REVISION_DIGEST comment — tier-gating them would contradict that.

QuotaKeys are individual-tier only. Readers: labs.Service for the lab
keys (StartSession pre-check, RecordSessionContainerUsage accrual) and
auth's createSessionFamily for the sign-in session limit.

OrgQuotaKeys are the org-tier quota keys; orgstorage enforces storage_bytes.

### `const minUserSearchLen, userSearchLimit, MaxBulkTierAccounts, ...`

MaxBulkTierAccounts caps one bulk tier change.

### `type TierChange`

TierChange is one audit row of an account's tier history.

### `type AccountUser`

AccountUser is one row of the platform admin's user search: enough to pick
a student and see which individual tier they are on.

SessionLimitOverride is nil when the user follows their plan's limit.

### `type PlanLimit`

PlanLimit is one (tier, feature_key) row — the admin-editable unit.

### `type UnlockInfo`

UnlockInfo mirrors frontend/lib/features.ts's LockedFeatureInfo shape
(UnlockVia/CTALabel/Reason) without importing the features package — see
features.Service.Resolve, which converts this 1:1 into its own
LockedFeatureInfo to avoid an entitlements<->features import cycle.

### `type UsageStatus`

UsageStatus is one quota key's current standing for an account, for the
"My Plan" usage bars (GET /api/me/usage).

## platform_audit_db_test.go

### `func TestPlatformMutationsAreAudited`

Every tier or plan-limit change a platform admin makes lands in
platform_audit_logs, and a no-op does not.

no-op

## repo.go

### `func (Repo) UserTier`

UserTier returns userID's current pricing_tiers.id.

### `func (Repo) OrgTier`

OrgTier returns orgID's current pricing_tiers.id.

### `func (Repo) TierName`

TierName returns the pricing_tiers.name for tierID, for display (e.g. the
"My Plan" page's current-tier badge).

### `func (Repo) TierAudience`

TierAudience returns the pricing_tiers.audience for tierID, or
pgx.ErrNoRows if tierID doesn't exist — the caller's guard before pointing
a user or org at a tier of the wrong audience.

### `func (Repo) ApplyTierChanges`

ApplyTierChanges moves every account in ids (of kind) to tierID and records
one account_tier_changes row per account whose tier actually changed, all in
one transaction. Accounts already on tierID are skipped. Any id that does not
exist aborts the whole call with ErrUnknownAccount. Returns the number changed.

### `func (Repo) TierHistory`

TierHistory returns the latest tier changes of one account, newest first.

### `func (Repo) SearchUsers`

SearchUsers finds users whose email or name contains query (case-insensitive),
with the pricing tier each is on. The caller bounds query length and limit.

### `func (Repo) SetSessionLimitOverride`

SetSessionLimitOverride sets (or, with nil, clears) userID's sign-in session
limit override and records the platform audit row in the same transaction.
An unchanged value writes nothing.

### `func escapeLike`

escapeLike makes LIKE wildcards in a user-typed search literal.

### `func (Repo) GateMap`

GateMap returns tierID's gate-kind plan_limits rows keyed by feature_key.
A key with no row is absent from the map (callers treat that as enabled).

### `func (Repo) QuotaLimit`

QuotaLimit reads one quota-kind plan_limits row. found=false means
unlimited — no row restricts featureKey for this tier.

### `func (Repo) FirstUnlockingTiers`

FirstUnlockingTiers maps each gated feature_key in audience to the tier that
grants it, preferring a tier on sale (`cta_disabled = false`) and then the
lowest position, with whether that tier is on sale. Keys no tier grants are
absent.

### `func (Repo) ListPlanLimits`

ListPlanLimits returns every plan_limits row for tierID, for the admin
limits editor.

### `func (Repo) UpsertPlanLimit`

UpsertPlanLimit writes one gate or quota row. Validating feature_key
against the allowlist and kind/audience consistency is the caller's job
(Service.UpsertPlanLimit).

### `func currentMonthBounds`

currentMonthBounds returns [start, end) for the calendar month now() falls
in, in UTC — the bucket key every lab_hours row for "this month" shares.

### `func (Repo) GetMonthlySecondsUsed`

GetMonthlySecondsUsed returns accountID's used_count (container-seconds)
for featureKey in the current calendar month, 0 if no row exists yet.

### `func (Repo) AddMonthlySeconds`

AddMonthlySeconds accrues seconds container-usage onto accountID's current
month bucket for featureKey, creating the row on first use. No limit check
here — the pre-flight read (GetMonthlySecondsUsed, called before the
session that produces this usage starts) is where enforcement happens; see
docs/entitlements.md §6's note on continuous usage accruing after the
fact.

## routes.go

### `type Router`

Router wires the entitlements domain into the main chi router.

### `func New`

New builds the entitlements Router with its full dependency graph.
defaultOrgID is cfg.DefaultOrgID — see Service.ResolveAccount.

### `func (Router) RegisterRoutes`

RegisterRoutes mounts the current-account usage endpoint under the
caller's authenticated group.

### `func (Router) RegisterPlatformRoutes`

RegisterPlatformRoutes mounts the platform admin's plan limits editor (super_admin) and
tier-assignment endpoints (platform staff).

## service.go

### `type Service`

defaultOrgID is cfg.DefaultOrgID — the shared org every individual
(non-customer-org) user belongs to. See ResolveAccount.

### `func (Service) ResolveAccount`

ResolveAccount decides which account a tier check runs against. Every
individual user shares cfg.DefaultOrgID (there is no per-user personal
org), so orgID == defaultOrgID means "this is an individual account" —
the tier and account_id are the user's own. Any other orgID is a real
customer org: the tier and account_id belong to the org, shared by every
member. Same shape docs/entitlements.md §3 describes ("account_id
resolves to a user_id for individual plans or an org_id for org plans").

### `func (Service) OrgGateMap`

OrgGateMap loads the gate rows behind orgID's org-wide feature defaults. The
shared individual org has none (each member carries their own tier), so it
gets an empty map.

### `type GateMap`

GateMap holds tierID's plan_limits gate rows. No row (feature_key not in
the seeded allowlist, or tier never configured) defaults to enabled, same
"absent means unrestricted" convention as every other override table in
this codebase — a key only ever restricts once an admin has seeded a row.

### `func (GateMap) Enabled`

Enabled reports whether featureKey is on for the tier this map was loaded for.

### `func (Service) GateMap`

GateMap loads every gate row for tierID in one query.

### `type UnlockInfos`

UnlockInfos builds the "how do I get this" contract for every gated-off
feature in audience — keyed by feature_key, from the lowest tier granting it.

### `func (Service) UnlockInfos`

UnlockInfos loads the lowest unlocking tier per feature for audience in one query.

### `func (UnlockInfos) For`

For returns the unlock contract for featureKey. It only says "Upgrade to X"
when X is on sale; a tier still behind a disabled CTA reads "Planned for the X
plan, which is not on sale yet" with a "See plans" label, so the lock overlay
never offers a purchase that /billing cannot complete (QA #651).

### `func (Service) TierName`

TierName exposes the display name for tierID — see Repo.TierName.

### `func (Service) QuotaLimit`

QuotaLimit exposes the raw plan_limits quota row for a domain package
(labs) to enforce against — see docs/entitlements.md §6's "each domain
package still owns its own call site" reasoning: this stays a lookup, not
a check, so labs can combine it with its own live/accrued usage query.

### `func (Service) OrgQuotaLimit`

OrgQuotaLimit is the quota limit of orgID's tier for featureKey. found=false
means unlimited.

### `func (Service) OrgTierInfo`

OrgTierInfo returns orgID's tier id and display name.

### `func (Service) MonthlySecondsUsed`

MonthlySecondsUsed and AddMonthlySeconds back the lab_hours quota:
labs.Service reads the former before starting a session, and its usage
writer (RecordSessionContainerUsage/Batch) calls the latter once a session
closes and its real duration is known.

### `func (Service) ListPlanLimits`

─── Platform admin ──────────────────────────────────────────────────────

ListPlanLimits returns tierID's rows for the fixed allowlist only —
including keys with no row yet (defaulted to enabled/unlimited) — so the
admin editor always shows every editable key, not just the ones already
configured.

### `func (Service) UpsertPlanLimit`

UpsertPlanLimit validates feature_key against the fixed allowlist for
tierID's audience and kind consistency before writing — the admin editor
can only ever set a value on a key something actually reads.

### `func validateQuota`

validateQuota rejects values no reader can honour. The session limit must
let the user sign in at all.

### `func (Service) SetSessionLimitOverride`

SetSessionLimitOverride gives one user their own sign-in session limit; nil
returns them to their plan's. It applies from their next sign-in.

### `func (Service) SearchUsers`

SearchUsers finds users by email/name fragment; query must be at least 2
characters so the admin list is never an unfiltered dump of every account.

### `func (Service) SetAccountTier`

SetAccountTier assigns tierID to a user or an org, rejecting a tier from
the wrong audience (an org can't be put on an individual plan and vice
versa). The change and its audit row commit together.

### `func (Service) SetUsersTier`

SetUsersTier moves up to MaxBulkTierAccounts users to an individual tier in
one transaction and returns how many actually changed. Duplicate ids collapse.

### `func (Service) TierHistory`

TierHistory returns the latest tier changes of one account.

### `func (Service) assignTier`

assignTier is the one validate-then-write path behind the single, org and
bulk tier changes: it checks ids, reason and tier audience before touching
the DB, then Repo.ApplyTierChanges writes the change and audit atomically.

## session_limit_db_test.go

### `func TestSetSessionLimitOverride`

set, repeat (no-op), clear: two real changes, two audit rows.

## tier_change_db_test.go

### `func TestSetUsersTier_WritesAuditAtomically`

Single change writes exactly one audit row.

No-op writes nothing.

Bulk with an unknown id changes nothing.

Bulk dedupes and skips accounts already on the tier.

An org tier is rejected for a user.

## accounttier/accounttier.go

### `var Tables`

Maps an account kind to the table holding its tier_id. Values are constants,
never user input, so interpolating them into SQL is safe.

### `func ReplaceTx`

Changes the plan only if the account still has the expected one, so a plan set by an admin in the meantime stays. It is its own package so that `privacy` and `subscriptions/ending` can use it without importing `entitlements`, which would be a cycle.
