package rewards

import (
	"context"
	"log/slog"
	"time"
)

type Service struct {
	repo *Repo
}

func NewService(repo *Repo) *Service {
	return &Service{repo: repo}
}

func (s *Service) WarmLeaderboards(ctx context.Context) {
	s.repo.WarmLeaderboards(ctx)
}

func (s *Service) AwardXP(ctx context.Context, req AwardXPRequest) AwardResult {
	empty := AwardResult{NewAchievements: []UserAchievement{}}
	if req.XP <= 0 || req.UserID == "" {
		return empty
	}

	newTotal, oldLevel, awarded, err := s.repo.AddXPAndGetTotal(ctx, req)
	if err != nil {
		slog.Error("rewards: add xp", "user", req.UserID, "reason", req.Reason, "err", err)
		return empty
	}
	if !awarded {
		empty.Repeat = req.DedupeKey != ""
		return empty
	}

	newLevel := ComputeLevel(newTotal)
	var levelUp *UserLevel
	if newLevel.Level > oldLevel {
		if updErr := s.repo.UpdateUserLevel(ctx, req.UserID, newLevel); updErr != nil {
			slog.Error("rewards: update level", "user", req.UserID, "err", updErr)
		} else {
			levelUp = &newLevel
		}
	}

	if incrErr := s.repo.IncrementSortedSets(ctx, req, req.XP); incrErr != nil {
		slog.Error("rewards: sorted sets", "user", req.UserID, "err", incrErr)
	}

	if p, fetchErr := s.repo.fetchAndCacheUserProfile(ctx, req.UserID); fetchErr != nil {
		slog.Error("rewards: refresh profile cache", "user", req.UserID, "err", fetchErr)
	} else if p != nil {
		s.repo.SetUserProfileCache(ctx, req.UserID, p.Name, p.AvatarURL, newLevel.Level, newLevel.Name)
	}

	var allBadges []UserAchievement
	events := []string{req.Reason}
	if req.Reason == "module_completed" {
		events = append(events, EventEarlyBird)
	}
	for _, event := range events {
		badges, badgeErr := s.repo.CheckAndGrantBadges(ctx, req.UserID, req.OrgID, event)
		if badgeErr != nil {
			slog.Error("rewards: check badges", "user", req.UserID, "event", event, "err", badgeErr)
			continue
		}
		allBadges = append(allBadges, badges...)
	}

	if levelUp != nil {
		levelBadges, lbErr := s.repo.CheckAndGrantLevelBadges(ctx, req.UserID, req.OrgID, levelUp.Level)
		if lbErr != nil {
			slog.Error("rewards: check level badges", "user", req.UserID, "err", lbErr)
		} else {
			allBadges = append(allBadges, levelBadges...)
		}
	}

	if allBadges == nil {
		allBadges = []UserAchievement{}
	}
	return AwardResult{XPGained: req.XP, NewLevel: levelUp, NewAchievements: allBadges}
}

func (s *Service) GrantEventBadges(ctx context.Context, userID, orgID, event string) []UserAchievement {
	badges, err := s.repo.GrantEventBadges(ctx, userID, orgID, event)
	if err != nil {
		slog.Error("rewards: grant event badges", "user", userID, "event", event, "err", err)
		return []UserAchievement{}
	}
	if badges == nil {
		return []UserAchievement{}
	}
	return badges
}

func (s *Service) CheckStreakMilestones(ctx context.Context, userID, orgID string, newStreakDays int) AwardResult {
	empty := AwardResult{NewAchievements: []UserAchievement{}}

	xp, ok := StreakMilestones[newStreakDays]
	if !ok {
		return empty
	}
	reason := "streak_milestone"
	refType := "streak"
	return s.AwardXP(ctx, AwardXPRequest{
		UserID:  userID,
		OrgID:   orgID,
		Reason:  reason,
		RefType: &refType,
		XP:      xp,
	})
}

func (s *Service) UpdateStreakAndCheckMilestones(ctx context.Context, userID, orgID string) AwardResult {
	newStreak, err := s.repo.UpdateDailyStreak(ctx, userID)
	if err != nil {
		slog.Error("rewards: update daily streak", "user", userID, "err", err)
		return AwardResult{NewAchievements: []UserAchievement{}}
	}
	return s.CheckStreakMilestones(ctx, userID, orgID, newStreak)
}

func (s *Service) GetUserRewardProfile(ctx context.Context, userID string) (UserRewardProfile, error) {
	return s.repo.GetUserRewardProfile(ctx, userID)
}

func (s *Service) GetLeaderboard(ctx context.Context, key string, limit, offset int) ([]LeaderboardEntry, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	return s.repo.GetLeaderboard(ctx, key, limit, offset)
}

func (s *Service) GetUserRank(ctx context.Context, key, userID string) (rank int64, xp float64, err error) {
	r, score, err := s.repo.GetUserRank(ctx, key, userID)
	if err != nil {
		return -1, 0, err
	}
	if r == -1 {
		return -1, 0, nil
	}
	return r + 1, score, nil
}

func (s *Service) ListDefinitions(ctx context.Context) ([]RewardDefinition, error) {
	return s.repo.GetAllDefinitions(ctx)
}

func (s *Service) ScopeInOrg(ctx context.Context, scope, scopeID, orgID string) (bool, error) {
	return s.repo.ScopeInOrg(ctx, scope, scopeID, orgID)
}

func PeriodSince(period string, now time.Time) (time.Time, bool) {
	switch period {
	case "week":
		return now.AddDate(0, 0, -7), true
	case "month":
		return now.AddDate(0, -1, 0), true
	}
	return time.Time{}, false
}

func (s *Service) PeriodLeaderboard(ctx context.Context, orgID string, since time.Time, limit, offset int) ([]LeaderboardEntry, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	return s.repo.PeriodLeaderboard(ctx, orgID, since, limit, offset)
}

func (s *Service) HideIdentities(ctx context.Context, entries []LeaderboardEntry, callerID string) ([]LeaderboardEntry, error) {
	ids := make([]string, len(entries))
	for i, e := range entries {
		ids[i] = e.UserID
	}
	named, err := s.repo.namedLearners(ctx, ids)
	if err != nil {
		return nil, err
	}
	return anonymiseGlobal(entries, callerID, named), nil
}

func (s *Service) PeriodUserRank(ctx context.Context, orgID string, since time.Time, userID string) (int64, float64, error) {
	return s.repo.PeriodUserRank(ctx, orgID, since, userID)
}
