package knowledge

import (
	"context"
	"crypto/md5" //nolint:gosec // content fingerprint, not security
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/jackc/pgx/v5"
)

const (
	GeneralConcept = "mistakes"

	IdemMistake = "m:"
	IdemCard    = "rev:"
)

func Fingerprint(text string) string {
	sum := md5.Sum([]byte(strings.ToLower(strings.Join(strings.Fields(text), " ")))) //nolint:gosec
	return hex.EncodeToString(sum[:])
}

func mistakeLabel(category, subTopic, text string) string {
	label := strings.TrimSpace(category)
	if label == "" {
		label = strings.TrimSpace(text)
	} else if st := strings.TrimSpace(subTopic); st != "" {
		label += ": " + st
	}
	return TruncateRunes(label, MaxLabelRunes)
}

// Mistake is where a logged mistake came from.
type Mistake struct {
	TopicTag, Subject, Category, SubTopic, Text string
}

// PlaceMistake files a mistake in the notebook. A tagged mistake goes where the
// earlier ones with that tag live, else under the problem or lesson title; an untagged one joins the same point if the subject
// already has it, else the subject's own page.
func (s *Service) PlaceMistake(ctx context.Context, userID string, m Mistake) (concept, subject, label string, err error) {
	label = mistakeLabel(m.Category, m.SubTopic, m.Text)
	subject = TruncateRunes(strings.TrimSpace(m.Subject), MaxConceptRunes)
	if tag := strings.TrimSpace(m.TopicTag); tag != "" {
		err = s.pool.QueryRow(ctx, `
			SELECT a.concept_key FROM learning_annotations la
			  JOIN concept_attempts a ON a.user_id = la.user_id AND a.idem_key = $3 || la.id::text
			 WHERE la.user_id = $1 AND la.annotation_type = 'mistake' AND la.meta->>'topic_tag' = $2
			 ORDER BY a.recorded_at DESC LIMIT 1`, userID, tag, IdemMistake).Scan(&concept)
		if err == nil {
			return concept, subject, label, nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return "", "", "", fmt.Errorf("place mistake: tag history: %w", err)
		}
		var title, category string
		err = s.pool.QueryRow(ctx, `
			SELECT i.title, COALESCE(p.category, '')
			  FROM path_items i JOIN paths p ON p.id = i.path_id
			 WHERE i.topic_tag = $2 AND p.deleted_at IS NULL
			   AND (p.is_system OR p.created_by = $1
			        OR EXISTS (SELECT 1 FROM user_paths u WHERE u.path_id = p.id AND u.user_id = $1))
			 ORDER BY (COALESCE(p.category, '') = ''), i.created_at, i.id
			 LIMIT 1`, userID, tag).Scan(&title, &category)
		if errors.Is(err, pgx.ErrNoRows) {
			title, err = tag, nil
		}
		if err != nil {
			return "", "", "", fmt.Errorf("place mistake: topic: %w", err)
		}
		if subject == "" {
			subject = TruncateRunes(strings.TrimSpace(category), MaxConceptRunes)
		}
		return TruncateRunes(strings.TrimSpace(title), MaxConceptRunes), subject, label, nil
	}
	if subject == "" {
		return GeneralConcept, "", label, nil
	}
	err = s.pool.QueryRow(ctx,
		`SELECT concept_key FROM user_concept_state
		  WHERE user_id = $1 AND cluster_key = $2 AND point_key = $3 ORDER BY ref LIMIT 1`,
		userID, subject, pointKey(label)).Scan(&concept)
	if errors.Is(err, pgx.ErrNoRows) {
		return subject, subject, label, nil
	}
	if err != nil {
		return "", "", "", fmt.Errorf("place mistake: point: %w", err)
	}
	return concept, subject, label, nil
}

func (s *Service) Note(ctx context.Context, in RecordInput) {
	if s == nil {
		return
	}
	if _, err := s.Record(ctx, in); err != nil {
		slog.WarnContext(ctx, "knowledge: record failed", "source", in.Source, "idem", in.IdemKey, "err", err)
	}
}

func (s *Service) RecordCardReview(ctx context.Context, userID, cardID string, quality int) {
	var (
		orgID, concept, point string
		m                     Mistake
		reviewedMs            int64
	)
	// The mistake's own attempt says where its point lives now, even after a move.
	err := s.pool.QueryRow(ctx, `
		SELECT COALESCE(la.org_id::text, ''),
		       COALESCE(la.meta->>'topic_tag', ''), COALESCE(la.meta->>'subject', ''),
		       COALESCE(la.meta->>'category', ''), COALESCE(la.meta->>'sub_topic', ''), la.text,
		       COALESCE((extract(epoch FROM c.last_reviewed_at) * 1000)::bigint, 0),
		       COALESCE(a.concept_key, ''), COALESCE(a.point_key, '')
		  FROM srs_items c
		  JOIN learning_annotations la ON la.id = c.annotation_id AND la.user_id = c.user_id
		  LEFT JOIN LATERAL (SELECT concept_key, point_key FROM concept_attempts
		                      WHERE user_id = c.user_id AND idem_key = $3 || la.id::text
		                      ORDER BY recorded_at LIMIT 1) a ON true
		 WHERE c.id = $1 AND c.user_id = $2 AND c.subject_type = 'card' AND la.annotation_type = 'mistake'`,
		cardID, userID, IdemMistake).Scan(&orgID, &m.TopicTag, &m.Subject, &m.Category, &m.SubTopic, &m.Text, &reviewedMs, &concept, &point)
	if errors.Is(err, pgx.ErrNoRows) {
		return
	}
	if err != nil {
		slog.WarnContext(ctx, "knowledge: card lookup failed", "card", cardID, "err", err)
		return
	}
	label := mistakeLabel(m.Category, m.SubTopic, m.Text)
	subject := ""
	if concept == "" {
		if concept, subject, label, err = s.PlaceMistake(ctx, userID, m); err != nil {
			slog.WarnContext(ctx, "knowledge: card placement failed", "card", cardID, "err", err)
			return
		}
	}
	if label == "" {
		return
	}
	outcome := OutcomeMiss
	if quality >= 2 {
		outcome = OutcomeHit
	}
	s.Note(ctx, RecordInput{
		UserID: userID, OrgID: orgID, Concept: concept, Cluster: subject, Point: label, PointKey: point, Outcome: outcome,
		Quality: quality, Source: SourceRevision, IdemKey: fmt.Sprintf("%s%s:%d", IdemCard, cardID, reviewedMs),
	})
}
