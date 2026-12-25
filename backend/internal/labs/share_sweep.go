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
)

func (s *ShareService) Sweep(ctx context.Context) error {
	return errors.Join(
		s.expireRequests(ctx),
		s.endStaleAttachments(ctx),
		s.closeRecordings(ctx),
		s.purgeOldRecordings(ctx),
		s.removeDeletedRecordings(ctx),
	)
}

func (s *ShareService) openAttachments(ctx context.Context, where string, args ...any) ([]Attachment, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+attachmentColumns+attachmentFrom+` WHERE `+where, args...)
	if err != nil {
		return nil, fmt.Errorf("labs.share: sweep list: %w", err)
	}
	out, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Attachment, error) { return scanAttachment(r) })
	if err != nil {
		return nil, fmt.Errorf("labs.share: sweep scan: %w", err)
	}
	return out, nil
}

func (s *ShareService) closeAttachment(ctx context.Context, a Attachment, status, action, reason string) error {
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx,
			`UPDATE lab_attachments SET status = $3, can_write = false, ended_at = now() WHERE id = $1 AND status = $2`,
			a.ID, a.Status, status)
		if err != nil {
			return fmt.Errorf("labs.share: close attachment: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return nil
		}
		if err := auditShare(ctx, tx, a.orgID, "", action, a.SessionID, a.auditDetail(reason)); err != nil {
			return err
		}
		return pushShareEvent(ctx, tx, a)
	})
	if err != nil {
		return err
	}
	s.recheckViewers(ctx, a.SessionID)
	return nil
}

func (s *ShareService) expireRequests(ctx context.Context) error {
	stale, err := s.openAttachments(ctx, `a.status = 'requested' AND a.expires_at <= now() ORDER BY a.expires_at LIMIT $1`, shareSweepBatch)
	if err != nil {
		return err
	}
	var errs []error
	for _, a := range stale {
		errs = append(errs, s.closeAttachment(ctx, a, "expired", auditExpired, ""))
	}
	return errors.Join(errs...)
}

func (s *ShareService) endStaleAttachments(ctx context.Context) error {
	active, err := s.openAttachments(ctx, `a.status = 'active'`)
	if err != nil {
		return err
	}
	var errs []error
	for _, a := range active {
		reason, err := s.staleReason(ctx, a)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if reason != "" {
			errs = append(errs, s.closeAttachment(ctx, a, "ended", auditEnded, reason))
		}
	}
	return errors.Join(errs...)
}

func (s *ShareService) staleReason(ctx context.Context, a Attachment) (string, error) {
	var live, settled bool
	if err := s.pool.QueryRow(ctx,
		`SELECT s.status IN ('running', 'paused'), a.decided_at < now() - make_interval(secs => $2)
		 FROM lab_attachments a JOIN lab_sessions s ON s.id = a.session_id WHERE a.id = $1`,
		a.ID, attachPresenceGrace.Seconds()).Scan(&live, &settled); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", nil
		}
		return "", fmt.Errorf("labs.share: sweep session: %w", err)
	}
	if !live {
		return "session_ended", nil
	}
	ok, err := s.mayWatch(ctx, a.orgID, a.MentorID, a.SessionID)
	if err != nil {
		return "", err
	}
	if !ok {
		return "access_lost", nil
	}
	seen, err := s.rdb.Exists(ctx, labshare.PresenceKey(a.ID)).Result()
	if err != nil {
		return "", fmt.Errorf("labs.share: sweep presence: %w", err)
	}
	if settled && seen == 0 {
		return "left", nil
	}
	return "", nil
}

func (s *ShareService) closeRecordings(ctx context.Context) error {
	if _, err := s.pool.Exec(ctx,
		`UPDATE lab_recordings r SET ended_at = now() FROM lab_sessions s
		 WHERE s.id = r.session_id AND r.status = 'recording' AND r.ended_at IS NULL
		   AND s.status NOT IN ('provisioning', 'running', 'paused')`); err != nil {
		return fmt.Errorf("labs.recording: mark ended: %w", err)
	}
	rows, err := s.pool.Query(ctx,
		`SELECT id::text, session_id::text FROM lab_recordings
		 WHERE status = 'recording' AND ended_at < now() - make_interval(secs => $1) ORDER BY ended_at LIMIT $2`,
		recordingFlushGrace.Seconds(), shareSweepBatch)
	if err != nil {
		return fmt.Errorf("labs.recording: list ended: %w", err)
	}
	ended, err := pgx.CollectRows(rows, scanRecordingRef)
	if err != nil {
		return fmt.Errorf("labs.recording: scan ended: %w", err)
	}
	var errs []error
	for _, r := range ended {
		errs = append(errs, s.storeRecording(ctx, r))
	}
	return errors.Join(errs...)
}

type recordingRef struct{ id, sessionID string }

func scanRecordingRef(row pgx.CollectableRow) (recordingRef, error) {
	var r recordingRef
	err := row.Scan(&r.id, &r.sessionID)
	return r, err
}

func (s *ShareService) storeRecording(ctx context.Context, r recordingRef) error {
	if err := labshare.StopRecording(ctx, s.rdb, r.sessionID); err != nil {
		return err
	}
	lines, err := labshare.Buffered(ctx, s.rdb, r.id)
	if err != nil {
		return err
	}
	if len(lines) == 0 {
		if _, err := s.pool.Exec(ctx, `DELETE FROM lab_recordings WHERE id = $1 AND status = 'recording'`, r.id); err != nil {
			return fmt.Errorf("labs.recording: drop empty: %w", err)
		}
		return nil
	}
	full, err := labshare.RecordingFull(ctx, s.rdb, r.id)
	if err != nil {
		return err
	}
	body := strings.Join(lines, "\n") + "\n"
	key := RecordingObjectKey(r.id)
	if err := s.store.Upload(ctx, key, recordingContentType, strings.NewReader(body), int64(len(body))); err != nil {
		return fmt.Errorf("labs.recording: upload: %w", err)
	}
	tag, err := s.pool.Exec(ctx,
		`UPDATE lab_recordings SET status = 'ready', size_bytes = $2, duration_ms = $3, truncated = $4 WHERE id = $1 AND status = 'recording'`,
		r.id, len(body), lastEventMS(lines), full)
	if err != nil {
		return fmt.Errorf("labs.recording: mark ready: %w", err)
	}
	if tag.RowsAffected() == 0 {
		var ready bool
		if err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM lab_recordings WHERE id = $1)`, r.id).Scan(&ready); err != nil {
			return fmt.Errorf("labs.recording: recheck: %w", err)
		}
		if !ready {
			if err := s.store.Delete(ctx, key); err != nil {
				return fmt.Errorf("labs.recording: remove deleted: %w", err)
			}
		}
	}
	return labshare.DropBuffer(ctx, s.rdb, r.id)
}

func lastEventMS(lines []string) int64 {
	var last int64
	for _, line := range lines {
		var event []json.RawMessage
		var ms int64
		if json.Unmarshal([]byte(line), &event) == nil && len(event) > 0 && json.Unmarshal(event[0], &ms) == nil {
			last = max(last, ms)
		}
	}
	return last
}

func (s *ShareService) purgeOldRecordings(ctx context.Context) error {
	if _, err := s.pool.Exec(ctx,
		`DELETE FROM lab_recordings WHERE created_at < $1`, time.Now().AddDate(0, 0, -RecordingRetentionDays)); err != nil {
		return fmt.Errorf("labs.recording: purge: %w", err)
	}
	return nil
}

func (s *ShareService) removeDeletedRecordings(ctx context.Context) error {
	rows, err := s.pool.Query(ctx,
		`SELECT recording_id::text, session_id::text FROM lab_recording_tombstones ORDER BY created_at LIMIT $1`, shareSweepBatch)
	if err != nil {
		return fmt.Errorf("labs.recording: list deleted: %w", err)
	}
	deleted, err := pgx.CollectRows(rows, scanRecordingRef)
	if err != nil {
		return fmt.Errorf("labs.recording: scan deleted: %w", err)
	}
	var errs []error
	for _, r := range deleted {
		errs = append(errs, s.removeDeleted(ctx, r))
	}
	return errors.Join(errs...)
}

func (s *ShareService) removeDeleted(ctx context.Context, r recordingRef) error {
	if err := labshare.Forget(ctx, s.rdb, r.sessionID, r.id); err != nil {
		return err
	}
	if err := s.store.Delete(ctx, RecordingObjectKey(r.id)); err != nil {
		return fmt.Errorf("labs.recording: delete object: %w", err)
	}
	if _, err := s.pool.Exec(ctx, `DELETE FROM lab_recording_tombstones WHERE recording_id = $1`, r.id); err != nil {
		return fmt.Errorf("labs.recording: clear tombstone: %w", err)
	}
	return nil
}
