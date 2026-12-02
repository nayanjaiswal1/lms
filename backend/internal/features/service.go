package features

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"

	"golang.org/x/sync/errgroup"

	ent "github.com/mindforge/backend/internal/entitlements"
	"github.com/mindforge/backend/internal/pricing"
)

// alwaysOrgEnabled lists every feature key a platform admin can toggle on/off
// per org via org_feature_flags (Service.SetOrgFeatureFlag). A key with no
// row in org_feature_flags for a given org defaults to enabled — every org
// behaves exactly as before an admin ever touches this table. The keys in
// entitlements.OrgGateKeys/IndividualGateKeys are the exception: their
// default now comes from the account's pricing tier (see Resolve), and
// org_feature_flags/user_feature_flags still override that default exactly
// as before.
//
// ai_connector and session_booking are deliberately absent: they keep their
// own dedicated org_settings columns (see OrgAIConnectorEnabled/
// OrgSessionBookingEnabled) because "enabled" there lives alongside other
// policy fields in the same settings blob — folding just the flag into this
// generic table would fork that state into two sources of truth. social_auth,
// magic_link, ai_features, quizzes, payments, anonymous_tests, multi_org,
// profile, and batch_chat are also absent: Resolve never gates on them today,
// so there is nothing for a toggle to control yet.
var alwaysOrgEnabled = []string{
	"what_now",
	"revision_digest",
	"assessments",
	"courses",
	"practice_ai",
	"flashcards",
	"path_tracker",
	"mentors",
	"certificates",
	"wiki",
	"knowledge_memory",
	"system_design",
	"interview_board",
	"load_test",
	"interview_exp",
	"gitlab_integration",
	"lesson_compiler_bottom_dock",
	"multi_account",
	"path_list_view",
	"captures",
}

// defaultOffKeys are the alwaysOrgEnabled keys that start disabled: an org has them only after a platform admin
// turns them on (an org_feature_flags row with enabled = true).
var defaultOffKeys = []string{"path_list_view", "wiki", "knowledge_memory"}

// defaultEnabled is a key's state for an org with no override row.
func defaultEnabled(key string) bool { return !slices.Contains(defaultOffKeys, key) }

// alwaysEntitled is alwaysOrgEnabled minus "what_now" and "revision_digest":
// once an org has one of these on, every member is entitled by default (no
// plan/add-on to gate behind), unless an org admin explicitly revokes it for
// that member via user_feature_flags (Service.SetUserFeatureFlag).
var alwaysEntitled = []string{
	"assessments",
	"courses",
	"practice_ai",
	"flashcards",
	"path_tracker",
	"mentors",
	"certificates",
	"wiki",
	"knowledge_memory",
	"system_design",
	"interview_board",
	"load_test",
	"interview_exp",
	"gitlab_integration",
	"ai_connector",
	"session_booking",
	"lesson_compiler_bottom_dock",
	"multi_account",
	"path_list_view",
	"captures",
}

// userToggleable is alwaysEntitled minus "ai_connector" and "session_booking"
// — the set of feature keys an org admin can grant/revoke per member via
// user_feature_flags. ai_connector/session_booking stay org-gated-only by
// design (see their doc comments in repo.go): what a member may do with them
// is bounded by other domain-specific limits, not a per-user entitlement, so
// exposing a redundant per-user toggle here would just be a second, weaker
// copy of a limit already enforced elsewhere.
var userToggleable = []string{
	"assessments",
	"courses",
	"practice_ai",
	"flashcards",
	"path_tracker",
	"mentors",
	"certificates",
	"wiki",
	"knowledge_memory",
	"system_design",
	"interview_board",
	"load_test",
	"interview_exp",
	"gitlab_integration",
	"lesson_compiler_bottom_dock",
	"captures",
}

// orgDefault is key's org-wide state with no override: the org's tier for
// OrgGateKeys (gates is empty for individual accounts), else the code default.
func orgDefault(key string, gates ent.GateMap) bool {
	if slices.Contains(ent.OrgGateKeys, key) {
		if v, ok := gates[key]; ok {
			return v
		}
	}
	return defaultEnabled(key)
}

// orgEnabled is one key for one viewer: the org override over fallback. A key in
// a feature group (preview, see Repo.PreviewKeys) is off for non-members
// whatever the override says; for members it defaults to on, and an org
// override can still turn it off.
func orgEnabled(key string, fallback bool, overrides, preview map[string]bool) bool {
	if member, inPreview := preview[key]; inPreview {
		if !member {
			return false
		}
		fallback = true
	}
	if v, ok := overrides[key]; ok {
		return v
	}
	return fallback
}

// Sentinel errors returned by the admin-facing Set/List methods below.
var (
	ErrUnknownFeatureKey    = errors.New("features: unknown feature key")
	ErrFeatureNotOrgEnabled = errors.New("features: org has not enabled this feature")
	ErrNotOrgMember         = errors.New("features: user is not an active member of this org")
	ErrOrgNotFound          = errors.New("features: org not found")
)

const (
	configCachePrefix = "features:config:"
	// configCacheTTL only bounds memory: invalidation is by version (see Resolve).
	configCacheTTL = 30 * time.Minute
)

type Service struct {
	repo         *Repo
	entitlements *ent.Service
	rdb          *redis.Client
}

// NewService builds the features service; rdb caches resolved configs (see Resolve).
func NewService(repo *Repo, entitlementsSvc *ent.Service, rdb *redis.Client) *Service {
	return &Service{repo: repo, entitlements: entitlementsSvc, rdb: rdb}
}

// Resolve returns the user's feature config (see resolve), cached in Redis
// under the global/org/user versions the feature_config_versions triggers
// bump on every write to an input table: a changed input moves the key, so a
// cached config is never served stale. Redis being unreachable only costs the
// cache — the config is then resolved from the database.
func (s *Service) Resolve(ctx context.Context, userID, orgID string) (FeatureConfig, error) {
	v, err := s.repo.ConfigVersions(ctx, userID, orgID)
	if err != nil {
		return FeatureConfig{}, fmt.Errorf("features: resolve: %w", err)
	}
	key := fmt.Sprintf("%s%s:%s:%d:%d:%d", configCachePrefix, orgID, userID, v.Global, v.Org, v.User)
	if raw, err := s.rdb.Get(ctx, key).Bytes(); err == nil {
		var cfg FeatureConfig
		if err := json.Unmarshal(raw, &cfg); err == nil {
			return cfg, nil
		}
	} else if !errors.Is(err, redis.Nil) {
		slog.Warn("features: config cache get", "error", err)
	}
	cfg, err := s.resolve(ctx, userID, orgID)
	if err != nil {
		return FeatureConfig{}, err
	}
	if raw, err := json.Marshal(cfg); err == nil {
		if err := s.rdb.SetEx(ctx, key, raw, configCacheTTL).Err(); err != nil {
			slog.Warn("features: config cache set", "error", err)
		}
	}
	return cfg, nil
}

// resolve builds the full feature config for a user. Every key in
// alwaysOrgEnabled/alwaysEntitled defaults to on, same as before
// org_feature_flags/user_feature_flags existed, EXCEPT the keys in
// entitlements.OrgGateKeys/IndividualGateKeys — those default to whatever
// the account's pricing tier says (see entitlements.Service.ResolveAccount
// for the individual-vs-org axis split), with org_feature_flags/
// user_feature_flags still able to override that default same as always. An
// explicit override row flips the default for one org or one member.
// what_now/revision_digest also stay on the permission-grant mechanism
// (GrantedFeatureKeys) for entitlement, gated additionally by the org-level
// toggle so a platform admin can still kill either org-wide.
func (s *Service) resolve(ctx context.Context, userID, orgID string) (FeatureConfig, error) {
	// The reads are independent, so they run concurrently — sequentially
	// they dominated /api/me/features (hit by every page render via bootstrap).
	var (
		granted          []string
		orgOverrides     map[string]bool
		userOverrides    map[string]bool
		tierID, audience string
		aiConnectorOn    bool
		sessionBookingOn bool
		preview          map[string]bool
	)
	g, gctx := errgroup.WithContext(ctx)
	g.Go(func() (err error) { granted, err = s.repo.GrantedFeatureKeys(gctx, userID); return })
	g.Go(func() (err error) { orgOverrides, err = s.repo.OrgFeatureOverrides(gctx, orgID); return })
	g.Go(func() (err error) { userOverrides, err = s.repo.UserFeatureOverrides(gctx, orgID, userID); return })
	g.Go(func() (err error) { aiConnectorOn, err = s.repo.OrgAIConnectorEnabled(gctx, orgID); return })
	g.Go(func() (err error) { preview, err = s.repo.PreviewKeys(gctx, userID); return })
	g.Go(func() (err error) { sessionBookingOn, err = s.repo.OrgSessionBookingEnabled(gctx, orgID); return })
	g.Go(func() (err error) {
		_, tierID, audience, err = s.entitlements.ResolveAccount(gctx, userID, orgID)
		return
	})
	if err := g.Wait(); err != nil {
		return FeatureConfig{}, fmt.Errorf("features: resolve: %w", err)
	}

	gates, err := s.entitlements.GateMap(ctx, tierID)
	if err != nil {
		return FeatureConfig{}, fmt.Errorf("features: resolve: %w", err)
	}

	orgFeatures := []string{}
	orgFeatureSet := map[string]bool{}
	for _, key := range alwaysOrgEnabled {
		orgGates := ent.GateMap{}
		if audience == pricing.AudienceOrg {
			orgGates = gates
		}
		if orgEnabled(key, orgDefault(key, orgGates), orgOverrides, preview) {
			orgFeatures = append(orgFeatures, key)
			orgFeatureSet[key] = true
		}
	}
	if aiConnectorOn {
		orgFeatures = append(orgFeatures, "ai_connector")
		orgFeatureSet["ai_connector"] = true
	}
	if sessionBookingOn {
		orgFeatures = append(orgFeatures, "session_booking")
		orgFeatureSet["session_booking"] = true
	}

	entitlementList := []string{}
	locked := map[string]bool{}
	for _, key := range alwaysEntitled {
		if !orgFeatureSet[key] {
			continue
		}
		if key == "ai_connector" || key == "session_booking" {
			entitlementList = append(entitlementList, key)
			continue
		}
		enabled := true
		// A preview member gets the feature whatever their tier says.
		tierGated := !preview[key] && audience == pricing.AudienceIndividual && slices.Contains(ent.IndividualGateKeys, key)
		if tierGated {
			enabled = gates.Enabled(key)
		}
		if v, ok := userOverrides[key]; ok {
			enabled = v
		}
		if enabled {
			entitlementList = append(entitlementList, key)
		} else if tierGated {
			locked[key] = true
		}
	}
	for _, key := range granted {
		if orgFeatureSet[key] && !slices.Contains(entitlementList, key) {
			entitlementList = append(entitlementList, key)
			delete(locked, key)
		}
	}

	lockedInfo := map[string]LockedFeatureInfo{}
	if len(locked) > 0 {
		unlock, err := s.entitlements.UnlockInfos(ctx, pricing.AudienceIndividual)
		if err != nil {
			return FeatureConfig{}, fmt.Errorf("features: resolve: %w", err)
		}
		for key := range locked {
			info := unlock.For(key)
			lockedInfo[key] = LockedFeatureInfo{UnlockVia: info.UnlockVia, CTALabel: info.CTALabel, Reason: info.Reason}
		}
	}

	return FeatureConfig{
		OrgFeatures:  orgFeatures,
		Entitlements: entitlementList,
		LockedInfo:   lockedInfo,
	}, nil
}

// ListOrgFeatureFlags returns the resolved state of every org-toggleable
// feature for orgID, for the platform admin's per-org feature-flags page.
func (s *Service) ListOrgFeatureFlags(ctx context.Context, orgID string) ([]OrgFeatureFlag, error) {
	if err := s.repo.requireOrg(ctx, orgID); err != nil {
		return nil, err
	}
	overrides, err := s.repo.OrgFeatureOverrides(ctx, orgID)
	if err != nil {
		return nil, fmt.Errorf("features: list org feature flags: %w", err)
	}
	gates, err := s.entitlements.OrgGateMap(ctx, orgID)
	if err != nil {
		return nil, fmt.Errorf("features: list org feature flags: %w", err)
	}

	flags := make([]OrgFeatureFlag, 0, len(alwaysOrgEnabled))
	for _, key := range alwaysOrgEnabled {
		def := orgDefault(key, gates)
		v, overridden := overrides[key]
		enabled := def
		if overridden {
			enabled = v
		}
		flags = append(flags, OrgFeatureFlag{Key: key, Enabled: enabled, Overridden: overridden, Default: def})
	}
	return flags, nil
}

// SetOrgFeatureFlag records a platform admin's on/off decision for
// featureKey within orgID, with a platform audit row.
func (s *Service) SetOrgFeatureFlag(ctx context.Context, orgID, featureKey string, enabled bool, updatedBy string) error {
	if !slices.Contains(alwaysOrgEnabled, featureKey) {
		return ErrUnknownFeatureKey
	}
	if err := s.repo.requireOrg(ctx, orgID); err != nil {
		return err
	}
	_, err := s.repo.writeAudited(ctx, updatedBy, actionOrgFlagSet, "",
		map[string]string{"org": orgID, "feature": featureKey, "enabled": strconv.FormatBool(enabled)},
		`INSERT INTO org_feature_flags (org_id, feature_key, enabled, updated_by, updated_at)
		 VALUES ($1, $2, $3, $4, now())
		 ON CONFLICT (org_id, feature_key) DO UPDATE
		   SET enabled = EXCLUDED.enabled, updated_by = EXCLUDED.updated_by, updated_at = now()`,
		orgID, featureKey, enabled, updatedBy)
	return err
}

// ClearOrgFeatureFlag reverts featureKey to its default for orgID, with a platform audit row.
func (s *Service) ClearOrgFeatureFlag(ctx context.Context, orgID, featureKey, actorID string) error {
	if !slices.Contains(alwaysOrgEnabled, featureKey) {
		return ErrUnknownFeatureKey
	}
	if err := s.repo.requireOrg(ctx, orgID); err != nil {
		return err
	}
	return s.repo.ClearOrgFeatureFlag(ctx, orgID, featureKey, actorID)
}

// ListUserFeatureFlags returns the resolved state of every user-toggleable
// feature the org currently has enabled, for one member — for the org
// admin's per-user feature-flags dialog. Features the org itself doesn't
// have are omitted entirely: there is nothing for the org admin to grant.
func (s *Service) ListUserFeatureFlags(ctx context.Context, orgID, userID string) ([]UserFeatureFlag, error) {
	isMember, err := s.repo.IsActiveOrgMember(ctx, orgID, userID)
	if err != nil {
		return nil, fmt.Errorf("features: list user feature flags: %w", err)
	}
	if !isMember {
		return nil, ErrNotOrgMember
	}

	orgOverrides, err := s.repo.OrgFeatureOverrides(ctx, orgID)
	if err != nil {
		return nil, fmt.Errorf("features: list user feature flags: %w", err)
	}
	userOverrides, err := s.repo.UserFeatureOverrides(ctx, orgID, userID)
	if err != nil {
		return nil, fmt.Errorf("features: list user feature flags: %w", err)
	}
	preview, err := s.repo.PreviewKeys(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("features: list user feature flags: %w", err)
	}

	flags := []UserFeatureFlag{}
	for _, key := range userToggleable {
		if !orgEnabled(key, defaultEnabled(key), orgOverrides, preview) {
			continue
		}
		v, overridden := userOverrides[key]
		enabled := true
		if overridden {
			enabled = v
		}
		flags = append(flags, UserFeatureFlag{Key: key, Enabled: enabled, Overridden: overridden})
	}
	return flags, nil
}

// SetUserFeatureFlag records an org admin's on/off decision for featureKey
// for one member. Rejects keys the org hasn't enabled — granting a feature
// the org itself doesn't have would create a dangling override that never
// takes effect and is confusing to audit later.
func (s *Service) SetUserFeatureFlag(ctx context.Context, orgID, userID, featureKey string, enabled bool, updatedBy string) error {
	if !slices.Contains(userToggleable, featureKey) {
		return ErrUnknownFeatureKey
	}
	isMember, err := s.repo.IsActiveOrgMember(ctx, orgID, userID)
	if err != nil {
		return fmt.Errorf("features: set user feature flag: %w", err)
	}
	if !isMember {
		return ErrNotOrgMember
	}

	orgOverrides, err := s.repo.OrgFeatureOverrides(ctx, orgID)
	if err != nil {
		return fmt.Errorf("features: set user feature flag: %w", err)
	}
	preview, err := s.repo.PreviewKeys(ctx, userID)
	if err != nil {
		return fmt.Errorf("features: set user feature flag: %w", err)
	}
	if !orgEnabled(featureKey, defaultEnabled(featureKey), orgOverrides, preview) {
		return ErrFeatureNotOrgEnabled
	}

	return s.repo.SetUserFeatureFlag(ctx, orgID, userID, featureKey, enabled, updatedBy)
}

// ClearUserFeatureFlag reverts featureKey back to the org's default
// entitlement for one member.
func (s *Service) ClearUserFeatureFlag(ctx context.Context, orgID, userID, featureKey string) error {
	if !slices.Contains(userToggleable, featureKey) {
		return ErrUnknownFeatureKey
	}
	isMember, err := s.repo.IsActiveOrgMember(ctx, orgID, userID)
	if err != nil {
		return fmt.Errorf("features: clear user feature flag: %w", err)
	}
	if !isMember {
		return ErrNotOrgMember
	}
	return s.repo.ClearUserFeatureFlag(ctx, orgID, userID, featureKey)
}
