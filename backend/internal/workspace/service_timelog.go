package workspace

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/nayanjaiswal1/kit/pagination"
)

func (s *Service) resolveTimeLogVisibility(ctx context.Context, pc *ProjectCtx, itemID, userID string) (string, error) {
	if RoleAtLeast(pc.Role, RoleManager) {
		return userID, nil
	}
	if userID == "" || userID == pc.UserID {
		return pc.UserID, nil
	}

	if itemID != "" {
		item, err := s.repo.GetWorkItemByID(ctx, s.pool, pc.ProjectID, itemID)
		if err != nil {
			return "", err
		}
		if item.TrackID != nil {
			lead, err := s.repo.IsTrackLead(ctx, s.pool, pc.ProjectID, *item.TrackID, pc.UserID)
			if err != nil {
				return "", err
			}
			if lead {
				return userID, nil
			}
		}
	}
	return "", ErrForbidden
}

func (s *Service) ListTimeLogs(ctx context.Context, pc *ProjectCtx, itemID, userID, cursor string, limit int) (Page[TimeLog], error) {
	limit = clampLimit(limit)
	effectiveUserID, err := s.resolveTimeLogVisibility(ctx, pc, itemID, userID)
	if err != nil {
		return Page[TimeLog]{}, err
	}
	cursorAt, cursorID, err := pagination.DecodeCursor(cursor, "workspace_time_logs")
	if err != nil {
		cursorAt, cursorID = time.Time{}, ""
	}
	logs, err := s.repo.ListTimeLogs(ctx, s.pool, pc.ProjectID, itemID, effectiveUserID, pc.UserID, cursorAt, cursorID, limit+1)
	if err != nil {
		return Page[TimeLog]{}, err
	}
	page := Page[TimeLog]{Items: logs}
	if len(logs) > limit {
		page.Items = logs[:limit]
		last := page.Items[limit-1]
		page.NextCursor = pagination.EncodeCursor(last.CreatedAt, last.ID)
	}
	return page, nil
}

func validateTimeLogRequest(req TimeLogRequest, now time.Time) (loggedOn time.Time, fieldErr *FieldError) {
	fields := map[string]string{}
	if req.Minutes < 1 || req.Minutes > TimeLogMaxMinutes {
		fields["minutes"] = fmt.Sprintf("Minutes must be between 1 and %d.", TimeLogMaxMinutes)
	}
	if req.Note != nil && len(*req.Note) > TimeLogNoteMaxLen {
		fields["note"] = fmt.Sprintf("Note must be %d characters or fewer.", TimeLogNoteMaxLen)
	}
	day, err := time.Parse("2006-01-02", req.LoggedOn)
	if err != nil {
		fields["logged_on"] = "Logged date must be a valid date (YYYY-MM-DD)."
	} else {
		today := now.Truncate(24 * time.Hour)
		if day.After(today) {
			fields["logged_on"] = "Logged date can't be in the future."
		} else if day.Before(today.AddDate(0, 0, -7)) {
			fields["logged_on"] = "Logged date can't be more than 7 days in the past."
		}
	}
	if len(fields) > 0 {
		return time.Time{}, &FieldError{Fields: fields}
	}
	return day, nil
}

func (s *Service) LogTime(ctx context.Context, pc *ProjectCtx, itemID string, req TimeLogRequest) (*TimeLog, error) {
	loggedOn, fieldErr := validateTimeLogRequest(req, s.now())
	if fieldErr != nil {
		return nil, fieldErr
	}
	item, err := s.repo.GetWorkItemByID(ctx, s.pool, pc.ProjectID, itemID)
	if err != nil {
		return nil, err
	}
	day := loggedOn.Format("2006-01-02")

	var result *TimeLog
	err = s.repo.InTx(ctx, func(tx pgx.Tx) error {
		sum, err := s.repo.LockDailyMinutes(ctx, tx, pc.UserID, day, "")
		if err != nil {
			return err
		}
		if sum+req.Minutes > TimeLogDailyCap {
			return ErrTimeLogCap
		}
		t, err := s.repo.InsertTimeLog(ctx, tx, pc.ProjectID, item.ID, pc.UserID, req.Minutes, req.Note, day)
		if err != nil {
			return err
		}
		result = t
		return nil
	})
	if err != nil {
		return nil, err
	}
	writeAudit(ctx, s.pool, pc.OrgID, &pc.UserID, "workspace_time_log.created", "work_item_time_log", result.ID,
		map[string]string{"item_id": item.ID, "minutes": fmt.Sprintf("%d", req.Minutes)})
	return result, nil
}

func (s *Service) UpdateTimeLog(ctx context.Context, pc *ProjectCtx, logID string, req TimeLogRequest) (*TimeLog, error) {
	loggedOn, fieldErr := validateTimeLogRequest(req, s.now())
	if fieldErr != nil {
		return nil, fieldErr
	}
	day := loggedOn.Format("2006-01-02")

	var result *TimeLog
	err := s.repo.InTx(ctx, func(tx pgx.Tx) error {
		ownerID, _, _, createdAt, err := s.repo.LockTimeLogRow(ctx, tx, pc.ProjectID, logID)
		if err != nil {
			return err
		}
		if ownerID != pc.UserID {
			return ErrForbidden
		}
		if s.now().Sub(createdAt) > TimeLogEditWindow {
			return ErrTimeLogLocked
		}
		sum, err := s.repo.LockDailyMinutes(ctx, tx, pc.UserID, day, logID)
		if err != nil {
			return err
		}
		if sum+req.Minutes > TimeLogDailyCap {
			return ErrTimeLogCap
		}
		if err := s.repo.UpdateTimeLog(ctx, tx, logID, req.Minutes, req.Note, day); err != nil {
			return err
		}
		t, err := s.repo.GetTimeLog(ctx, tx, logID, pc.UserID)
		if err != nil {
			return err
		}
		result = t
		return nil
	})
	if err != nil {
		return nil, err
	}
	writeAudit(ctx, s.pool, pc.OrgID, &pc.UserID, "workspace_time_log.updated", "work_item_time_log", logID, nil)
	return result, nil
}

func (s *Service) DeleteTimeLog(ctx context.Context, pc *ProjectCtx, logID string) error {
	err := s.repo.InTx(ctx, func(tx pgx.Tx) error {
		ownerID, _, _, createdAt, err := s.repo.LockTimeLogRow(ctx, tx, pc.ProjectID, logID)
		if err != nil {
			return err
		}
		if ownerID != pc.UserID {
			return ErrForbidden
		}
		if s.now().Sub(createdAt) > TimeLogEditWindow {
			return ErrTimeLogLocked
		}
		return s.repo.DeleteTimeLog(ctx, tx, pc.ProjectID, logID)
	})
	if err != nil {
		return err
	}
	writeAudit(ctx, s.pool, pc.OrgID, &pc.UserID, "workspace_time_log.deleted", "work_item_time_log", logID, nil)
	return nil
}
