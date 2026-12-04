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

func MistakePoint(topic, category, subTopic, text string) (concept, label string) {
	concept = TruncateRunes(strings.TrimSpace(topic), MaxConceptRunes)
	if concept == "" {
		concept = GeneralConcept
	}
	label = strings.TrimSpace(category)
	if label == "" {
		label = strings.TrimSpace(text)
	} else if st := strings.TrimSpace(subTopic); st != "" {
		label += ": " + st
	}
	return concept, TruncateRunes(label, MaxLabelRunes)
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
		orgID, topic, category, subTopic, text string
		reviewedMs                             int64
	)
	err := s.pool.QueryRow(ctx, `
		SELECT COALESCE(la.org_id::text, ''),
		       COALESCE(NULLIF(la.meta->>'topic_tag', ''), NULLIF(la.meta->>'subject', ''), ''),
		       COALESCE(la.meta->>'category', ''), COALESCE(la.meta->>'sub_topic', ''), la.text,
		       COALESCE((extract(epoch FROM c.last_reviewed_at) * 1000)::bigint, 0)
		  FROM srs_items c
		  JOIN learning_annotations la ON la.id = c.annotation_id AND la.user_id = c.user_id
		 WHERE c.id = $1 AND c.user_id = $2 AND c.subject_type = 'card' AND la.annotation_type = 'mistake'`,
		cardID, userID).Scan(&orgID, &topic, &category, &subTopic, &text, &reviewedMs)
	if errors.Is(err, pgx.ErrNoRows) {
		return
	}
	if err != nil {
		slog.WarnContext(ctx, "knowledge: card lookup failed", "card", cardID, "err", err)
		return
	}
	concept, label := MistakePoint(topic, category, subTopic, text)
	outcome := OutcomeMiss
	if quality >= 2 {
		outcome = OutcomeHit
	}
	s.Note(ctx, RecordInput{
		UserID: userID, OrgID: orgID, Concept: concept, Point: label, Outcome: outcome,
		Quality: quality, Source: SourceRevision, IdemKey: fmt.Sprintf("%s%s:%d", IdemCard, cardID, reviewedMs),
	})
}
