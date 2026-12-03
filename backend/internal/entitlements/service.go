package entitlements

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/pricing"
)

type Service struct {
	repo *Repo
	// defaultOrgID is cfg.DefaultOrgID — the shared org every individual
	// (non-customer-org) user belongs to. See ResolveAccount.
	defaultOrgID string
}

func NewService(repo *Repo, defaultOrgID string) *Service {
	return &Service{repo: repo, defaultOrgID: defaultOrgID}
}

// ResolveAccount decides which account a tier check runs against. Every
// individual user shares cfg.DefaultOrgID (there is no per-user personal
// org), so orgID == defaultOrgID means "this is an individual account" —
// the tier and account_id are the user's own. Any other orgID is a real
// customer org: the tier and account_id belong to the org, shared by every
// member. Same shape docs/entitlements.md §3 describes ("account_id
// resolves to a user_id for individual plans or an org_id for org plans").
func (s *Service) ResolveAccount(ctx context.Context, userID, orgID string) (accountID, tierID, audience string, err error) {
	if orgID == "" || orgID == s.defaultOrgID {
		tierID, err = s.repo.UserTier(ctx, userID)
		if err != nil {
			return "", "", "", fmt.Errorf("entitlements: resolve account: %w", err)
		}
		return userID, tierID, pricing.AudienceIndividual, nil
	}
	tierID, err = s.repo.OrgTier(ctx, orgID)
	if err != nil {
		return "", "", "", fmt.Errorf("entitlements: resolve account: %w", err)
	}
	return orgID, tierID, pricing.AudienceOrg, nil
}

// OrgGateMap loads the gate rows behind orgID's org-wide feature defaults. The
// shared individual org has none (each member carries their own tier), so it
// gets an empty map.
func (s *Service) OrgGateMap(ctx context.Context, orgID string) (GateMap, error) {
	if orgID == s.defaultOrgID {
		return GateMap{}, nil
	}
	tierID, err := s.repo.OrgTier(ctx, orgID)
	if err != nil {
		return nil, fmt.Errorf("entitlements: org gate map: %w", err)
	}
	return s.GateMap(ctx, tierID)
}

// GateMap holds tierID's plan_limits gate rows. No row (feature_key not in
// the seeded allowlist, or tier never configured) defaults to enabled, same
// "absent means unrestricted" convention as every other override table in
// this codebase — a key only ever restricts once an admin has seeded a row.
type GateMap map[string]bool

// Enabled reports whether featureKey is on for the tier this map was loaded for.
func (g GateMap) Enabled(featureKey string) bool {
	enabled, found := g[featureKey]
	return !found || enabled
}

// GateMap loads every gate row for tierID in one query.
func (s *Service) GateMap(ctx context.Context, tierID string) (GateMap, error) {
	gates, err := s.repo.GateMap(ctx, tierID)
	if err != nil {
		return nil, fmt.Errorf("entitlements.GateMap: %w", err)
	}
	return GateMap(gates), nil
}

// UnlockInfos builds the "how do I get this" contract for every gated-off
// feature in audience — keyed by feature_key, from the lowest tier granting it.
type UnlockInfos struct {
	audience string
	tiers    map[string]string
}

// UnlockInfos loads the lowest unlocking tier per feature for audience in one query.
func (s *Service) UnlockInfos(ctx context.Context, audience string) (UnlockInfos, error) {
	tiers, err := s.repo.FirstUnlockingTiers(ctx, audience)
	if err != nil {
		return UnlockInfos{}, fmt.Errorf("entitlements.UnlockInfos: %w", err)
	}
	return UnlockInfos{audience: audience, tiers: tiers}, nil
}

// For returns the unlock contract for featureKey.
func (u UnlockInfos) For(featureKey string) UnlockInfo {
	tierName, found := u.tiers[featureKey]
	if !found {
		return UnlockInfo{UnlockVia: "plan", CTALabel: "Contact us", Reason: "Not available on any current plan."}
	}
	if u.audience == pricing.AudienceOrg {
		return UnlockInfo{
			UnlockVia: "plan",
			CTALabel:  "Ask your admin to upgrade",
			Reason:    fmt.Sprintf("Available on the %s plan.", tierName),
		}
	}
	return UnlockInfo{
		UnlockVia: "plan",
		CTALabel:  fmt.Sprintf("Upgrade to %s", tierName),
		Reason:    fmt.Sprintf("Available on the %s plan.", tierName),
	}
}

// TierName exposes the display name for tierID — see Repo.TierName.
func (s *Service) TierName(ctx context.Context, tierID string) (string, error) {
	return s.repo.TierName(ctx, tierID)
}

// QuotaLimit exposes the raw plan_limits quota row for a domain package
// (labs) to enforce against — see docs/entitlements.md §6's "each domain
// package still owns its own call site" reasoning: this stays a lookup, not
// a check, so labs can combine it with its own live/accrued usage query.
func (s *Service) QuotaLimit(ctx context.Context, tierID, featureKey string) (limit int, period string, found bool, err error) {
	return s.repo.QuotaLimit(ctx, tierID, featureKey)
}

// OrgQuotaLimit is the quota limit of orgID's tier for featureKey. found=false
// means unlimited.
func (s *Service) OrgQuotaLimit(ctx context.Context, orgID, featureKey string) (limit int64, found bool, err error) {
	tierID, err := s.repo.OrgTier(ctx, orgID)
	if err != nil {
		return 0, false, fmt.Errorf("entitlements.OrgQuotaLimit: %w", err)
	}
	n, _, found, err := s.repo.QuotaLimit(ctx, tierID, featureKey)
	return int64(n), found, err
}

// OrgTierInfo returns orgID's tier id and display name.
func (s *Service) OrgTierInfo(ctx context.Context, orgID string) (id, name string, err error) {
	id, err = s.repo.OrgTier(ctx, orgID)
	if err != nil {
		return "", "", fmt.Errorf("entitlements.OrgTierInfo: %w", err)
	}
	name, err = s.repo.TierName(ctx, id)
	if err != nil {
		return "", "", fmt.Errorf("entitlements.OrgTierInfo: %w", err)
	}
	return id, name, nil
}

// MonthlySecondsUsed and AddMonthlySeconds back the lab_hours quota:
// labs.Service reads the former before starting a session, and its usage
// writer (RecordSessionContainerUsage/Batch) calls the latter once a session
// closes and its real duration is known.
func (s *Service) MonthlySecondsUsed(ctx context.Context, accountID, featureKey string) (int64, error) {
	return s.repo.GetMonthlySecondsUsed(ctx, accountID, featureKey)
}

func (s *Service) AddMonthlySeconds(ctx context.Context, accountID, featureKey string, seconds int64) error {
	return s.repo.AddMonthlySeconds(ctx, accountID, featureKey, seconds)
}

// ─── Platform admin ──────────────────────────────────────────────────────

// ListPlanLimits returns tierID's rows for the fixed allowlist only —
// including keys with no row yet (defaulted to enabled/unlimited) — so the
// admin editor always shows every editable key, not just the ones already
// configured.
func (s *Service) ListPlanLimits(ctx context.Context, tierID string) ([]PlanLimit, error) {
	audience, err := s.repo.TierAudience(ctx, tierID)
	if err != nil {
		return nil, fmt.Errorf("%w", ErrInvalidTier)
	}

	existing, err := s.repo.ListPlanLimits(ctx, tierID)
	if err != nil {
		return nil, fmt.Errorf("entitlements.ListPlanLimits: %w", err)
	}
	byKey := make(map[string]PlanLimit, len(existing))
	for _, pl := range existing {
		byKey[pl.FeatureKey] = pl
	}

	gateKeys := IndividualGateKeys
	if audience == pricing.AudienceOrg {
		gateKeys = OrgGateKeys
	}

	out := make([]PlanLimit, 0, len(gateKeys)+len(QuotaKeys))
	for _, key := range gateKeys {
		if pl, ok := byKey[key]; ok {
			out = append(out, pl)
			continue
		}
		enabled := true
		out = append(out, PlanLimit{TierID: tierID, FeatureKey: key, Kind: KindGate, BoolValue: &enabled})
	}
	quotaKeys := QuotaKeys
	if audience == pricing.AudienceOrg {
		quotaKeys = OrgQuotaKeys
	}
	for _, key := range quotaKeys {
		if pl, ok := byKey[key]; ok {
			out = append(out, pl)
		}
	}
	return out, nil
}

// UpsertPlanLimit validates feature_key against the fixed allowlist for
// tierID's audience and kind consistency before writing — the admin editor
// can only ever set a value on a key something actually reads.
func (s *Service) UpsertPlanLimit(ctx context.Context, pl PlanLimit, updatedBy string) error {
	audience, err := s.repo.TierAudience(ctx, pl.TierID)
	if err != nil {
		return ErrInvalidTier
	}

	gateKeys := IndividualGateKeys
	if audience == pricing.AudienceOrg {
		gateKeys = OrgGateKeys
	}

	switch {
	case slices.Contains(gateKeys, pl.FeatureKey):
		if pl.Kind != KindGate || pl.BoolValue == nil {
			return fmt.Errorf("%w: %s is a gate key", ErrUnknownFeatureKey, pl.FeatureKey)
		}
		pl.NumericValue, pl.Period = nil, nil
	case (audience == pricing.AudienceIndividual && slices.Contains(QuotaKeys, pl.FeatureKey)) ||
		(audience == pricing.AudienceOrg && slices.Contains(OrgQuotaKeys, pl.FeatureKey)):
		if pl.Kind != KindQuota || pl.NumericValue == nil || pl.Period == nil {
			return fmt.Errorf("%w: %s is a quota key", ErrUnknownFeatureKey, pl.FeatureKey)
		}
		if err := validateQuota(pl.FeatureKey, *pl.NumericValue, *pl.Period); err != nil {
			return err
		}
		pl.BoolValue = nil
	default:
		return ErrUnknownFeatureKey
	}

	return s.repo.UpsertPlanLimit(ctx, pl, updatedBy)
}

// validateQuota rejects values no reader can honour. The session limit must
// let the user sign in at all.
func validateQuota(key string, value int, period string) error {
	if key == auth.LoginSessionsQuotaKey {
		if period != PeriodConcurrent {
			return fmt.Errorf("%w: %s is a concurrent limit", ErrInvalidLimit, key)
		}
		return validateSessionLimit(value)
	}
	if value < 0 {
		return fmt.Errorf("%w: %s cannot be negative", ErrInvalidLimit, key)
	}
	if key == StorageQuotaKey && period != PeriodTotal {
		return fmt.Errorf("%w: %s is a running total", ErrInvalidLimit, key)
	}
	return nil
}

func validateSessionLimit(n int) error {
	if n < auth.MinLoginSessions || n > auth.MaxLoginSessions {
		return fmt.Errorf("%w: session limit must be %d-%d", ErrInvalidLimit, auth.MinLoginSessions, auth.MaxLoginSessions)
	}
	return nil
}

// SetSessionLimitOverride gives one user their own sign-in session limit; nil
// returns them to their plan's. It applies from their next sign-in.
func (s *Service) SetSessionLimitOverride(ctx context.Context, userID string, limit *int, actorID string) error {
	if _, err := uuid.Parse(userID); err != nil {
		return ErrInvalidAccountIDs
	}
	if limit != nil {
		if err := validateSessionLimit(*limit); err != nil {
			return err
		}
	}
	return s.repo.SetSessionLimitOverride(ctx, userID, limit, actorID)
}

// SearchUsers finds users by email/name fragment; query must be at least 2
// characters so the admin list is never an unfiltered dump of every account.
func (s *Service) SearchUsers(ctx context.Context, query string) ([]AccountUser, error) {
	query = strings.TrimSpace(query)
	if len(query) < minUserSearchLen {
		return nil, ErrSearchTooShort
	}
	return s.repo.SearchUsers(ctx, query, userSearchLimit)
}

// SetAccountTier assigns tierID to a user or an org, rejecting a tier from
// the wrong audience (an org can't be put on an individual plan and vice
// versa). The change and its audit row commit together.
func (s *Service) SetAccountTier(ctx context.Context, kind, accountID, tierID, reason, changedBy string) error {
	_, err := s.assignTier(ctx, kind, []string{accountID}, tierID, reason, changedBy)
	return err
}

// SetUsersTier moves up to MaxBulkTierAccounts users to an individual tier in
// one transaction and returns how many actually changed. Duplicate ids collapse.
func (s *Service) SetUsersTier(ctx context.Context, userIDs []string, tierID, reason, changedBy string) (int, error) {
	if len(userIDs) > MaxBulkTierAccounts {
		return 0, fmt.Errorf("%w: at most %d accounts per request", ErrInvalidAccountIDs, MaxBulkTierAccounts)
	}
	return s.assignTier(ctx, accountKindUser, userIDs, tierID, reason, changedBy)
}

// TierHistory returns the latest tier changes of one account.
func (s *Service) TierHistory(ctx context.Context, kind, accountID string) ([]TierChange, error) {
	if _, err := uuid.Parse(accountID); err != nil {
		return nil, ErrInvalidAccountIDs
	}
	return s.repo.TierHistory(ctx, kind, accountID)
}

// assignTier is the one validate-then-write path behind the single, org and
// bulk tier changes: it checks ids, reason and tier audience before touching
// the DB, then Repo.ApplyTierChanges writes the change and audit atomically.
func (s *Service) assignTier(ctx context.Context, kind string, ids []string, tierID, reason, changedBy string) (int, error) {
	reason = strings.TrimSpace(reason)
	if utf8.RuneCountInString(reason) > maxTierReasonLen {
		return 0, ErrReasonTooLong
	}
	unique := make([]string, 0, len(ids))
	seen := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		parsed, err := uuid.Parse(id)
		if err != nil {
			return 0, ErrInvalidAccountIDs
		}
		canonical := parsed.String()
		if _, dup := seen[canonical]; !dup {
			seen[canonical] = struct{}{}
			unique = append(unique, canonical)
		}
	}
	if len(unique) == 0 {
		return 0, ErrInvalidAccountIDs
	}

	audience, err := s.repo.TierAudience(ctx, tierID)
	if err != nil {
		return 0, ErrInvalidTier
	}
	want := pricing.AudienceIndividual
	if kind == accountKindOrg {
		want = pricing.AudienceOrg
	}
	if audience != want {
		return 0, ErrInvalidTier
	}
	return s.repo.ApplyTierChanges(ctx, kind, unique, tierID, reason, changedBy)
}
