package features

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"github.com/redis/go-redis/v9"

	"golang.org/x/sync/errgroup"

	ent "github.com/mindforge/backend/internal/entitlements"
	"github.com/mindforge/backend/internal/pricing"
)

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
	"interview_prep",
	"gitlab_integration",
	"lesson_compiler_bottom_dock",
	"multi_account",
	"path_list_view",
	"notebook_timeline",
	"captures",
	"role_switch",
}

var defaultOffKeys = []string{"role_switch", "path_list_view", "notebook_timeline", "wiki", "knowledge_memory", "interview_exp", "interview_prep", "interview_board"}

func defaultEnabled(key string) bool { return !slices.Contains(defaultOffKeys, key) }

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
	"interview_prep",
	"gitlab_integration",
	"ai_connector",
	"session_booking",
	"lesson_compiler_bottom_dock",
	"multi_account",
	"path_list_view",
	"notebook_timeline",
	"captures",
	"role_switch",
}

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
	"interview_prep",
	"gitlab_integration",
	"lesson_compiler_bottom_dock",
	"captures",
}

func orgDefault(key string, gates ent.GateMap) bool {
	if slices.Contains(ent.OrgGateKeys, key) {
		if v, ok := gates[key]; ok {
			return v
		}
	}
	return defaultEnabled(key)
}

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

var (
	ErrUnknownFeatureKey    = errors.New("features: unknown feature key")
	ErrFeatureNotOrgEnabled = errors.New("features: org has not enabled this feature")
	ErrNotOrgMember         = errors.New("features: user is not an active member of this org")
	ErrOrgNotFound          = errors.New("features: org not found")
)

const (
	configCachePrefix = "features:config:"

	configCacheTTL = 30 * time.Minute
)

type Service struct {
	repo         *Repo
	entitlements *ent.Service
	rdb          *redis.Client
}

func NewService(repo *Repo, entitlementsSvc *ent.Service, rdb *redis.Client) *Service {
	return &Service{repo: repo, entitlements: entitlementsSvc, rdb: rdb}
}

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

func (s *Service) resolve(ctx context.Context, userID, orgID string) (FeatureConfig, error) {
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

func (s *Service) SetOrgFeatureFlag(ctx context.Context, orgID, featureKey string, enabled bool, updatedBy string) error {
	if !slices.Contains(alwaysOrgEnabled, featureKey) {
		return ErrUnknownFeatureKey
	}
	if err := s.repo.requireOrg(ctx, orgID); err != nil {
		return err
	}
	return s.repo.SetOrgFeatureFlag(ctx, orgID, featureKey, enabled, updatedBy)
}

func (s *Service) ClearOrgFeatureFlag(ctx context.Context, orgID, featureKey, actorID string) error {
	if !slices.Contains(alwaysOrgEnabled, featureKey) {
		return ErrUnknownFeatureKey
	}
	if err := s.repo.requireOrg(ctx, orgID); err != nil {
		return err
	}
	return s.repo.ClearOrgFeatureFlag(ctx, orgID, featureKey, actorID)
}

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
