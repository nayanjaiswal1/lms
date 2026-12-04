package labs

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	DebugUIOld = "old"
	DebugUINew = "new"
)

var DebugUIModes = []string{DebugUIOld, DebugUINew}

func resolveDebugUI(raw *string) string {
	if raw != nil && *raw == DebugUINew {
		return DebugUINew
	}
	return DebugUIOld
}

func missionOn(hasKind bool, debugUI string) bool {
	return hasKind && debugUI == DebugUINew
}

const (
	ActivityTabAway  = "tab_away"
	ActivityPaste    = "paste"
	ActivityFileOpen = "file_open"
)

const (
	ActivityMaxBatch = 50

	ActivityMaxPerSession = 2000

	ActivityMaxDetail = 200

	ActivityMaxValue = 24 * 60 * 60 * 1000

	ActivityPostCooldown = 2 * time.Second

	ActivityRecentLimit = 100

	ActivityFilesLimit = 50
)

type ActivityEventInput struct {
	Type   string `json:"type"`
	Detail string `json:"detail"`
	Value  int    `json:"value"`
}

type ActivityEvent struct {
	Type       string    `json:"type"`
	Detail     string    `json:"detail"`
	Value      int       `json:"value"`
	OccurredAt time.Time `json:"occurred_at"`
}

type ActivityFile struct {
	Path  string `json:"path"`
	Opens int    `json:"opens"`
}

type ActivitySummary struct {
	TabAwayCount   int             `json:"tab_away_count"`
	TabAwayTotalMs int64           `json:"tab_away_total_ms"`
	PasteCount     int             `json:"paste_count"`
	PasteChars     int64           `json:"paste_chars"`
	FilesOpened    []ActivityFile  `json:"files_opened"`
	Recent         []ActivityEvent `json:"recent"`
}

func normalizeActivity(in []ActivityEventInput) ([]ActivityEventInput, error) {
	if len(in) == 0 || len(in) > ActivityMaxBatch {
		return nil, ErrInvalidActivity
	}
	out := make([]ActivityEventInput, 0, len(in))
	for _, e := range in {
		e.Value = max(0, min(e.Value, ActivityMaxValue))
		switch e.Type {
		case ActivityFileOpen:
			e.Detail = strings.TrimSpace(e.Detail)
			if e.Detail == "" || utf8.RuneCountInString(e.Detail) > ActivityMaxDetail {
				return nil, ErrInvalidActivity
			}
			e.Value = 0
		case ActivityTabAway, ActivityPaste:
			e.Detail = ""
		default:
			return nil, ErrInvalidActivity
		}
		out = append(out, e)
	}
	return out, nil
}

func (s *Service) missionContext(ctx context.Context, sessionID, userID string) (*LabSession, error) {
	session, err := s.repo.GetSession(ctx, sessionID, userID)
	if err != nil {
		return nil, fmt.Errorf("labs.missionContext: %w", err)
	}
	if err := s.requireMission(ctx, session); err != nil {
		return nil, err
	}
	return session, nil
}

func (s *Service) requireMission(ctx context.Context, session *LabSession) error {
	lab, err := s.repo.GetLabForPlacement(ctx, session.LabID, session.OrgID)
	if err != nil {
		return fmt.Errorf("labs.requireMission: %w", err)
	}
	_, hasKind := kindFor(lab)
	cfg, err := s.repo.GetOrgConfig(ctx, session.OrgID)
	if err != nil {
		return fmt.Errorf("labs.requireMission: %w", err)
	}
	if !missionOn(hasKind, cfg.DebugUI) {
		return ErrMissionUIDisabled
	}
	return nil
}

func (s *Service) DebugUIFor(ctx context.Context, orgID string) (string, error) {
	cfg, err := s.repo.GetOrgConfig(ctx, orgID)
	if err != nil {
		return "", fmt.Errorf("labs.Service.DebugUIFor: %w", err)
	}
	return cfg.DebugUI, nil
}

func (s *Service) StartMission(ctx context.Context, sessionID, userID string) (*LabSession, error) {
	session, err := s.missionContext(ctx, sessionID, userID)
	if err != nil {
		return nil, fmt.Errorf("labs.Service.StartMission: %w", err)
	}
	if err := s.requireSessionLive(ctx, session); err != nil {
		return nil, fmt.Errorf("labs.Service.StartMission: %w", err)
	}
	if session.MissionStartedAt != nil {
		return session, nil
	}
	if session.Status != SessionStatusRunning {
		return nil, ErrSessionNotRunning
	}
	if err := s.repo.StartMission(ctx, sessionID, userID); err != nil {
		return nil, fmt.Errorf("labs.Service.StartMission: %w", err)
	}
	started, err := s.repo.GetSession(ctx, sessionID, userID)
	if err != nil {
		return nil, fmt.Errorf("labs.Service.StartMission: reload: %w", err)
	}
	return started, nil
}

func (s *Service) RecordActivity(ctx context.Context, sessionID, userID string, events []ActivityEventInput) error {
	session, err := s.missionContext(ctx, sessionID, userID)
	if err != nil {
		return fmt.Errorf("labs.Service.RecordActivity: %w", err)
	}
	if err := s.requireSessionLive(ctx, session); err != nil {
		return fmt.Errorf("labs.Service.RecordActivity: %w", err)
	}
	if session.MissionStartedAt == nil {
		return ErrMissionNotStarted
	}
	rows, err := normalizeActivity(events)
	if err != nil {
		return err
	}
	if err := s.acquireCooldown(ctx, "lab:activity:rate:"+sessionID, ActivityPostCooldown, "labs.Service.RecordActivity"); err != nil {
		return fmt.Errorf("labs.Service.RecordActivity: %w", err)
	}
	if err := s.repo.InsertActivity(ctx, sessionID, rows); err != nil {
		return fmt.Errorf("labs.Service.RecordActivity: %w", err)
	}
	return nil
}

func (s *Service) GetActivity(ctx context.Context, sessionID, userID string) (*ActivitySummary, error) {
	session, err := s.repo.GetSession(ctx, sessionID, userID)
	if err != nil {
		return nil, fmt.Errorf("labs.Service.GetActivity: %w", err)
	}
	return s.activityOf(ctx, session.ID)
}

func (s *Service) GetOrgActivity(ctx context.Context, sessionID, orgID string) (*ActivitySummary, error) {
	session, err := s.repo.GetSessionByID(ctx, sessionID)
	if err != nil {
		return nil, fmt.Errorf("labs.Service.GetOrgActivity: %w", err)
	}
	if session.OrgID != orgID {
		return nil, ErrNotFound
	}
	return s.activityOf(ctx, session.ID)
}

func (s *Service) activityOf(ctx context.Context, sessionID string) (*ActivitySummary, error) {
	summary, err := s.repo.ActivitySummary(ctx, sessionID)
	if err != nil {
		return nil, fmt.Errorf("labs.Service.activityOf: %w", err)
	}
	return summary, nil
}

func (s *Service) SetDebugUI(ctx context.Context, orgID, mode string) error {
	if mode != DebugUIOld && mode != DebugUINew {
		return ErrInvalidDebugUI
	}
	if err := s.repo.SetDebugUI(ctx, orgID, mode); err != nil {
		return fmt.Errorf("labs.Service.SetDebugUI: %w", err)
	}
	return nil
}
