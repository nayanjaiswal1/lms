package labs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/mindforge/backend/internal/labshare"
	"github.com/nayanjaiswal1/kit/pagination"
)

const (
	RecordingRetentionDays = 30

	recordingStatusReady = "ready"

	recordingFlushGrace = 10 * time.Second
	attachPresenceGrace = 2 * time.Minute
	shareSweepBatch     = 100

	recordingContentType = "application/x-ndjson"
)

func RecordingObjectKey(recordingID string) string {
	return "lab-recordings/" + recordingID + ".jsonl"
}

type RecordingControl struct {
	ID   *string `json:"id"`
	On   bool    `json:"on"`
	Full bool    `json:"full"`
}

func (s *ShareService) recordingControl(ctx context.Context, sessionID string) (RecordingControl, error) {
	var c RecordingControl
	var id string
	err := s.pool.QueryRow(ctx, `SELECT id::text FROM lab_recordings WHERE session_id = $1`, sessionID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return c, nil
	}
	if err != nil {
		return c, fmt.Errorf("labs.recording: read: %w", err)
	}
	c.ID = &id
	live, err := labshare.LiveRecording(ctx, s.rdb, sessionID)
	if err != nil {
		return c, err
	}
	c.On = live != nil && live.ID == id
	c.Full, err = labshare.RecordingFull(ctx, s.rdb, id)
	return c, err
}

func (s *ShareService) SetRecording(ctx context.Context, learnerID, sessionID string, on bool) (RecordingControl, error) {
	if !on {
		if err := s.stopRecording(ctx, learnerID, sessionID); err != nil {
			return RecordingControl{}, err
		}
		return s.recordingControl(ctx, sessionID)
	}
	var id string
	var createdAt time.Time
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		var orgID, status string
		var hasTerminal bool
		err := tx.QueryRow(ctx,
			`SELECT org_id::text, status, container_id IS NOT NULL FROM lab_sessions WHERE id = $1 AND user_id = $2 FOR UPDATE`,
			sessionID, learnerID).Scan(&orgID, &status, &hasTerminal)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("labs.recording: load session: %w", err)
		}
		if !hasTerminal || (status != SessionStatusRunning && status != SessionStatusPaused) {
			return ErrSessionNotRunning
		}
		if err := tx.QueryRow(ctx,
			`INSERT INTO lab_recordings (org_id, session_id, user_id) VALUES ($1, $2, $3)
			 ON CONFLICT (session_id) DO UPDATE SET status = lab_recordings.status
			 RETURNING id::text, created_at`, orgID, sessionID, learnerID).Scan(&id, &createdAt); err != nil {
			return fmt.Errorf("labs.recording: create: %w", err)
		}
		full, err := labshare.RecordingFull(ctx, s.rdb, id)
		if err != nil {
			return err
		}
		if full {
			return ErrRecordingFull
		}
		return auditShare(ctx, tx, orgID, learnerID, auditRecordingOn, sessionID, map[string]any{"recording_id": id})
	})
	if err != nil {
		return RecordingControl{}, err
	}
	if err := labshare.StartRecording(ctx, s.rdb, sessionID, id, createdAt); err != nil {
		return RecordingControl{}, err
	}
	return s.recordingControl(ctx, sessionID)
}

func (s *ShareService) stopRecording(ctx context.Context, learnerID, sessionID string) error {
	if err := s.ownSession(ctx, learnerID, sessionID); err != nil {
		return err
	}
	if err := labshare.StopRecording(ctx, s.rdb, sessionID); err != nil {
		return err
	}
	return s.inTx(ctx, func(tx pgx.Tx) error {
		var orgID, id string
		err := tx.QueryRow(ctx, `SELECT org_id::text, id::text FROM lab_recordings WHERE session_id = $1`, sessionID).Scan(&orgID, &id)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("labs.recording: read: %w", err)
		}
		return auditShare(ctx, tx, orgID, learnerID, auditRecordingOff, sessionID, map[string]any{"recording_id": id})
	})
}

type RecordingItem struct {
	ID          string    `json:"id"`
	SessionID   string    `json:"session_id"`
	LearnerName string    `json:"learner_name"`
	LabTitle    string    `json:"lab_title"`
	Status      string    `json:"status"`
	SizeBytes   int       `json:"size_bytes"`
	DurationMS  int64     `json:"duration_ms"`
	Truncated   bool      `json:"truncated"`
	Mine        bool      `json:"mine"`
	CreatedAt   time.Time `json:"created_at"`
	DeletesAt   time.Time `json:"deletes_at"`
	orgID       string
}

const recordingSelect = `SELECT r.id::text, r.session_id::text, u.name, l.title, r.status, r.size_bytes, r.duration_ms,
	r.truncated, r.created_at, r.org_id::text, r.user_id::text
	FROM lab_recordings r
	JOIN lab_sessions s ON s.id = r.session_id
	JOIN users u ON u.id = r.user_id
	JOIN lab_definitions l ON l.id = s.lab_id`

func scanRecording(row pgx.Row, viewerID string) (RecordingItem, error) {
	var v RecordingItem
	var ownerID string
	err := row.Scan(&v.ID, &v.SessionID, &v.LearnerName, &v.LabTitle, &v.Status, &v.SizeBytes, &v.DurationMS,
		&v.Truncated, &v.CreatedAt, &v.orgID, &ownerID)
	v.Mine = ownerID == viewerID
	v.DeletesAt = v.CreatedAt.AddDate(0, 0, RecordingRetentionDays)
	return v, err
}

func (s *ShareService) MyRecordings(ctx context.Context, userID string, p pagination.Params) (pagination.Page[RecordingItem], error) {
	return s.listRecordings(ctx, userID, p, ` WHERE r.user_id = $1`, userID)
}

func (s *ShareService) LearnerRecordings(ctx context.Context, orgID, mentorID string, p pagination.Params) (pagination.Page[RecordingItem], error) {
	return s.listRecordings(ctx, mentorID, p, ` WHERE r.status = 'ready' AND `+watchableBy, orgID, mentorID)
}

func (s *ShareService) listRecordings(ctx context.Context, viewerID string, p pagination.Params, where string, args ...any) (pagination.Page[RecordingItem], error) {
	page, err := pagination.Query(ctx, s.pool, p, pagination.Keyset[RecordingItem]{
		Select: recordingSelect + where, Args: args, TimeCol: "r.created_at", IDCol: "r.id",
		Scan: func(rows pgx.Rows) (RecordingItem, error) { return scanRecording(rows, viewerID) },
		Key:  func(v RecordingItem) (time.Time, string) { return v.CreatedAt, v.ID },
	})
	if err != nil {
		return page, fmt.Errorf("labs.recording: list: %w", err)
	}
	return page, nil
}

type RecordingReplay struct {
	Recording RecordingItem     `json:"recording"`
	Events    []json.RawMessage `json:"events"`
}

func (s *ShareService) Replay(ctx context.Context, orgID, viewerID, recordingID string) (RecordingReplay, error) {
	var out RecordingReplay
	rec, err := scanRecording(s.pool.QueryRow(ctx, recordingSelect+` WHERE r.id = $1`, recordingID), viewerID)
	if errors.Is(err, pgx.ErrNoRows) {
		return out, ErrNotFound
	}
	if err != nil {
		return out, fmt.Errorf("labs.recording: read: %w", err)
	}
	if !rec.Mine {
		ok, err := s.mayWatch(ctx, orgID, viewerID, rec.SessionID)
		if err != nil {
			return out, err
		}
		if !ok {
			return out, ErrNotFound
		}
	}
	if rec.Status != recordingStatusReady {
		return out, ErrRecordingNotReady
	}
	body, err := s.store.Download(ctx, RecordingObjectKey(rec.ID))
	if err != nil {
		return out, fmt.Errorf("labs.recording: download: %w", err)
	}
	out.Recording, out.Events = rec, []json.RawMessage{}
	for line := range strings.Lines(string(body)) {
		out.Events = append(out.Events, json.RawMessage(strings.TrimSuffix(line, "\n")))
	}
	if !rec.Mine {
		if err := s.inTx(ctx, func(tx pgx.Tx) error {
			return auditShare(ctx, tx, rec.orgID, viewerID, auditReplayed, rec.SessionID, map[string]any{"recording_id": rec.ID})
		}); err != nil {
			return RecordingReplay{}, err
		}
	}
	return out, nil
}

func (s *ShareService) DeleteRecording(ctx context.Context, learnerID, recordingID string) error {
	return s.inTx(ctx, func(tx pgx.Tx) error {
		var orgID, sessionID string
		err := tx.QueryRow(ctx,
			`DELETE FROM lab_recordings WHERE id = $1 AND user_id = $2 RETURNING org_id::text, session_id::text`,
			recordingID, learnerID).Scan(&orgID, &sessionID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("labs.recording: delete: %w", err)
		}
		if err := auditShare(ctx, tx, orgID, learnerID, auditRecordingDel, sessionID, map[string]any{"recording_id": recordingID}); err != nil {
			return err
		}
		return labshare.Forget(ctx, s.rdb, sessionID, recordingID)
	})
}
